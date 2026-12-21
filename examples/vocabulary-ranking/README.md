# Vocabulary suggestions in the opening four chapters of Nostromo

Send `words here` for the passage in focus or `words chapters 1-4` for the four opening chapters. The service sorts up to three frequency-measured spellings by rarity, followed by the first spelling absent from wordfreq, labeled “Unlisted.” First appearance breaks ties. English frequencies come from a 110 KiB table covering surface forms in the catalog's complete Nostromo. Projection to this edition keeps the table small enough to ship with the reader. The derived table is licensed CC BY-SA 4.0. Attribution is in [wordfreq-NOTICE.md](wordfreq-NOTICE.md).

## What the pilot measured

The input is Part First, chapters one through four, in the **reader's GITenberg edition**. Every whole form is eligible, including names, closed-class words, inflections, and compounds. Case and apostrophes are normalized. There is no lemmatization. Of 8,951 tokens, 2,473 have distinct spellings, 2,381 have measured frequencies and 92 fall outside the list.

The recorded vocabulary requests give eleven evaluation labels. Eight match after case normalization — gig, sepulchral, vecchio, capataz, cupola, jetty, intendencia, execrated. Three manually identified inflections match the reader's terms *lighterman*, *mirador* and *matrero* to the source's *lightermen*, *miradors* and *matreros*. The separate request to see an oleander gives a visual probe. The labels enter only after all rankings have been computed. This small, retrospective set describes one reader's interests. Other suggestions have unknown relevance. [Issue 5](https://github.com/Ashtray-Archer/sms-book-reader/issues/5) · [Issue 6](https://github.com/Ashtray-Archer/sms-book-reader/issues/6)

| Method | Score per spelling | Three measured suggestions, plus first unlisted | Gloss requests recovered |
|---|---|---|---|
| Unigram surprisal | −log₂ p, using wordfreq's English buckets | execrated, bos’n, shopkeeping + ox-hides | 1 of 11 |
| Local association | Surprisal plus the strongest supported positive PMI in the chapter span | shopkeeping, Giorgio’s, Signori + ox-hides | 0 of 11 |
| Sense-sensitive | Surprisal plus evidence for a less frequently tagged dictionary sense | execrated, bos’n, shopkeeping + ox-hides | 1 of 11 |

Association counts ordered target/neighbor pairs within four tokens in each direction, stopping at paragraph boundaries. Pair and marginal counts use the same event space. Pairs need two observations. Positive PMI is multiplied by count/(count + 5) to discount sparse counts. Self-pairs and a fixed list of function words are excluded as **cues**. Candidate words are unrestricted. This measures association *within this text*, which rewards repeated names and local collocations.

The sense experiment compares the distinct content words within twelve positions on either side of an occurrence to gloss and example words in Princeton WordNet 3.0. It requires a unique highest positive overlap. Otherwise it abstains. Its bonus is log₂[(1 + modal tagged count)/(1 + selected sense's tagged count)], maximized across occurrences of the same spelling. It compares senses across parts of speech and uses no syntactic parser. Monosemous forms receive no bonus. Missing corpus frequencies are unscored in all three methods. [Corpus and dictionary sources](REUSE.md)

| Spelling | Unigram rank | Association rank | Sense rank | What happened |
|---|---:|---:|---:|---|
| gig | 952 | 991 | 857 | The gloss comparison selected the captain's boat. Its single-bit bonus scarcely helps it surface. |
| vecchio | 178 | 45 | 182 | Repeated context raises its association score. English WordNet supplies no sense match. |
| oleander | 93 | 108 | 95 | The visual probe is outside the eleven definition requests. |
| sepulchral | 58 | 71 | 59 | Gloss overlap abstained. |
| capataz | — | — | — | 39th unlisted spelling in order of appearance. Its probability is unknown. |
| note | 1,844 | 1,907 | 658 | The algorithm chose *eminence* for Teresa's vocal note. This erroneous boost is visible in the sense rank. |
| spring | 1,757 | 1,825 | 1,905 | The water source received no unique sense match. |

In this span the simple frequency list recovers one documented request, while all three miss the boat use of *gig* in a short list. The live increment uses unigram ranking for requested suggestions. The two more complex methods are reproducible experiments. A direct question such as `gig?` bypasses ranking. [All probe scores, ranks, and selected sense keys](results.txt)

## Reproduce

Use Python 3.9+ and msgpack 1.x. Download the three pinned inputs on a build host. The experiment checks each SHA-256 before reading the data. The edition is public domain in the United States. Wordfreq's data and the resulting projection are CC BY-SA 4.0. Princeton's [WordNet notice](wordnet-LICENSE.txt) accompanies the sense experiment.

- [Nostromo, 2021-0.txt](https://raw.githubusercontent.com/GITenberg/Nostromo--A-Tale-of-the-Seaboard_2021/85749ffbe6ace88e5fb171e524b5f0fee04c44bd/2021-0.txt)
- [English large frequency buckets, large_en.msgpack.gz](https://raw.githubusercontent.com/rspeer/wordfreq/912caf64b657478d1dff1138efdc078947d54bb1/wordfreq/data/large_en.msgpack.gz)
- [Princeton WordNet 3.0, wordnet.zip](https://raw.githubusercontent.com/nltk/nltk_data/550b6625bcef1f2abff2ff770a5a0d272c9c6b2a/packages/corpora/wordnet.zip)

Run `compare.py --edition /path/to/2021-0.txt --wordfreq /path/to/large_en.msgpack.gz --wordnet /path/to/wordnet.zip --check` with Python. Pass `--write-table OUTPUT.tsv` to regenerate the embedded projection for a byte comparison. Set `SMS_READER_NOSTROMO_TEXT` to that same local book when running the Go tests to compare the runtime baseline to this independent reproduction.
