# What does a word refer to in an SMS reader?

A sender looking at Infierno I.22–27 can ask `playa?` and get *riva*. A sender looking at I.28–30 can send the same bytes and get *piaggia*. When both passages are visible, both occurrences deserve an answer. A lookup elsewhere in the book can change what is in view while the reading bookmark stays at an earlier passage.

## Type sketch before the experiment

An edition identifies a work and a pinned text. A passage belongs to one edition and has an address and an ordered list of word keys. An edition can be loaded at runtime. The collection of books is open.

A reading context is a shelf or an open book with a saved passage and a list of passages in view. The list can represent a study detour. An occurrence identifies a particular position among the words of a particular visible passage. Two copies of the same spelling have different occurrence proofs, even within one passage. A note is attached to one of those positions. To bind an editorial record, check the spelling and its occurrence number against the source words. A matching location establishes where the note applies. Judging its commentary still requires a reader or editor.

The surface recognizer maps decoded text to a possible instruction or question. The resolver takes a reading context and returns an intent indexed by that very context. Explaining a word requires at least one located occurrence. The zero-match, multiple-match and present-without-a-note cases have distinct replies. Advancing requires an open book and addresses the saved reading place. A study answer's before and after bookmarks are the same index.

The acceptance cases use the same resolver for Aranda and Conrad, accept questions with or without punctuation, and decline an unsupported multiword question. Two essential negative checks are an occurrence borrowed from another edition and a study reply attributed to a different bookmark.

The public Go reader reviewed for this experiment is at `7cfffafd38dd8403e04e4940398c0f56998cafdc`. The reader supports looking at I.13–30 while keeping a bookmark at I.4–9. This experiment explores what guarantees the language can enforce for that interaction.

## How much to infer

Resolve a missing reference from the displayed text and the choices just offered. When two occurrences have different senses, give both with their addresses. That lets the sender say “the second one in Italian?” in one turn. Opening another edition or passage creates a new view. A request for the previous view’s second choice then needs a fresh reference.

A word question and a forward search are different requests. “What does _playa_ mean?” asks about the displayed words. “Does _playa_ occur again?” asks where it appears later. The latter belongs in a search operation that preserves the reading place. Moving to a search result takes an explicit reading instruction. The example handles word questions, ordered follow-ups, and Italian parallels. It reports a request outside that small grammar instead of offering a definition for a different question.

## Executable example

`ReaderQuestions.idric` uses these relationships.

- `Note passage` identifies an edition and address. Its word position proves membership in the normalized words of that passage.
- `Occurrence word shown` identifies a particular copy of the word in one of the passages in view. A topic retains these positions in the order offered.
- `Coverage language shown` requires an available alignment for every requested segment and evidence that the counterpart is in the requested language.
- `resolve : (context : Context) → Text → Intent context` can return an action that uses an open book only when a book is open.
- `StudyReply shown before after` has one constructor. Both bookmark indices are the same. The dispatcher restores the reading session from that index and can retain a new conversational topic.

The corpus loader in this example uses excerpts and authored alignments from the reader fixtures. It checks word positions dynamically. A book’s source identity, transcription and editorial alignments are inputs. A deployed loader must verify them against its pinned edition. The Go reader already performs the whole-source identity check. A type can stop an accepted note being used at another address. Whether the note is a good reading remains an editorial question.

## Original word-question experiment

The tested compiler is [Idriç at b2f4c24](https://github.com/isomorphisms/Idric/commit/b2f4c2488d0aa55cd947535eb9b61ff0e6bba963), bootstrapped on x86-64 Linux with the repository’s pinned threaded Chez. The original source SHA-256 was `913e99f5633d949a8554f06624705a94534133dc124bd43b1eec7f1165945620`.

From the example directory with that compiler and its base library available, the built compiler ran `idris2 --cg chez -o reader-questions ReaderQuestions.idric`. The host executable `build/exec/reader-questions` passed 18 reply checks and two invalid note attachments. The canonical `edric --emit-one-step` also accepted the same source.

Seven rejected definitions were checked separately and are retained in the source as expected type errors. They try to reuse a note after changing only the edition fingerprint, reuse a note at a different address with identical words, reuse the last word choices across views, move a study bookmark, advance an empty shelf, use an English alignment as Italian, and return an alignment absent from the edition record.

The semantic core ran at the host boundary. That original experiment exercised the study model on excerpts. Its navigation result identifies the bookmark from which the reader should advance. The first experiment left forward search for the next operation. It exposed no compiler blocker.

## Three turns from the host run

```text
playa?
I.22–27 — riva, the shore
I.28–30 — piaggia, the slope
the second one in Italian?
Poi ch’èi posato un poco il corpo lasso,
ripresi via per la piaggia diserta,
sì che ’l piè fermo sempre era ’l più basso.
next?
Continue after I.4–9
```

## Forward search and explicit relocation

`ForwardReading.idric` imports the original passage, occurrence and topic definitions. `SearchOrigin` holds the bookmark, the view and a storage-supplied sequence of later passages in the same edition. `Offer origin term` numbers occurrences in that sequence. Two uses in one passage get two choices. Each page offers up to three choices, and an explicit request can fetch the next three. An earlier lookup can be the starting point even when the reader has a later reading bookmark.

`SearchReply` has equal before and after bookmark indices. `Move offered request target` requires evidence that the selected ordinal denotes that exact occurrence in that exact offer. Its only constructor requires the request to be `StartReading`. Offering Italian for the second word occurrence uses a separate request. The Go adapter independently validates its persisted source identity, view, bookmark and byte spans when it handles an actual SMS. It owns the ordering of those source bytes. The Idriç example assumes the storage adapter supplied the correct suffix.

The word “it” acquires a referent through one checked function. A word previously located in the view or named in a search supplies the spelling. With no subject, the reply asks which word. An Italian comparison provides two editions, so the reply asks which text the reader means. The comparison case requires evidence that the aligned Italian passage belongs to the visible source. The `references` command evaluates this function on witnessed contexts and emits its decisions for the SMS service.

The same ordered list of 35 rules drives the Idriç parser and generates the table consumed by the Go reader. `grammar` emits a tag and one token pattern per line separated by a tab. `ordinals` emits the nine named ordinal spellings. `parse` prints the tag and any captured word or 1-based ordinal. A standalone word question requires a trailing question mark. A phrase such as “qué significa playa” supplies the request on its own. Search terms preserve accents. The input accepts ASCII and Latin-1 letters, plus an apostrophe or hyphen between letters. The curly apostrophe is standardized to a straight apostrophe. The reader dispatches shelf and navigation commands before consulting this grammar.

From the SMS reader repository root, set `idric` to the absolute path to an Idriç checkout at `b2f4c2488d0aa55cd947535eb9b61ff0e6bba963`. Bootstrap that compiler once with its `./edric bootstrap` command. On x86-64 Linux, the pinned threaded Chez is 10.4.1. To rebuild the source, verify the proof cases and regenerate the embedded tables, run the following commands.

```sh
reader=$(pwd)
example="$reader/examples/autogenerated/contextual-reader-questions"
export PATH="$idric/_/.tools/bin:$PATH"
export IDRIS2_PREFIX="$idric/_/bootstrap-build"
export IDRIS2_PATH="$idric/_/libs/prelude/build/ttc:$idric/_/libs/base/build/ttc:"
cd "$example"
"$idric/_/build/exec/idris2" --cg chez -o forward-reading ForwardReading.idric
resolver="$example/build/exec/forward-reading"
"$resolver" check
"$resolver" parse 'does he use it again?'
"$resolver" grammar > "$reader/internal/remote/reader_grammar.tsv"
"$resolver" ordinals > "$reader/internal/remote/reader_ordinals.tsv"
"$resolver" references > "$reader/internal/remote/reader_references.tsv"
cd "$reader"
SMS_READER_IDRIC="$resolver" go test -count=1 -run TestContextGrammar ./internal/remote
```

The host run passed the forward-search checks and the original word-question checks. The compiler rejected eight additional definitions for using another edition, a stale view, a stale bookmark, another query, a changed bookmark during a search, a missing result ordinal, an implicit relocation, and a parallel absent from the view. The repository’s one-step emitter typechecked the final forward-search source at SHA-256 `cdaacbbd2a89fe3de8273386a8ea0dfac12d8f6331bae3aa8abf328f053fe51a`. No compiler change or fallback was required. The remaining boundary is reconstruction of occurrence evidence from persisted edition bytes. Moving that check into Idriç would require the compiler-backed program to independently derive the same byte spans from a pinned full edition after a restart.
