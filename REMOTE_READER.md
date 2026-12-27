# Reading by text

Send `#` for the opening shelf or `#1` for all books. `#5` opens the catalog at the first history title. The editor chooses which books to display on entry by giving them an `opening_label` in [books.json](cmd/remote-reader/books.json). New books go at the end so existing numbers keep working. The opening shelf fits in one SMS.

| Text | Opens |
| --- | --- |
| `1` | *Nostromo*, [Project Gutenberg 2021](https://www.gutenberg.org/ebooks/2021) |
| `3` or `mi Dante` | *Infierno*, [Manuel Aranda y Sanjuán](https://github.com/walnut-burgundy/mi-Dante/tree/40a1a17e9ad358d44300c0f4ebdb8e43444017e4/traducciones/Manuel-Aranda-y-Sanjuan) |
| `4` | *Inferno*, [Henry Wadsworth Longfellow](https://standardebooks.org/ebooks/dante-alighieri/the-divine-comedy/henry-wadsworth-longfellow) |
| `31` or `Holmes` | [“A Scandal in Bohemia”](https://standardebooks.org/ebooks/arthur-conan-doyle/the-adventures-of-sherlock-holmes), the first story in *The Adventures of Sherlock Holmes* |
| `32` or `Frost` | [“The Death of the Hired Man”](https://standardebooks.org/ebooks/robert-frost/north-of-boston), from *North of Boston* |
| `33` or `Oberlin` | [Knowledge and Reality](internal/remote/oberlin/README.md), a partial adaptation of Megan Wallace’s spring 2010 course. |
| `34` | Companion texts. Try `34 1` for Descartes, then `33` to return to the guide. |

Send `1 2 1` for part two, chapter one of *Nostromo*. Its three parts restart the chapter numbering. Parts one and two have eight chapters apiece, and part three has thirteen. The first number selects the book. Send `4 5` or `BOOK 4 5` for Longfellow’s canto V. Send `0` for the next tercet. Canto numbers work the same way in Spanish, for example `3 5`. An invalid address leaves the current book and bookmark alone.

Say `read Infierno` or `quiero leer el libro 2`. The reply is the opening in Aranda y Sanjuán’s Spanish, or the passage you last read in that book. Say `siguiente` or `keep reading` for the next passage. Returning later with `pick up where I left off` rereads your saved passage. Each book keeps its own place. A new reader can send `hi` for the numbered shelf. `#` brings it back at any time.

| Text | Reply |
| --- | --- |
| `keep reading`, `siguiente`, `0` | The next reading passage |
| `read that again`, `otra vez`, `00` | The passage in view |
| `show me the previous passage`, `back`, `B`, `000` | Go back in the reading sequence. `Next` then replays the exact passage you saw. |
| `show me canto I, verses 13–30` | Look up a cited passage while keeping your reading place. |
| `pick up where I left off` | Return to the saved reading passage after a lookup or an interruption. `Next` goes directly to the next reading passage. |
| `what does piélago mean?`, `playa?` | Vocabulary or an edition note when one is available for the passage in view. |
| `the second one in Italian?` | Italian lines aligned with the second occurrence of the last word discussed in the Spanish passage. |
| `does he use it again?`, `does playa occur again?` | Up to three later occurrences in the current edition, starting after the passage in view. |
| `more matches`, `más resultados` | The next three occurrences. Each new list numbers its own choices from 1. |
| `read from the second one`, `read from 2` | Open the passage containing the chosen occurrence from the latest list. `Back` restores the previous reading place. |
| `compare translations`, `en paralelo` | Italian and historical Spanish, followed by the working Spanish when available for the whole passage. |
| `and in Italian?`, `IT` | Just the Italian, with verse breaks. `OTRA` shows the working Spanish. |
| `4 5`, `BOOK 4 5` | Begin reading Longfellow’s canto V. The next text continues at verse 4. |
| `read from canto V` | Set the bookmark to that canto in the active Dante edition. `B` returns to the previous reading place. |
| `EDITION` | Identify the active edition and its source without moving the bookmark. |
| `reading notes`, `*` | Commentary or edition footnotes for the passage in view. |
| `where` | The part and chapter or canto, source word range and, when space allows, the opening words. |
| `longer`, `shorter` | Change the next turn’s length, starting at the first unread words. |
| `#`, `#1`, `#5` | Opening picks, full catalog, or catalog from number 5. |
| `1 SMS`, `NORMAL` | Limit new replies to one estimated SMS segment, or restore the usual reading pace. |

A cited lookup becomes the passage in view. Questions, comparisons and rereads refer to that passage until you return to reading. `Back` during a lookup returns directly to the reading passage. Silence keeps your place. Longfellow’s English edition (book 4, or `read Longfellow`) supports canto and verse lookup across all 34 cantos. A range includes each whole tercet it touches, or the canto’s single closing line. The personal label `libro 2` means *Infierno*. Bare digits still refer to the numbered shelf.

## A turn in *Infierno*

`Quiero leer el Infierno`

> A la mitad del viaje de nuestra vida me encontré en una selva obscura, por haberme apartado del camino recto.

`¿Y en italiano?`

> Nel mezzo del cammin di nostra vita\
> mi ritrovai per una selva oscura,\
> ché la diritta via era smarrita.

`Siguiente`

> ¡Ah! Cuán penoso me sería decir lo salvaje, áspera y espesa que era esta selva, cuyo recuerdo renueva mi pavor, pavor tan amargo, que la muerte no lo es tanto. Pero antes de hablar del bien que allí encontré, revelaré las demás cosas que he visto.

The default Spanish text is Manuel Aranda y Sanjuán’s whole *Infierno*. Its numbered edition notes are available where their markers occur. You can look up the start of any canto. Verse lookup, Italian alignment and original-text comparisons cover canto I, verses 1–30. The working Spanish covers verses 13–30. A requested verse range may expand to keep a complete Spanish sentence, and the citation reflects the range you receive. For example, looking up verses 21–22 returns verses 19–27. Asking `playa?` over verses 13–30 brings up both *riva* (the shore) and *piaggia diserta* (the hillside). [Edition, Italian, working translations and reading notes](https://github.com/walnut-burgundy/mi-Dante/tree/40a1a17e9ad358d44300c0f4ebdb8e43444017e4)

Suppose your bookmark is at I.4–9 and you look up I.22–30. Aranda's prose joins verse 22 to the preceding sentence, so the displayed citation begins at verse 19. Text `playa?`. Aranda uses that word twice in view. Asking `the second one in Italian?` gives the tercet containing *piaggia diserta*. You can still send `Back` to return to I.4–9.

From the same word discussion, `does he use it again?` searches Aranda’s Spanish. It offers *playa desierta* in canto II, *playa por otra orilla* in III, and *playa gris e infecta* in VII. If you have just viewed the Italian, `find playa ahead` names the Spanish word explicitly. The search leaves your bookmark at I.4–9. `Read from the second one` opens the sentence in III containing “Llegarás a la playa por otra orilla”. `Next` continues there. Closing the reader and reopening it between the search and your choice preserves the list.

An ordinary reading turn contains only the literature. Prose turns at sentence or paragraph boundaries. Verse retains its line breaks. A complete sentence or stanza can run past the preferred length. Each reading turn is one logical reply, even if a carrier would use several SMS segments for it.

## The English *Inferno*

Text `4` to receive Longfellow’s opening.

> Midway upon the journey of our life\
> I found myself within a forest dark,\
> For the straightforward pathway had been lost.

The reader preserves the edition’s punctuation and verse breaks, including a canto’s final single line. Endnote callouts, canto synopses and the preface sit outside the reading sequence. `canto V` visits the passage temporarily. `4 5` sets the English bookmark there. The existing `read Inferno` shortcut continues to open the Spanish edition. [Standard Ebooks edition translated by Henry Wadsworth Longfellow](https://standardebooks.org/ebooks/dante-alighieri/the-divine-comedy/henry-wadsworth-longfellow)

## Short readings

The [Doyle source](https://github.com/standardebooks/arthur-conan-doyle_the-adventures-of-sherlock-holmes/blob/c01033faf1a518ce2d24cc1bfa0f7b96c6a370a4/src/epub/text/a-scandal-in-bohemia.xhtml) contains three chapters. The reader takes all 259 paragraphs in order, including the letters and Irene’s signature. It retains inline words and punctuation, removes invisible word joiners and folds typesetting spaces.

The [Frost source](https://github.com/standardebooks/robert-frost_north-of-boston/blob/1d782dcbc0bff98496cdc28c9f9ead89e2f70a9b/src/epub/text/north-of-boston.xhtml#L103-L487) contains several poems. The reader selects only `the-death-of-the-hired-man`. The 175 displayed lines include lines shared between speakers. At the normal pace, 43 editorial breaks keep exchanges together, including the two definitions of home and the last question and answer. The line count and text digest protect these choices if the edition changes.

Both files were readable without an account or a loan. Standard Ebooks describes the source texts as believed to be in the US public domain and dedicates its contributions under CC0. See the publisher’s notices for [Doyle](https://github.com/standardebooks/arthur-conan-doyle_the-adventures-of-sherlock-holmes/blob/c01033faf1a518ce2d24cc1bfa0f7b96c6a370a4/src/epub/text/uncopyright.xhtml) and [Frost](https://github.com/standardebooks/robert-frost_north-of-boston/blob/1d782dcbc0bff98496cdc28c9f9ead89e2f70a9b/src/epub/text/uncopyright.xhtml).

## Try a conversation

From a checkout with Go 1.23 or later, run `go run ./cmd/remote-reader`. This shows the shelf or reopens the passage you were viewing, including a cited detour. Type replies as you would on the phone. Return alone means next in the terminal. `quit` or end of input closes it.

For a separate test reader, use `go run ./cmd/remote-reader chat example`. The single-message interface is `go run ./cmd/remote-reader message example '0'`. Both use the same handler and bookmarks as HTTP. The default state directory is `~/.local/state/sms-book-reader/remote`. Set `SMS_READER_HOME` to choose its parent.

Run `go run ./cmd/remote-reader cache-books picks` with the service’s `SMS_READER_HOME` to verify the six opening selections ahead of time. Omit `picks` for all 34 entries. The two Oberlin entries are embedded and need no network. It prints the verified source identity for each edition and creates no reader records. With an empty cache, selecting a remote book downloads its pinned edition over HTTPS. The reader verifies its Git blob before writing a private local cache. Later visits can use that cache offline. The catalog also includes the Gutenberg editions of [Nostromo](https://www.gutenberg.org/ebooks/2021) and [Alice’s Adventures in Wonderland](https://www.gutenberg.org/ebooks/11).

## History reading lists

Text `6` or `READ paine` to open *Common Sense*. Text `EDITION` to check the translation or printing. Course pages and editor introductions may differ. Some selections begin at the first assigned passage. The opening position for each is recorded in [the catalog](cmd/remote-reader/books.json).

| Key | Command | Text and source |
| --- | --- | --- |
| 5 | `READ mines` | [King Solomon’s Mines](https://www.gutenberg.org/ebooks/2166) |
| 6 | `READ paine` | [Common Sense](https://www.gutenberg.org/ebooks/147) |
| 7 | `READ taras` | [Taras Bulba and Other Tales](https://www.gutenberg.org/ebooks/1197) |
| 8 | `READ prince` | [The History of Mary Prince](https://www.gutenberg.org/ebooks/17851) |
| 9 | `READ northup` | [Twelve Years a Slave](https://www.gutenberg.org/ebooks/45631) |
| 10 | `READ locke` | [Second Treatise of Government](https://www.gutenberg.org/ebooks/7370) |
| 11 | `READ hugo` | [Napoleon the Little](https://www.gutenberg.org/ebooks/20580) |
| 12 | `READ engels` | [The Condition of the Working-Class in England in 1844](https://www.gutenberg.org/ebooks/17306) |
| 13 | `READ federalist` | [The Federalist Papers](https://www.gutenberg.org/ebooks/1404) |
| 14 | `READ stowe` | [Uncle Tom’s Cabin](https://www.gutenberg.org/ebooks/203) |
| 15 | `READ dubois` | [The Souls of Black Folk](https://www.gutenberg.org/ebooks/408) |
| 16 | `READ equiano` | [The Interesting Narrative of the Life of Olaudah Equiano](https://www.gutenberg.org/ebooks/15399) |
| 17 | `READ douglass` | [Narrative of the Life of Frederick Douglass, an American Slave](https://www.gutenberg.org/ebooks/23) |
| 18 | `READ alcott` | [Hospital Sketches](https://www.gutenberg.org/ebooks/3837) |
| 19 | `READ manifesto` | [The Communist Manifesto](https://www.gutenberg.org/ebooks/61) |
| 20 | `READ apology` | [Apology](https://www.gutenberg.org/ebooks/1656) |
| 21 | `READ germinal` | [Germinal](https://www.gutenberg.org/ebooks/56528) |
| 22 | `READ yellow-wallpaper` | [The Yellow Wallpaper](https://www.gutenberg.org/ebooks/1952) |
| 23 | `READ herodotus` | [The History of Herodotus, Volume II](https://www.gutenberg.org/ebooks/2456) |
| 24 | `READ thucydides` | [The History of the Peloponnesian War](https://www.gutenberg.org/ebooks/7142) |
| 25 | `READ anabasis` | [Anabasis](https://www.gutenberg.org/ebooks/1170) |
| 26 | `READ hellenica` | [Hellenica](https://www.gutenberg.org/ebooks/1174) |
| 27 | `READ philippic` | [Third Philippic](https://www.gutenberg.org/ebooks/9061) |
| 28 | `READ iliad` | [The Iliad](https://www.gutenberg.org/ebooks/2199) |
| 29 | `READ odyssey` | [The Odyssey](https://www.gutenberg.org/ebooks/1727) |
| 30 | `READ atreus` | [The House of Atreus](https://www.gutenberg.org/ebooks/8604) |

Use `go run ./cmd/remote-reader books` for the unpaged catalog. After caching the full catalog, `SMS_READER_HISTORY=1 SMS_READER_COMPLETE_CACHE="$SMS_READER_HOME/remote" go test -count=1 ./internal/remote` checks all 26 additions offline when SMS_READER_HOME is set. It opens each edition, advances and goes back, then resumes by keypad number.

## SMS transport

`go run ./cmd/remote-reader serve 127.0.0.1:8788` starts the HTTP integration endpoint. A gateway submits `POST /inbound` with a JSON body such as `{"id":"message-001","from":"example","body":"hi"}`. The reply contains an `outbound` array of `{to,body}`. Set `SMS_BOOK_HTTP_TOKEN` for bearer authentication. A non-loopback listener requires a token. `GET /health` reports availability.

For a Twilio SMS number, configure its incoming-message webhook as a form POST to the public HTTPS path `/twilio/inbound`. Run `go run ./cmd/remote-reader serve-twilio` behind your HTTPS reverse proxy. It listens on `127.0.0.1:8788` by default. Supply `SMS_BOOK_TWILIO_URL` with the exact public URL (no query or fragment) and `TWILIO_AUTH_TOKEN` with the account auth token used to sign callbacks. The handler verifies the signature against the configured URL and returns the reply as one TwiML `Message`. The provider handles transmission. This setup supports auth-token signing. [Twilio webhook signatures](https://www.twilio.com/docs/usage/security#validating-requests) · [TwiML Message](https://www.twilio.com/docs/messaging/twiml/message)

Use `?` for reader help. The adapter leaves carrier control words such as STOP, START and HELP to the provider. For a US short code, configure those responses in its Messaging Service. Disable Smart Encoding to preserve the edition’s punctuation. A receipt from this reader records what it returned to the gateway. Handset delivery is a separate event. [Twilio opt-out handling](https://www.twilio.com/docs/messaging/tutorials/advanced-opt-out) · [SMS encoding](https://www.twilio.com/docs/glossary/what-sms-character-limit)

One turn may travel in multiple carrier segments. `1 SMS` is a per-reader option for a phone that has trouble reassembling long messages. It works in the terminal too. Each reply, including its continuation prompt, fits the estimated 160 GSM septets or 70 UTF-16 units. Some characters use two units. A short reply limit can require more requests and more total segments. `NORMAL` restores the usual length. When a reply exceeds the provider’s message limit, the reader sends a portion ending with `[Text 0 for more.]`. Text `0` to receive the unread portion, or `00` to repeat the displayed portion. The reader stores the visible source offsets and the end of the whole passage. The remainder survives a restart. Back and forward retain up to 20 recent reading steps, including parts of a long passage. A comparison or a note has its own continuation. Text the book number to return to your reading place. A partial Spanish passage can give you a verse lookup for the complete comparison. Each incoming reading request produces at most one reply.

The reader saves bookmarks and the last 32 inbound IDs per sender in private files by atomic replacement. A retry with the same ID and body returns its original reply. On Linux, Android, macOS and supported BSD hosts, the CLI and server lock each reader’s transaction across processes sharing a local state directory. Use one process per state directory on other hosts.

Bookmarks and cited lookups identify byte ranges in the normalized, pinned edition. A 240-character bookmark from the earlier remote reader still identifies the words it displayed. The next turn continues at the first unread word, even if the old boundary fell inside a sentence. Bookmarks that already store byte ranges keep their ranges. The earlier fixture-based jog keeps its own state.

## Verification

`go test -race ./...` exercises keypad and conversational input, whole reading units, cited lookups, exact back/forward replay, the translation layers, footnotes, restart, migration, retries and HTTP ingress. `go vet ./...` checks the packages. `SMS_READER_LIVE=1 go test -run TestLive -v ./internal/remote` verifies the four complete book sources plus the aligned Italian and working Spanish against the pinned reading project.

To read the five remote opening selections and *Alice* from start to finish through signed test callbacks in both modes, run `SMS_READER_COMPLETE=1 go test -count=1 -v -run '^Test(CompleteBooksThroughSMS|NostromoAndDanteByKeypad|HiredManExchanges)$' ./internal/remote`. The test compares replies with checksums derived from the source texts. Set `SMS_READER_COMPLETE_CACHE` to a cache directory containing `books/` to run offline. The test creates fresh reader state and sends no messages over a carrier.

## The contextual grammar

The Go reader embeds the phrase grammar, ordinal spellings and rules for resolving “it” emitted by `ForwardReading.idric`. It interprets these tables in the standard binary. Changing the parser requires regenerating the TSV files. The same Idriç source also models the saved passage, the passage in view, and a selection from the latest search results. The running service checks the edition and its persisted source offsets when it resolves a choice. [Source and reproduction instructions](examples/autogenerated/contextual-reader-questions/attempt.md)
