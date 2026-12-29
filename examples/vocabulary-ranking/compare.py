"""Rebuild the reader's frequency projection and reproduce the four-chapter pilot."""

import argparse
from collections import Counter, defaultdict
from contextlib import redirect_stdout
from dataclasses import dataclass
from hashlib import sha256
import gzip
import io
import math
from pathlib import Path
import re
import zipfile

import msgpack


BOOK = "b3bc58a4d19cc8bce19f8afad8b439293506cd2b476a5bd620d0d258cc5217c6"
FREQUENCIES = "dffae8066b78dce0a6667cf5f58e567054f902674667090a7ac8a8a44628b05c"
WORDNET = "cbda5ea6eef7f36a97a43d4a75f85e07fccbb4f23657d27b4ccbc93e2646ab59"
WORD = re.compile(r"[^\W_]+(?:[-'’][^\W_]+)*")
# The pinned edition has no decomposed combining marks. These are the reader's
# contiguous letter/number forms with internal apostrophes and hyphens.
STOP = set("""a an the for by from of with in at to into on out off as over up and or
but after before between through his her their its your he she we they me him them
this that those these i it is was be am been are being had has have do did does
which who when what where could can would will should all some any such one
no not than then there here so both""".split())


def checked(path, digest):
    data = path.read_bytes()
    if sha256(data).hexdigest() != digest:
        raise ValueError(f"unexpected SHA-256 for {path}")
    return data


def tokens(text):
    return [m.group().replace("’", "'").lower() for m in WORD.finditer(text)]


def text_sections(data):
    text = data.decode().split("*** START OF", 1)[1].split("*** END OF", 1)[0]
    start = re.search(r"(?m)^CHAPTER ONE\s*$", text).end()
    body = text[start:]
    end = re.search(r"(?m)^CHAPTER FIVE\s*$", body).start()
    opening = re.sub(r"(?m)^CHAPTER (?:TWO|THREE|FOUR)\s*$", "", body[:end])
    paragraphs = [tokens(p) for p in re.split(r"\n\s*\n", opening)]
    return set(tokens(body)), [p for p in paragraphs if p]


def frequencies(data, forms):
    buckets = msgpack.unpackb(gzip.decompress(data))
    if buckets[0] != {"format": "cB", "version": 1}:
        raise ValueError("unexpected wordfreq format")
    cb = dict.fromkeys(forms, -1)
    for i, bucket in enumerate(buckets[1:]):
        for w in bucket:
            if w in cb:
                cb[w] = i
    return cb


def write_projection(path, freq):
    groups = defaultdict(list)
    for term, bucket in sorted(freq.items()):
        groups[bucket].append(term)
    with path.open("w", encoding="utf-8", newline="\n") as out:
        for bucket in sorted(groups):
            print(bucket, " ".join(groups[bucket]), sep="\t", file=out)


@dataclass
class Sense:
    key: str
    tags: int
    gloss: set


def senses(data, forms):
    result = defaultdict(list)
    with zipfile.ZipFile(io.BytesIO(data)) as z:
        files = {pos: z.read("wordnet/data." + pos)
                 for pos in ("noun", "verb", "adj", "adv")}
        for line in z.read("wordnet/index.sense").decode().splitlines():
            key, offset, _, tags = line.split()
            word, code = key.split("%")
            if word not in forms:
                continue
            pos = {"1": "noun", "2": "verb", "3": "adj", "4": "adv", "5": "adj"}[code[0]]
            content = files[pos]
            start = int(offset)
            record = content[start:content.index(b"\n", start)].decode()
            terms = set(tokens(record.split("|", 1)[1])) - STOP - {word}
            result[word].append(Sense(key, int(tags), terms))
    return result


def association(paragraphs):
    # Ordered target/context events. Using the event marginals accounts for
    # shortened windows at paragraph boundaries; singleton pairs abstain.
    pairs = Counter()
    marginal = Counter()
    for words in paragraphs:
        for i, w in enumerate(words):
            for j in range(max(0, i-4), min(len(words), i+5)):
                if j != i:
                    pairs[w, words[j]] += 1
                    marginal[w] += 1
    total = sum(marginal.values())
    gain = defaultdict(float)
    for (w, c), count in pairs.items():
        if count >= 2 and c not in STOP and c != w:
            pmi = math.log2(count * total / (marginal[w] * marginal[c]))
            gain[w] = max(gain[w], pmi * count / (count + 5))
    return gain


def sense_gain(paragraphs, table):
    # Simplified Lesk over glosses/examples, with add-one tagged sense priors.
    # Abstain when no sense is uniquely supported. Detect a sense shift only
    # relative to the word's most-tagged sense, across parts of speech.
    best = {}
    for words in paragraphs:
        for i, w in enumerate(words):
            readings = table[w]
            if len(readings) < 2:
                continue
            neighbors = set(words[max(i-12, 0):i] + words[i+1:i+13]) - STOP
            overlaps = [len(neighbors & s.gloss) for s in readings]
            score = max(overlaps)
            if score == 0 or overlaps.count(score) > 1:
                continue
            chosen = readings[overlaps.index(score)]
            modal = max(s.tags for s in readings)
            gain = math.log2((1+modal) / (1+chosen.tags))
            if w not in best or gain > best[w][0]:
                best[w] = (gain, chosen.key)
    return best


def compare(paragraphs, cb, wordnet):
    forms = list(dict.fromkeys(w for p in paragraphs for w in p))
    known = [w for w in forms if cb[w] >= 0]
    missing = [w for w in forms if cb[w] < 0]
    bits = {w: cb[w] * math.log2(10) / 100 for w in known}
    pmi = association(paragraphs)
    lesk = sense_gain(paragraphs, senses(wordnet, set(forms)))
    scores = {
        "unigram": bits,
        "association": {w: bits[w] + pmi[w] for w in known},
        "sense": {w: bits[w] + lesk.get(w, (0,))[0] for w in known},
    }
    # Positive labels are evaluated only after every score is fixed. Labels
    # use the surfaces in this edition. Visual-only oleander is tracked apart.
    probes = ["gig", "vecchio", "sepulchral", "capataz", "lightermen", "miradors",
              "cupola", "jetty", "intendencia", "execrated", "matreros"]
    visual = "oleander"
    controls = ["note", "spring"]
    print(f"{sum(map(len, paragraphs))} tokens; {len(forms)} forms; "
          f"{len(known)} measured; {len(missing)} unlisted")
    rankings = {}
    for name, score in scores.items():
        order = sorted(known, key=score.get, reverse=True)
        rankings[name] = {w: i for i, w in enumerate(order, 1)}
        offered = order[:3] + missing[:1]
        hits = [w for w in offered if w in probes]
        print(f"{name}: {', '.join(offered)}; {len(hits)}/{len(probes)} gloss prompts "
              f"recalled, {len(offered)-len(hits)} other suggestions")
    print("term\tclass\tbits\tuni\tassoc\tsense\tPPMI gain\tsense gain\tselected WordNet key")
    for w in probes + [visual] + controls:
        kind = "visual" if w == visual else "control" if w in controls else "lookup"
        if w not in bits:
            print(f"{w}\t{kind}\tunlisted {missing.index(w)+1}/{len(missing)}"
                  if w in missing else f"{w}\t{kind}\tabsent")
            continue
        gain, key = lesk.get(w, (0, "abstain"))
        print(w, kind, f"{bits[w]:.2f}", *(r[w] for r in rankings.values()),
              f"{pmi[w]:.2f}", f"{gain:.2f}", key, sep="\t")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("edition", "wordfreq", "wordnet"):
        parser.add_argument("--" + name, type=Path, required=True)
    parser.add_argument("--write-table", type=Path)
    parser.add_argument("--check", action="store_true", help="compare output to the published pilot")
    args = parser.parse_args()
    forms, paragraphs = text_sections(checked(args.edition, BOOK))
    freq = frequencies(checked(args.wordfreq, FREQUENCIES), forms)
    if args.write_table:
        write_projection(args.write_table, freq)
    report = io.StringIO()
    with redirect_stdout(report):
        compare(paragraphs, freq, checked(args.wordnet, WORDNET))
    result = report.getvalue()
    print(result, end="")
    if args.check and result != Path(__file__).with_name("results.txt").read_text():
        raise SystemExit("ranking results differ from the published pilot")


if __name__ == "__main__":
    main()
