package remote

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// These letters are free on the reader's keypad (B and N navigate).
const choiceLetters = "xyz"

// wordUse contains only primary-edition byte ranges. Passage may be a prefix
// of a longer SMS passage. Never widen it to display cues or a quotation.
type wordUse struct {
	Passage span `json:"passage"`
	Hit     span `json:"hit"`
}

func (d *document) useContext(use wordUse) span {
	u := d.units[d.unitIndex(use.Hit.Start)]
	return span{max(u.Start, use.Passage.Start), min(u.End, use.Passage.End)}
}

func keypadSpelling(word string) string {
	return strings.Map(func(r rune) rune {
		switch r = unicode.ToLower(r); r {
		case 'á', 'à', 'â', 'ä', 'ã', 'å':
			return 'a'
		case 'ç':
			return 'c'
		case 'é', 'è', 'ê', 'ë':
			return 'e'
		case 'í', 'ì', 'î', 'ï':
			return 'i'
		case 'ñ':
			return 'n'
		case 'ó', 'ò', 'ô', 'ö', 'õ':
			return 'o'
		case 'ú', 'ù', 'û', 'ü':
			return 'u'
		case 'ý', 'ÿ':
			return 'y'
		case '’':
			return '\''
		}
		if unicode.IsMark(r) {
			return -1
		}
		return r
	}, word)
}

// Recorded questions used dictionary headwords where Conrad used plurals.
// Keep this small correspondence edition-specific and retain the source form.
var nostromoPlurals = map[string]string{
	"lighterman": "lightermen",
	"mirador":    "miradors",
	"matrero":    "matreros",
}

// Exact spellings win across the entire history, even over a newer keypad
// approximation. Keep one recent example per spelling and supported sense.
func (d *document) recentUses(book *Book, pages []span, query string) []wordUse {
	query = canonicalApostrophe(query)
	folded := keypadSpelling(query)
	// First establish whether exact matches exist anywhere. No hit list
	// needs to scale with the number of repetitions in a long sentence.
	exact := slices.ContainsFunc(pages, func(page span) bool {
		return len(d.wordOccurrences(page, query, 1)) > 0
	})
	type contextKey struct {
		passage, sentence span
		word, footnote    string
	}
	classified := make(map[contextKey]bool)
	seen := make(map[string]bool)
	var uses []wordUse
	for _, page := range pages {
		for hit := range d.sourceWords(page) {
			word := d.body[hit.Start:hit.End]
			if exact {
				if !strings.EqualFold(canonicalApostrophe(word), query) {
					continue
				}
			} else if keypadSpelling(word) != folded {
				continue
			}
			use := wordUse{page, hit}
			key := contextKey{page, d.useContext(use), strings.ToLower(canonicalApostrophe(word)), d.footnoteAt(use)}
			if classified[key] {
				continue
			}
			classified[key] = true
			meaning := key.word + "\n" + d.useAnswer(book, use, word)
			if !seen[meaning] {
				seen[meaning] = true
				uses = append(uses, use)
				if len(uses) > len(choiceLetters) {
					return uses
				}
			}
		}
	}
	if len(uses) == 0 && book.ID == "nostromo" {
		if plural := nostromoPlurals[strings.ToLower(query)]; plural != "" {
			return d.recentUses(book, pages, plural)
		}
	}
	return uses
}

var attachedNote = regexp.MustCompile(`^\[([0-9]+)\]`)

func (d *document) footnoteAt(use wordUse) string {
	tail := d.body[use.Hit.End:use.Passage.End]
	if len(d.footnotes) > 0 && strings.HasPrefix(tail, "[") {
		if ref := attachedNote.FindStringSubmatch(tail); ref != nil && d.footnotes[ref[1]] != "" {
			return ref[1]
		}
	}
	return ""
}

func (d *document) useAnswer(book *Book, use wordUse, word string) string {
	if id := d.footnoteAt(use); id != "" {
		return "[" + id + "] " + d.footnotes[id]
	}
	sentence := d.useContext(use)
	// Aranda's aligned notes can explain two uses (e.g. playa) together.
	// Retain their full alignment and ordinal follow-ups in the delivered view.
	if d.units[d.unitIndex(use.Hit.Start)].study != nil {
		if note, ok := d.notes(use.Passage, word); ok {
			return note
		}
	}
	if book.Format != "aranda-infierno" {
		if gloss, source := readingSense(word, d.body[sentence.Start:sentence.End]); gloss != "" {
			return gloss + " " + source
		}
	}
	if note, ok := d.notes(sentence, word); ok && !strings.HasPrefix(note, "[") {
		return note + " (Reader’s glossary.)"
	}
	return ""
}

func (d *document) questionAboutWord(b *Book, st *State, mark bookmark, query string) string {
	pages := d.deliveredPassages(mark)
	st.Topic = nil
	uses := d.recentUses(b, pages, query)
	if len(uses) == 0 {
		// Keep the reader's existing glossary aliases for its current passage.
		// An alias is not an edition occurrence and cannot bind a pronoun.
		for _, p := range pages {
			f := mark.focus()
			if p.Start < f.End && f.Start < p.End {
				if note, ok := d.notes(span{max(f.Start, p.Start), min(f.End, p.End)}, query); ok {
					return note
				}
			}
		}
		return fmt.Sprintf("I couldn’t find “%s” in the recent passages sent from this edition. Try ‘find %s ahead’.", query, query)
	}
	topic := &wordTopic{Book: b.ID, Source: b.SourceBlob, Page: mark.Page, Focus: mark.focus(), Word: query}
	st.Topic = topic
	if len(uses) == 1 {
		return d.answerUse(b, topic, uses[0])
	}
	topic.Choices = uses[:min(len(uses), len(choiceLetters))]
	var out strings.Builder
	fmt.Fprintf(&out, "Which use of “%s”? Reply with its letter.", query)
	for i, use := range topic.Choices {
		fmt.Fprintf(&out, "\n%c. %s", choiceLetters[i], d.excerpt(d.useContext(use), use.Hit))
	}
	if len(uses) > len(topic.Choices) {
		out.WriteString("\nShowing the three most recent distinct uses.")
	}
	return out.String()
}

func (d *document) chooseUse(b *Book, st *State, mark bookmark, letter string) string {
	topic := st.Topic
	if topic == nil || !topic.applies(b, mark) || len(topic.Choices) == 0 {
		return "Ask about a word first."
	}
	// Re-resolve persisted offsets against the reader's delivered source.
	current := d.recentUses(b, d.deliveredPassages(mark), topic.Word)
	if !slices.Equal(topic.Choices, current[:min(len(current), len(choiceLetters))]) {
		st.Topic = nil
		return "Those passages have changed. Ask about the word again."
	}
	i := strings.Index(choiceLetters, letter)
	if len(letter) != 1 || i < 0 || i >= len(topic.Choices) {
		return "Choose a letter beside a passage."
	}
	return d.answerUse(b, topic, topic.Choices[i])
}

func (d *document) answerUse(b *Book, topic *wordTopic, use wordUse) string {
	word := d.body[use.Hit.Start:use.Hit.End]
	topic.Word, topic.Origin, topic.Choices = word, &use.Passage, nil
	answer := d.useAnswer(b, use, word)
	if strings.HasPrefix(answer, "[") {
		return answer // same reply as asking for the edition's numbered note
	}
	if answer == "" {
		answer = "No sourced gloss for this use. You can ask ‘does he use it again?’"
	}
	return d.excerpt(d.useContext(use), use.Hit) + "\n" + answer
}
