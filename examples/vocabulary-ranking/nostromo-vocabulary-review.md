> Historical review written before publication. The [recovered patch](https://github.com/Ashtray-Archer/sms-book-reader/commit/976e78362394ebb9b2521ea8bba6d72edc62c07a) is now on this branch. The test results below describe the original run.

# SMS reader vocabulary patch for review

The proposed patch targets `Ashtray-Archer/sms-book-reader` at `7f6e32019f111b2e2d56df6adb48de4baed272df`, the head of `feature/sms-classics`. Testing used an isolated checkout. The target branch and GitHub have received no changes. [Base revision](https://github.com/Ashtray-Archer/sms-book-reader/tree/7f6e32019f111b2e2d56df6adb48de4baed272df) · [Word questions](https://github.com/Ashtray-Archer/sms-book-reader/issues/5) · [Suggestion experiment](https://github.com/Ashtray-Archer/sms-book-reader/issues/6)

## What a reader can do

| Text | Behavior in the preview |
|---|---|
| `gig?` | Finds Captain Mitchell’s use in recent passages, quotes the wording and credits the boat sense to a specific Wiktionary revision. |
| `sepulchral?` | Finds Teresa’s voice several passages back. The gloss describes its hollow or solemn sound. |
| `note?` | Finds the vocal tone in that same sentence. Bare `note` keeps its existing function of requesting annotations. |
| `lighterman?` | Finds Conrad’s *lightermen*. Three documented headword correspondences cover *lightermen*, *miradors* and *matreros*. An exact spelling wins if present. |
| `What does it look like?` after `oleander?` | Returns a short description and a link to a botanical plate credited to *Hortus Malabaricus*. The picture travels as a link in text. |
| `Does his aloofness mean he won’t drink grog with the men?` | Returns the chapter and a reading. The men fear the distance Nostromo keeps. The passage leaves his drinking habits open. |
| `Go on` | Continues the saved reading sequence, including the next unsent part of a long passage. |
| `Words here` or `words chapters 1-4` | Lists up to three measured spellings from the requested span plus one form missing from the frequency corpus. |

`gig?`, `sepulchral?`, the grog question and `go on` are recorded as inputs in issue 5. Issue 6 describes the separate picture and chapter-wide requests. The tests normalize some of the reader’s other questions, including the question about Luis’s shudder. The boat, concert and carriage *gig* examples used to test choosing between senses are labeled synthetic. Conrad supplies a separate genuine two-sense control in the landing *jetty* and the *jetty* hairs of a man’s lip. [Pinned edition](https://github.com/GITenberg/Nostromo--A-Tale-of-the-Seaboard_2021/blob/85749ffbe6ace88e5fb171e524b5f0fee04c44bd/2021-0.txt) · [Botanical plate](https://commons.wikimedia.org/wiki/File:Nerium_oleander00.jpg)

## Repository changes

| Files or directory | Proposed change |
|---|---|
| `internal/remote/state.go`, `service.go`, `carrier.go`, `delivery.go` | Store up to 20 recent UTF-8 byte ranges per reader and pinned edition. A multipart reading contributes only text returned so far. Receipt replay preserves the order of newer evidence. Old bookmark formats recover the ranges their saved state can establish. |
| `commands.go`, `word_search.go`, `vocabulary.go`, `vocabulary_requests.go` under `internal/remote/` | Route a named word, a request for suggestions, a picture and a passage question separately. Compare exact matches across the whole history before applying keypad accent folding. Distinct supported senses offer snippets selectable by letter. The chosen historical origin anchors subsequent searches. |
| `reading_senses.go`, `nostromo_lexicon.go` | Add short glosses with revision-linked attribution, context cues for ambiguous spellings, and an explicit missing-gloss response. Edition footnotes remain available. English sense cues are excluded from the Spanish Dante edition. |
| `vocabulary_rank.go`, `nostromo_frequency.tsv` | Include an offline wordfreq projection for the pinned novel. The running Go service gains no third-party dependency. |
| `examples/vocabulary-ranking/` | Include the reproducible comparison, measured ranks, data hashes, upstream credits, reuse notes and license notices. |
| `testdata/nostromo-vocabulary.txt`, `internal/remote/*_test.go`, `REMOTE_READER.md` | Exercise actual excerpts, lookups after restart, missing or unsent terms, distinct readers and editions, controls, navigation and span-limited ranking. Update the two existing expectations affected by passage interpretation and choosing between *playa* senses. |

The vocabulary resolver can answer fourteen distinct headwords in the new dictionary subset, along with existing reader notes. The interpretation path has two authored *Nostromo* readings. For other questions it can report missing coverage. A saved delivery range means the service returned the text to the CLI or gateway. There is no handset acknowledgment in this prototype.

## Ranking against this reader’s questions

The first four chapters contain 8,951 word tokens and 2,473 distinct normalized spellings. Eleven documented vocabulary requests supplied evaluation labels, eight matched by case normalization and three by the explicitly listed plural correspondences. Oleander was scored separately because the reader requested a picture. The labels were consulted after the scores were computed. Other words’ difficulty remains unknown.

| Method | Three highest measured suggestions | Gloss questions recovered from the short list |
|---|---|---:|
| Unigram surprisal | *execrated, bos’n, shopkeeping* | 1 of 11 |
| Surprisal + discounted positive PMI within four tokens | *shopkeeping, Giorgio’s, Signori* | 0 of 11 |
| Surprisal + WordNet sense bonus | *execrated, bos’n, shopkeeping* | 1 of 11 |

Each list also showed *ox-hides*, the earliest of 92 words absent from wordfreq. Unlisted words received no numerical probability. All measured ranks below are among the 2,381 spellings found in wordfreq.

| Word | Unigram bits | Unigram rank | Association rank | Sense rank |
|---|---:|---:|---:|---:|
| gig | 16.68 | 952 | 991 | 857 |
| vecchio | 21.46 | 178 | 45 | 182 |
| oleander | 22.66 | 93 | 108 | 95 |
| sepulchral | 23.39 | 58 | 71 | 59 |
| capataz | unlisted | — | — | — |

Local association promoted *vecchio* and also promoted proper names. WordNet gloss overlap selected a captain’s boat for the first *gig*, abstaining on the other two occurrences. It incorrectly selected “eminence” for Teresa’s *note* and tied on *spring of fresh water*. The explicit lookup handles those passages with edition or dictionary evidence and local cues. This pilot supports keeping experimental association and WordNet scoring outside the reading path. The sample represents one reader and four chapters.

## Sources and reproducibility

Robyn Speer’s wordfreq supplies the frequency baseline, and Princeton WordNet 3.0 supplies sense keys and tagged counts for the experiment. The English wordfreq list treats *capataz* as unlisted, while the Spanish list contains it. The shipped glosses credit Wiktionary contributors with permanent revision links. Open English WordNet offers versioned English synsets, and Wiktextract offers entry-language tags and English definitions for borrowings. The Standardized Project Gutenberg Corpus is a historical alternative with per-book counts and ordered tokens. The patch documents the credits and licenses for each, and supplies the notices for the data used. [wordfreq](https://github.com/rspeer/wordfreq/blob/912caf64b657478d1dff1138efdc078947d54bb1/NOTICE.md) · [WordNet](https://wordnet.princeton.edu/license-and-commercial-use) · [Open English WordNet](https://github.com/globalwordnet/english-wordnet/releases/tag/2024-edition) · [Wiktextract](https://kaikki.org/dictionary/rawdata.html) · [Historical corpus](https://zenodo.org/records/2422561)

The included comparison verifies three pinned input hashes. Its recorded result reproduced exactly, and regeneration of the frequency table was byte-identical (SHA-256 `e4a7b7236440d7fe5a5e8d839da7f69c91741e9789b293b246263274554afb55`).

## Verification

- A local HTTP run against the complete pinned novel issued fourteen word questions three reading turns after their first appearance. All returned the expected sense and a dictionary source, and checking the bookmarked place before and after each question returned the same text.
- The host race suite, Go vet, host build, live edition checks and full-edition ranking test passed with Go 1.23.12. The optional compiled Idriç grammar comparison was skipped. The checked-in grammar tables were unchanged.
- Local signed SMS callbacks reconstructed 10,578 passages across the four pinned books in 10,582 text-bearing replies. All four book checksums matched. Physical carrier delivery was outside the test.
- The unified diff passed `git apply --check --whitespace=error-all` against a pristine copy of the base revision. SHA-256 of `nostromo-vocabulary.patch` is `8e6588f102db9cccee5dc7040ccde3e4bf2ca26e3d7bdcfec0676a13b1b32189`.
