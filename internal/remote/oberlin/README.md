# Knowledge and Reality by text

> Your phone lights up. "I'm outside." You recognize the number. Before you open the door, name one thing you know for certain. Keep that sentence.

Send **33**. Work through a few messages with **0**. When you put the phone down, keep your answer. Later you’ll try the same case with Descartes’s dream, Locke’s account of sight and Hume’s account of habit. By May, you have a different question. Is the visitor the person who promised yesterday to meet you?

This is a partial adaptation of [Megan Wallace’s spring 2010 Oberlin PHIL 120](https://www2.oberlin.edu/faculty/mwallace/Phil120S10Syllabus.html), sections 01 and 02. The dates are historical. It is a self-directed reading course. The reader takes navigation commands, not answers or submissions.

## Try six turns

In a checkout with Go 1.23 or later, run `go run ./cmd/remote-reader chat phil120` from the project root. No web server, phone number, paid account or book download is needed for these two entries.

| Send | What happens with a fresh reader |
| --- | --- |
| `33` | Read the question above. |
| `33 2` | Open the February 11 Descartes assignment. |
| `34 1` | Open Veitch’s translation of Meditation I. |
| `0` | Read the heading. |
| `0` | Start the first paragraph. |
| `33` | Return to the question path at the February 11 assignment. |

Send **34** by itself to recover the exact text you last saw. A second number deliberately jumps to the beginning of a selection. Use `00` to repeat, `000` to go back, `WHERE` for your place, `1 SMS` for one segment per reply and `NORMAL` for whole passages. The guide and anthology have independent bookmarks per reader. All 18 longer selections share one anthology bookmark. Enter `quit` to leave the local conversation.

## What would I write?

| Unit | Guide | Exam or one 4–6 page paper |
| --- | --- | --- |
| Knowledge and skepticism | `33 1` through `33 9` | `33 91` · five choices |
| God | `33 10` through `33 20` | `33 92` · five choices |
| Personal identity and change | `33 21` through `33 28` | `33 93` · four choices |

Continue with `0` from any of these points. Each paper sheet follows its unit. The [guide](oberlin.txt) marks our exercises with `*`, names the source of quotations and labels Wallace’s questions as paraphrases. The original “Virtual Tours” scenario is retold. The recurring visitor and writing exercises belong to this adaptation. The [paper choices](assignments.md) link to Wallace’s original instructions, exam reviews and due dates.

The [28 rows](schedule.tsv) follow [Blackball’s profile](https://github.com/bl4ckb4ll/blackball/blob/f1095a3fe8413c7cf9082d496e3c2865bd497ec7/education/teaching/professors/by-name/megan-wallace.md#course-2) and Wallace’s [tentative calendar](https://www2.oberlin.edu/faculty/mwallace/Phil120S10ReadingSchedule.html). The two continuation meetings each revisit the same assigned range. For Perry we retain the optional third night and the May 4 continuation. The final two topics depended on class time. External means the text itself is absent. The handouts and modern readings remain references, including works originally on Blackboard. Access to a link does not establish permission to redistribute. The guide offers a question to work on even without the outside reading.

## How many messages?

The guide takes **100 requests and 100 one-segment replies** from `33` to the final question. The [anthology](oberlin-texts.txt) can be read independently using the addresses below. The first reply in each row identifies the selection. Counts include titles and continuation prompts. A normal reply can span several SMS segments. In `1 SMS` mode every reply below takes one estimated segment.

| Start | Selection | Normal replies | Normal segments | Short replies |
| --- | --- | ---: | ---: | ---: |
| `34 1` | 1 Descartes, Meditation I | 39 | 98 | 103 |
| `34 2` | 2 Descartes, Meditation II | 98 | 185 | 189 |
| `34 3` | 3 Locke, Essay II.8 | 116 | 222 | 226 |
| `34 4` | 4 Locke, Essay IV.11 | 90 | 178 | 180 |
| `34 5` | 5 Berkeley, First Dialogue (our selection) | 99 | 116 | 116 |
| `34 6` | 6 Berkeley, Second Dialogue (our selection) | 39 | 50 | 50 |
| `34 7` | 7 Berkeley, Third Dialogue (our selection) | 38 | 60 | 60 |
| `34 8` | 8 Hume, Enquiry II | 66 | 110 | 112 |
| `34 9` | 9 Hume, Enquiry IV | 156 | 258 | 264 |
| `34 10` | 10 Hume, Enquiry V | 162 | 284 | 294 |
| `34 11` | 11 Hume, Enquiry VI | 29 | 55 | 57 |
| `34 12` | 12 Hume, Enquiry VII | 200 | 342 | 347 |
| `34 13` | 13 Aquinas, Summa I, question 2 | 131 | 178 | 178 |
| `34 14` | 14 Hume, Dialogues Concerning Natural Religion II | 138 | 225 | 228 |
| `34 15` | 15 Anselm, Proslogium II | 15 | 22 | 22 |
| `34 16` | 16 Anselm, Proslogium III | 13 | 16 | 16 |
| `34 17` | 17 Pascal, Pensees 233 | 64 | 90 | 91 |
| `34 18` | 18 Locke, Essay II.27 (supplement) | 23 | 49 | 50 |
| | **Anthology** | **1,516** | **2,538** | **2,583** |

Reading straight through both entries takes 1,616 requests and 2,638 estimated outgoing segments in normal mode. In short mode it takes 2,683 requests and 2,683 outgoing segments. Each request is itself a short inbound message. Mode changes, extra jumps, repeats, the end notice and other controls are additional. These are modeled segments, not a bill or proof of handset delivery. [Counts by stop](messages.tsv)

## Text provenance and replay

The named ranges are complete in the chosen transcriptions except for the explicitly selected Berkeley scenes. They are reading editions, not verified facsimiles of the files Wallace’s class saw. The Locke supplement for Unit III helps test memory and bodily continuity. Perry was assigned, this Locke excerpt was not.

- [Edition records](editions.tsv) identify the source and inclusive lines for Locke, Berkeley, Hume, Aquinas and Pascal. The catalogues mark those e-books public domain in the US. We include the text only, excluding distribution wrappers and unrelated material including the later introduction to Pascal. [Permissions](https://www.gutenberg.org/policy/permission.html)
- [Translation records](translations.md) describe Veitch and Deane, including a one-word difference in Anselm II. See also [US duration guidance](https://www.copyright.gov/circs/circ15a.pdf) and [Standard Ebooks’ dedication](https://standardebooks.org/about/standard-ebooks-and-the-public-domain). Check local rights outside the US.
- In the anthology each `#` line starts a numbered selection. Remove `> ` from the source paragraphs in that selection, join them with two newlines and append one final newline to recover the text checked by each SHA-256. The remaining line per section is our navigation card. Paragraph whitespace has been folded. Both embedded files are checked against the Git blob IDs in the [catalog](../../../cmd/remote-reader/books.json).
- From the repository root, `go test -count=1 -v -run 'Test(Oberlin|CourseBoundaries)' ./internal/remote` exercises both modes through locally signed callbacks. It compares all replies against the independent transcript digests and counts, reassembles the text, and checks jumps, retries, per-reader isolation and resumption across a service restart.
