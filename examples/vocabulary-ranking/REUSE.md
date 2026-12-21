# Dictionaries and frequency data for the SMS reader

## Surface frequency

Robyn Speer's **wordfreq** combines sources through about 2021. These measurements use the English large list at revision `912caf64b657478d1dff1138efdc078947d54bb1`, SHA-256 `dffae8066b78dce0a6667cf5f58e567054f902674667090a7ac8a8a44628b05c`. Frequency data are CC BY-SA 4.0. The software is Apache 2.0. Credit Speer and retain the upstream notices when redistributing derived tables. [English data](https://github.com/rspeer/wordfreq/blob/912caf64b657478d1dff1138efdc078947d54bb1/wordfreq/data/large_en.msgpack.gz) · [NOTICE](https://github.com/rspeer/wordfreq/blob/912caf64b657478d1dff1138efdc078947d54bb1/NOTICE.md)

| English surface form | Zipf frequency | Unigram surprisal (bits) |
| --- | ---: | ---: |
| gig | 3.98 | 16.68 |
| vecchio | 2.54 | 21.46 |
| oleander | 2.18 | 22.66 |
| sepulchral | 1.96 | 23.39 |
| capataz | absent | unknown |
| lighter | 4.09 | 16.31 |
| note | 5.04 | 13.15 |

To reproduce, unpack gzip and MessagePack, discard the header, then find the lowercase spelling in zero-indexed bucket *i*. Its Zipf frequency is 9 − *i*/100 and its surprisal is (*i*/100) log₂(10). This measures the spelling across senses. *Lighter* includes uses for a flame and a cargo boat. In the same release *vecchio* has Zipf frequency 5.06 in Italian and *capataz* 3.13 in Spanish. English rarity can therefore help select a gloss for a borrowing even when the reader keeps English as the reading language.

For a historical comparison, Gerlach and Font-Clos’s **Standardized Project Gutenberg Corpus** release SPGC-2018-07-18 provides per-book counts (1.5 GB compressed), token sequences (6.4 GB), and language metadata. Its deposit specifies CC BY 4.0. An offline build can filter to English, exclude Conrad and duplicate editions, then compute frequency and window co-occurrence tables to ship separately. The published counts alone lose word order. [Frozen release and file checksums](https://zenodo.org/records/2422561) · [License record](https://api.datacite.org/dois/10.5281/zenodo.2422561)

## Senses and glosses

**Princeton WordNet 3.0** supplies English glosses, sense keys, and tagged counts in a 10.8 MB ZIP. The pinned NLTK archive has SHA-256 `cbda5ea6eef7f36a97a43d4a75f85e07fccbb4f23657d27b4ccbc93e2646ab59`. For *gig*, the captain's small boat has key `gig%1:06:01::` and zero tagged examples. The racing boat has one. A zero gives little evidence about which sense Captain Mitchell intends. Retain the Princeton copyright, terms, and disclaimer with any data extracts. [Archive](https://raw.githubusercontent.com/nltk/nltk_data/550b6625bcef1f2abff2ff770a5a0d272c9c6b2a/packages/corpora/wordnet.zip) · [License](https://wordnet.princeton.edu/license-and-commercial-use)

**Open English WordNet** offers versioned English synsets in GWN-LMF XML. The 2024 edition credits Princeton WordNet and the Open English WordNet team under the Princeton license and CC BY 4.0. Keep its release identifier with each synset so references survive changes between editions. [2024 release](https://github.com/globalwordnet/english-wordnet/releases/tag/2024-edition) · [Release license](https://github.com/globalwordnet/english-wordnet/blob/2024-edition/LICENSE.md)

**English Wiktionary via Wiktextract** supplies English glosses with explicit entry languages, including Italian *vecchio* and Spanish *capataz*. Kaikki reports the 2026-10-01 English Wiktionary dump, extraction dated 2026-10-30. The 2.9 GB compressed raw JSONL can be streamed once on a build machine. Preserve dump date, extractor revisions, archive digest, page revision, language, and sense for each imported entry. Credit Wiktionary contributors, link the entry, and retain its content license when adapting text. Wiktionary’s original text is dual licensed under CC BY-SA 4.0 and GFDL. Illustrations and quotations can have their own terms. [Raw data and extractor revisions](https://kaikki.org/dictionary/rawdata.html) · [Content terms](https://en.wiktionary.org/wiki/Wiktionary:Copyrights) · [Italian noun](https://en.wiktionary.org/wiki/Special:PermanentLink/93336018#Italian) · [Spanish noun](https://en.wiktionary.org/wiki/Special:PermanentLink/93738184#Spanish)
