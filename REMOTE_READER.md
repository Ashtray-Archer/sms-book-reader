# Reading by text

Say `read Infierno` or `quiero leer el libro 2`. The reply is the opening in Aranda y Sanjuán’s Spanish, or the passage you last read in that book. Say `siguiente` or `keep reading` for the next passage. Returning later with `pick up where I left off` rereads your saved passage. Each book keeps its own place. A new reader can send `hi` for the numbered shelf. `#` brings it back at any time.

| Text | Reply |
| --- | --- |
| `keep reading`, `siguiente`, `0` | The next reading passage |
| `read that again`, `otra vez`, `00` | The passage in view |
| `show me the previous passage`, `back`, `B` | Go back in the reading sequence. `Next` then replays the exact passage you saw. |
| `show me canto I, verses 13–30` | Look up a cited passage while keeping your reading place. |
| `pick up where I left off` | Return to the saved reading passage after a lookup or an interruption. `Next` goes directly to the next reading passage. |
| `what does piélago mean?`, `playa?` | Vocabulary or an edition note when one is available for the passage in view. |
| `the second one in Italian?` | Italian lines aligned with the second occurrence of the last word discussed in the Spanish passage. |
| `does he use it again?`, `does playa occur again?` | Up to three later occurrences in the current edition, starting after the passage in view. |
| `more matches`, `más resultados` | The next three occurrences. Each new list numbers its own choices from 1. |
| `read from the second one`, `read from 2` | Open the passage containing the chosen occurrence from the latest list. `Back` restores the previous reading place. |
| `compare translations`, `en paralelo` | Italian and historical Spanish, followed by the working Spanish when available for the whole passage. |
| `and in Italian?`, `IT` | Just the Italian, with verse breaks. `OTRA` shows the working Spanish. |
| `reading notes`, `*` | Commentary or edition footnotes for the passage in view. |
| `where` | The chapter or canto and the opening words of the passage in view. |
| `longer`, `shorter` | Change the next turn’s length, starting at the first unread words. |
| `what books are available?`, `#` | The shelf. The old numeric shelf shortcuts still work. |

A cited lookup becomes the passage in view. Questions, comparisons and rereads refer to that passage until you return to reading. `Back` during a lookup returns directly to the reading passage. Silence keeps your place. The personal label `libro 2` means *Infierno*. Bare digits still refer to the numbered shelf.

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

## Try a conversation

From a checkout with Go 1.23 or later, run `go run ./cmd/remote-reader`. This shows the shelf or reopens the passage you were viewing, including a cited detour. Type replies as you would on the phone. Return alone means next in the terminal. `quit` or end of input closes it.

For a separate test reader, use `go run ./cmd/remote-reader chat example`. The single-message interface is `go run ./cmd/remote-reader message example '0'`. Both use the same handler and bookmarks as HTTP. The default state directory is `~/.local/state/sms-book-reader/remote`. Set `SMS_READER_HOME` to choose its parent.

The first selection downloads the pinned edition over HTTPS. The reader verifies its Git blob before writing a private local cache. Later visits can use that cache offline. The catalog also includes the Gutenberg editions of [Nostromo](https://www.gutenberg.org/ebooks/2021) and [Alice’s Adventures in Wonderland](https://www.gutenberg.org/ebooks/11).

## SMS transport

`go run ./cmd/remote-reader serve 127.0.0.1:8788` starts the HTTP integration endpoint. A gateway submits `POST /inbound` with a JSON body such as `{"id":"message-001","from":"example","body":"hi"}`. The reply contains an `outbound` array of `{to,body}`. Set `SMS_BOOK_HTTP_TOKEN` for bearer authentication. A non-loopback listener requires a token. `GET /health` reports availability.

A live phone number still needs a carrier adapter for authenticated inbound messages, outbound delivery, SMS segmentation and delivery receipts. The integration endpoint returns the proposed response to its caller. The reader runs one process per state directory. It saves each sender’s state in a private file by atomic replacement and remembers the last 32 inbound IDs for retries. A retry of an identical message ID and body returns the original response. A carrier adapter needs a durable outbox to recover a failed outbound send after a bookmark has been stored.

Bookmarks and cited lookups identify byte ranges in the normalized, pinned edition. A 240-character bookmark from the earlier remote reader still identifies the words it displayed. The next turn continues at the first unread word, even if the old boundary fell inside a sentence. Bookmarks that already store byte ranges keep their ranges. The earlier fixture-based jog keeps its own state.

## Verification

`go test -race ./...` exercises keypad and conversational input, whole reading units, cited lookups, exact back/forward replay, the translation layers, footnotes, restart, migration, retries and HTTP ingress. `go vet ./...` checks the packages. `SMS_READER_LIVE=1 go test -run TestLive -v ./internal/remote` verifies the three complete book sources plus the aligned Italian and working Spanish against the pinned reading project.

## The contextual grammar

The Go reader embeds the phrase grammar, ordinal spellings and rules for resolving “it” emitted by `ForwardReading.idric`. It interprets these tables in the standard binary. Changing the parser requires regenerating the TSV files. The same Idriç source also models the saved passage, the passage in view, and a selection from the latest search results. The running service checks the edition and its persisted source offsets when it resolves a choice. [Source and reproduction instructions](examples/autogenerated/contextual-reader-questions/attempt.md)
