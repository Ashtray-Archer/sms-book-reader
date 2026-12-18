package remote

import (
	"fmt"
	"iter"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const searchLimit = 3

// A result number indexes the exact source occurrences shown to this sender.
// The reading bookmark and the displayed passage can differ during a detour.
type wordTopic struct {
	Book              string       `json:"book"`
	Source            string       `json:"source"`
	Page              span         `json:"page"`
	Focus             span         `json:"focus"`
	Word              string       `json:"word"`
	OtherEditionShown bool         `json:"other_edition_shown,omitempty"`
	Results           *wordResults `json:"results,omitempty"`
}

type wordResults struct {
	After int    `json:"after"` // focus end, or last word end from the previous list
	Hits  []span `json:"hits,omitempty"`
	More  bool   `json:"more,omitempty"`
}

func (t *wordTopic) applies(b *Book, mark bookmark) bool {
	return t.Book == b.ID && t.Source == b.SourceBlob && t.Page == mark.Page && t.Focus == mark.focus()
}

// Retain apostrophes and hyphens inside words. Combining marks belong to the
// preceding letter. Every reported offset is a byte offset in the edition.
var sourceWord = regexp.MustCompile(`[\p{L}\p{N}][\p{L}\p{M}\p{N}]*(?:[-'’][\p{L}\p{N}][\p{L}\p{M}\p{N}]*)*`)

func wholeWord(s string) bool {
	match := sourceWord.FindStringIndex(s)
	return match != nil && match[0] == 0 && match[1] == len(s)
}

// Walk whole units even if a legacy bookmark starts or ends mid-word.
func (d *document) sourceWords(window span) iter.Seq[span] {
	return func(yield func(span) bool) {
		for _, u := range d.onPage(window) {
			for pos := u.Start; pos < u.End && pos < window.End; {
				loc := sourceWord.FindStringIndex(d.body[pos:u.End])
				if loc == nil {
					break
				}
				hit := span{pos + loc[0], pos + loc[1]}
				pos = hit.End
				if hit.Start >= window.Start && hit.End <= window.End && !yield(hit) {
					return
				}
			}
		}
	}
}

func canonicalApostrophe(word string) string {
	return strings.ReplaceAll(word, "’", "'")
}

func (d *document) wordOccurrences(window span, term string, limit int) []span {
	term = canonicalApostrophe(term)
	var hits []span
	for hit := range d.sourceWords(window) {
		if strings.EqualFold(canonicalApostrophe(d.body[hit.Start:hit.End]), term) {
			hits = append(hits, hit)
			if limit > 0 && len(hits) == limit {
				break
			}
		}
	}
	return hits
}

// Resolve an accent omitted on a keypad only when one spelling in this view
// fits. An explicitly named search always preserves the distinction (si/sí).
func (d *document) shownSpelling(focus span, term string) string {
	if hits := d.wordOccurrences(focus, term, 1); len(hits) != 0 {
		return d.body[hits[0].Start:hits[0].End]
	}
	// Only restore missing accents. Never discard an accent the reader
	// actually typed or confuse punctuation such as ox-hides and ox'hides.
	typed := strings.ToLower(canonicalApostrophe(term))
	if typed != strings.Map(keypadLetter, typed) {
		return ""
	}
	var spelling string
	for hit := range d.sourceWords(focus) {
		word := d.body[hit.Start:hit.End]
		if strings.Map(keypadLetter, canonicalApostrophe(word)) != typed {
			continue
		}
		if spelling != "" && !strings.EqualFold(canonicalApostrophe(spelling), canonicalApostrophe(word)) {
			return ""
		}
		spelling = word
	}
	return spelling
}

// Classify the evidence in this sender's current, edition-checked view. The
// decision for that evidence is emitted by the Idriç pronoun resolver.
func (t *wordTopic) referent() string {
	if t == nil || !wholeWord(t.Word) {
		return "unbound"
	}
	if t.OtherEditionShown {
		return "parallel-shown"
	}
	return "discussed"
}

func (d *document) wordTurn(b *Book, st *State, mark *bookmark, act action, query string) string {
	focus := mark.focus()
	switch act {
	case wordQuestion:
		st.Topic = nil
		word := d.shownSpelling(focus, query)
		if word != "" {
			st.Topic = &wordTopic{Book: b.ID, Source: b.SourceBlob, Page: mark.Page, Focus: focus, Word: word}
		}
		if note, ok := d.notes(b, focus, query); ok {
			return note
		}
		if word != "" {
			return fmt.Sprintf("No reading note for “%s” here. You can ask ‘does he use it again?’", word)
		}
		return fmt.Sprintf("I couldn’t find “%s” in this passage. Try ‘find %s ahead’.", query, query)
	case ordinalParallel:
		ordinal, _ := strconv.Atoi(query)
		var word string
		if st.Topic != nil && st.Topic.Results == nil {
			word = st.Topic.Word
		}
		text, translated := d.wordParallel(b, focus, word, ordinal)
		if translated && st.Topic != nil {
			st.Topic.OtherEditionShown = true
		}
		return text
	case searchWord:
		if query == "" {
			switch referenceDecisions[st.Topic.referent()] {
			case "search-word":
				query = st.Topic.Word
			case "ask-edition":
				return fmt.Sprintf("Do you mean “%s” in the Spanish by %s? Send ‘find %s ahead’ to search that edition.", st.Topic.Word, b.Edition, st.Topic.Word)
			default:
				return "Which word should I look for later in " + b.Title + "? Try ‘find’ followed by the word and ‘ahead’."
			}
		}
		st.Topic = &wordTopic{Book: b.ID, Source: b.SourceBlob, Page: mark.Page, Focus: focus, Word: query}
		st.Topic.Results = d.nextResults(focus.End, query)
		return d.searchReport(b, st.Topic)
	case readResult, moreResults:
		topic := st.Topic
		if topic == nil || topic.Results == nil {
			return "Ask me to find a word first. Then you can choose a result."
		}
		if !d.validResults(topic) {
			st.Topic = nil
			return "Those results have changed. Ask me to find the word again."
		}
		last := topic.Results
		if act == moreResults {
			if !last.More {
				return fmt.Sprintf("No more uses of “%s” after this list.", topic.Word)
			}
			topic.Results = d.nextResults(last.Hits[len(last.Hits)-1].End, topic.Word)
			return d.searchReport(b, topic)
		}
		ordinal, _ := strconv.Atoi(query)
		if len(last.Hits) == 0 {
			return "There were no later matches to read from."
		}
		if ordinal < 1 || ordinal > len(last.Hits) {
			return fmt.Sprintf("I showed %d. Choose a number from that list.", len(last.Hits))
		}
		p := d.occurrencePassage(last.Hits[ordinal-1])
		mark.readFrom(p)
		st.Topic = nil
	}
	return ""
}

func (d *document) nextResults(after int, term string) *wordResults {
	hits := d.wordOccurrences(span{after, len(d.body)}, term, searchLimit+1)
	return &wordResults{After: after, Hits: hits[:min(searchLimit, len(hits))], More: len(hits) > searchLimit}
}

// Re-resolve against the pinned text before treating persisted bytes as a
// reading position. An obsolete or damaged list cannot move the bookmark.
func (d *document) validResults(topic *wordTopic) bool {
	batch := topic.Results
	if batch.After < topic.Focus.End || batch.After > len(d.body) {
		return false
	}
	current := d.nextResults(batch.After, topic.Word)
	return current.More == batch.More && slices.Equal(batch.Hits, current.Hits)
}

func (d *document) occurrencePassage(hit span) span {
	i := d.unitIndex(hit.Start)
	return span{d.units[d.completeFrom(i)].Start, d.units[d.completeThrough(i)].End}
}

func (d *document) searchReport(b *Book, topic *wordTopic) string {
	edition := b.Title
	if b.Edition != "" {
		edition += " (" + b.Edition + ")"
	}
	if len(topic.Results.Hits) == 0 {
		return fmt.Sprintf("No later uses of “%s” in %s.", topic.Word, edition)
	}
	var out strings.Builder
	fmt.Fprintf(&out, "Later uses of “%s” in %s", topic.Word, edition)
	for i, hit := range topic.Results.Hits {
		u := d.units[d.unitIndex(hit.Start)]
		place := u.section
		if u.firstVerse > 0 {
			place += fmt.Sprintf(", vv. %d–%d", u.firstVerse, u.lastVerse)
		}
		fmt.Fprintf(&out, "\n%d. %s · %s", i+1, place, d.excerpt(u.span, hit))
	}
	out.WriteString("\nRead from 1 (or another listed number).")
	if topic.Results.More {
		out.WriteString(" More matches for the next list.")
	}
	return out.String()
}

func (d *document) excerpt(p, hit span) string {
	left, right := hit.Start, hit.End
	for i := 0; i < 20 && left > p.Start; i++ {
		_, n := utf8.DecodeLastRuneInString(d.body[p.Start:left])
		left -= n
	}
	for i := 0; i < 28 && right < p.End; i++ {
		_, n := utf8.DecodeRuneInString(d.body[right:p.End])
		right += n
	}
	before, after := d.body[left:hit.Start], d.body[hit.End:right]
	if left > p.Start {
		if insideWord(d.body, left) {
			firstSpace := strings.IndexFunc(before, unicode.IsSpace)
			if firstSpace < 0 {
				firstSpace = len(before)
			}
			before = before[firstSpace:]
		}
		before = "…" + strings.TrimLeftFunc(before, unicode.IsSpace)
	}
	if right < p.End {
		if insideWord(d.body, right) {
			lastSpace := strings.LastIndexFunc(after, unicode.IsSpace)
			after = after[:max(0, lastSpace)]
		}
		after = strings.TrimRightFunc(after, unicode.IsSpace) + "…"
	}
	text := before + "«" + d.body[hit.Start:hit.End] + "»" + after
	return strings.Join(strings.Fields(text), " ")
}

func insideWord(s string, at int) bool {
	wordChar := func(r rune) bool {
		return unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsNumber(r) || strings.ContainsRune("'-’", r)
	}
	left, _ := utf8.DecodeLastRuneInString(s[:at])
	right, _ := utf8.DecodeRuneInString(s[at:])
	return wordChar(left) && wordChar(right)
}
