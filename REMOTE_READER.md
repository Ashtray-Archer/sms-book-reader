# Reading by text

Text `#` to list four books. Each number stays with its edition. Send `4 5` or `BOOK 4 5` to start the English *Inferno* at canto V in one exchange. Send `0` for the next tercet. Canto numbers work the same way in the Spanish edition, book 3.

Say `read Infierno` or `quiero leer el libro 2`. The reply is the opening in Aranda y Sanjuán’s Spanish, or the passage you last read in that book. Say `siguiente` or `keep reading` for the next passage. Returning later with `pick up where I left off` rereads your saved passage. Each book keeps its own place. A new reader can send `hi` for the numbered shelf. `#` brings it back at any time.

| Text | Reply |
| --- | --- |
| `keep reading`, `siguiente`, `0` | The next reading passage |
| `read that again`, `otra vez`, `00` | The passage in view |
| `show me the previous passage`, `back`, `B` | Go back in the reading sequence. `Next` then replays the exact passage you saw. |
| `show me canto I, verses 13–30` | Look up a cited passage while keeping your reading place. |
| `pick up where I left off` | Return to the saved reading passage after a lookup or an interruption. `Next` goes directly to the next reading passage. |
| `gig?`, `what does piélago mean?` | Look up the named word in the recent passages returned to this reader in this edition. Distinct readings can offer short quotations with letter choices. |
| `words here`, `words chapters 1-4` | Suggest up to three measured spellings and one unlisted spelling from the requested span in *Nostromo*. |
| `picture of an oleander?` | Return a botanical illustration link. After `oleander?`, `what does it look like?` also works. |
| `the second one in Italian?` | Italian lines aligned with the second occurrence of the last word discussed in the Spanish passage. |
| `does he use it again?`, `does playa occur again?` | Up to three later occurrences. A pronoun searches after the passage supplying the discussed word. Naming the word searches after the passage in view. |
| `more matches`, `más resultados` | The next three occurrences. Each new list numbers its own choices from 1. |
| `read from the second one`, `read from 2` | Open the passage containing the chosen occurrence from the latest list. `Back` restores the previous reading place. |
| `compare translations`, `en paralelo` | Italian and historical Spanish, followed by the working Spanish when available for the whole passage. |
| `and in Italian?`, `IT` | Just the Italian, with verse breaks. `OTRA` shows the working Spanish. |
| `4 5`, `BOOK 4 5` | Begin reading Longfellow’s canto V. The next text continues at verse 4. |
| `read from canto V` | Set the bookmark to that canto in the active Dante edition. `B` returns to the previous reading place. |
| `EDITION` | Identify the active edition and its source without moving the bookmark. |
| `reading notes`, `*` | Commentary or edition footnotes for the passage in view. |
| `where` | The chapter or canto and the opening words of the passage in view. |
| `longer`, `shorter` | Change the next turn’s length, starting at the first unread words. |
| `what books are available?`, `#` | The shelf. The old numeric shelf shortcuts still work. |

A cited lookup becomes the passage in view. Questions, comparisons and rereads refer to that passage until you return to reading. `Back` during a lookup returns directly to the reading passage. Silence keeps your place. Longfellow’s English edition (book 4, or `read Longfellow`) supports canto and verse lookup across all 34 cantos. A range includes each whole tercet it touches, or the canto’s single closing line. The personal label `libro 2` means *Infierno*. Bare digits still refer to the numbered shelf.

## Vocabulary in recent passages

After Captain Mitchell takes his passengers out to the steamer, you can read several more passages and still send `gig?`. The reader quotes the occurrence and gives the boat sense with a dictionary credit. If another recent passage supports a different sense, reply with the letter beside the wording you remember. `Go on` continues from your bookmark. On a keypad, `pielago?` can find *piélago*. An exact spelling such as Spanish *si* takes precedence over an accent-folded match such as *sí*.

Each edition keeps up to 20 recent ranges of returned passage text per sender. The ranges use byte offsets in the pinned edition. When a carrier reply stops partway through a sentence, the next lookup can use only the portion returned so far. Older bookmarks can recover the saved passage when its returned extent is known.

`Words here` ranks candidates from the visible passage. `Words chapters 1-4` extends that request to the entire opening four chapters, including pages you may read later. The comparison uses the observed reader questions from issues [5](https://github.com/Ashtray-Archer/sms-book-reader/issues/5) and [6](https://github.com/Ashtray-Archer/sms-book-reader/issues/6). Its [measurements and reproduction instructions](examples/vocabulary-ranking/README.md) cover unigram frequency, contextual association and WordNet senses. [Dictionary and corpus sources](examples/vocabulary-ranking/REUSE.md)

You can ask “Does his aloofness mean he won’t drink grog with the men?” after the lightermen describe their foreman. The reply points to their description and distinguishes the men’s fear from what the narrator says about his drinking. The prototype includes two such editorial readings. Other passage questions report when a reading is unavailable.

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

## Try a conversation

From a checkout with Go 1.23 or later, run `go run ./cmd/remote-reader`. This shows the shelf or reopens the passage you were viewing, including a cited detour. Type replies as you would on the phone. Return alone means next in the terminal. `quit` or end of input closes it.

For a separate test reader, use `go run ./cmd/remote-reader chat example`. The single-message interface is `go run ./cmd/remote-reader message example '0'`. Both use the same handler and bookmarks as HTTP. The default state directory is `~/.local/state/sms-book-reader/remote`. Set `SMS_READER_HOME` to choose its parent.

Run `go run ./cmd/remote-reader cache-books` with the same `SMS_READER_HOME` as the service to fetch, verify and parse all four editions before accepting texts. It prints the verified source identity for each edition and creates no reader records. With an empty cache, the first selection downloads its pinned edition over HTTPS. The reader verifies its Git blob before writing a private local cache. Later visits can use that cache offline. The catalog also includes the Gutenberg editions of [Nostromo](https://www.gutenberg.org/ebooks/2021) and [Alice’s Adventures in Wonderland](https://www.gutenberg.org/ebooks/11).

## SMS transport

`go run ./cmd/remote-reader serve 127.0.0.1:8788` starts the HTTP integration endpoint. A gateway submits `POST /inbound` with a JSON body such as `{"id":"message-001","from":"example","body":"hi"}`. The reply contains an `outbound` array of `{to,body}`. Set `SMS_BOOK_HTTP_TOKEN` for bearer authentication. A non-loopback listener requires a token. `GET /health` reports availability.

For a Twilio SMS number, configure its incoming-message webhook as a form POST to the public HTTPS path `/twilio/inbound`. Run `go run ./cmd/remote-reader serve-twilio` behind your HTTPS reverse proxy. It listens on `127.0.0.1:8788` by default. Supply `SMS_BOOK_TWILIO_URL` with the exact public URL (no query or fragment) and `TWILIO_AUTH_TOKEN` with the account auth token used to sign callbacks. The handler verifies the signature against the configured URL and returns the reply as one TwiML `Message`. The provider handles transmission. This setup supports auth-token signing. [Twilio webhook signatures](https://www.twilio.com/docs/usage/security#validating-requests) · [TwiML Message](https://www.twilio.com/docs/messaging/twiml/message)

Use `?` for reader help. The adapter leaves carrier control words such as STOP, START and HELP to the provider. For a US short code, configure those responses in its Messaging Service. Disable Smart Encoding to preserve the edition’s punctuation. A receipt from this reader records what it returned to the gateway. Handset delivery is a separate event. [Twilio opt-out handling](https://www.twilio.com/docs/messaging/tutorials/advanced-opt-out) · [SMS encoding](https://www.twilio.com/docs/glossary/what-sms-character-limit)

One turn may travel in multiple carrier segments. When a reply exceeds the provider’s message limit, the reader sends a portion ending with `[Text 0 for more.]`. Text `0` to receive the unread portion, or `00` to repeat the displayed portion. The remainder survives a restart. Each incoming reading request produces at most one reply.

The reader saves bookmarks and the last 32 inbound IDs per sender in private files by atomic replacement. A retry with the same ID and body returns its original reply. On Linux, Android, macOS and supported BSD hosts, the CLI and server lock each reader’s transaction across processes sharing a local state directory. Use one process per state directory on other hosts.

Bookmarks and cited lookups identify byte ranges in the normalized, pinned edition. A 240-character bookmark from the earlier remote reader still identifies the words it displayed. The next turn continues at the first unread word, even if the old boundary fell inside a sentence. Bookmarks that already store byte ranges keep their ranges. The earlier fixture-based jog keeps its own state.

## Verification

`go test -race ./...` exercises keypad and conversational input, whole reading units, cited lookups, exact back/forward replay, the translation layers, footnotes, restart, migration, retries and HTTP ingress. `go vet ./...` checks the packages. `SMS_READER_LIVE=1 go test -run TestLive -v ./internal/remote` verifies the four complete book sources plus the aligned Italian and working Spanish against the pinned reading project.

To read all four books from start to finish through signed test callbacks, run `SMS_READER_COMPLETE=1 go test -count=1 -v -run "^TestCompleteBooksThroughSMS$" ./internal/remote`. The test compares replies with checksums derived from the source texts. Set `SMS_READER_COMPLETE_CACHE` to a cache directory containing `books/` to run offline. The test creates fresh reader state and sends no messages over a carrier.

## The contextual grammar

The Go reader embeds the phrase grammar, ordinal spellings and rules for resolving “it” emitted by `ForwardReading.idric`. It interprets these tables in the standard binary. Changing the parser requires regenerating the TSV files. The same Idriç source also models the saved passage, the passage in view, and a selection from the latest search results. The running service checks the edition and its persisted source offsets when it resolves a choice. [Source and reproduction instructions](examples/autogenerated/contextual-reader-questions/attempt.md)
