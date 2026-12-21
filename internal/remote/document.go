package remote

import (
	"errors"
	"fmt"
	"github.com/isomorphisms/sms-book-reader/internal/sms"
	"regexp"
	"sort"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

type unit struct {
	span
	firstVerse, lastVerse int // zero for passages without source verse numbers
	section               string
	standalone            bool // a stanza or an explicitly aligned study passage
	joinsNext             bool // an alignment boundary inside a complete prose sentence
	study                 *comparison
}

type document struct {
	planned     map[int]pagePlan
	body        string
	units       []unit
	legacy      []span // old 240-character page indices, including chapter headings
	footnotes   map[string]string
	wordOffsets sync.Once
	wordsBefore []int
}

type pace int

const (
	usual pace = iota
	short
	long
)

// Each range points into the same text. A change of pace starts at the first
// unread word, even if the sender's previous bookmark used the old word wrap.
func (d *document) next(after int, size pace) (span, bool) {
	if size == usual {
		if plan, ok := d.planned[after]; ok {
			return plan.page, true
		}
	}
	i := d.unitIndex(after)
	if i == len(d.units) {
		return span{}, false
	}
	first := d.units[i]
	last := d.completeThrough(i)
	page := span{max(first.Start, after), d.units[last].End}
	target := 180
	if size == long {
		target = 480
	}
	for j := last + 1; size != short && j < len(d.units); {
		next := d.units[j]
		last = d.completeThrough(j)
		end := d.units[last].End
		if next.section != first.section || (first.study == nil) != (next.study == nil) || utf8.RuneCountInString(d.body[page.Start:end]) > target {
			break
		}
		if size == usual && (first.standalone || next.standalone || strings.Contains(d.body[page.End:next.Start], "\n\n")) {
			break
		}
		page.End = end
		j = last + 1
	}
	return page, true
}

func (d *document) completeThrough(i int) int {
	for d.units[i].joinsNext {
		i++
	}
	return i
}

func (d *document) completeFrom(i int) int {
	for i > 0 && d.units[i-1].joinsNext {
		i--
	}
	return i
}

func (d *document) before(at int) (span, bool) {
	i := sort.Search(len(d.units), func(i int) bool { return d.units[i].Start >= at }) - 1
	if i < 0 {
		return span{}, false
	}
	return span{d.units[d.completeFrom(i)].Start, min(at, d.units[i].End)}, true
}

func (d *document) valid(p span) bool {
	return p.Start >= 0 && p.Start < p.End && p.End <= len(d.body) &&
		utf8.RuneStart(d.body[p.Start]) && (p.End == len(d.body) || utf8.RuneStart(d.body[p.End])) && strings.TrimSpace(d.body[p.Start:p.End]) != ""
}

func (d *document) onPage(p span) []unit {
	start := d.unitIndex(p.Start)
	end := sort.Search(len(d.units), func(i int) bool { return d.units[i].Start >= p.End })
	return d.units[start:end]
}

func (d *document) unitIndex(pos int) int {
	return sort.Search(len(d.units), func(i int) bool { return d.units[i].End > pos })
}

func (d *document) oldPage(index int) (span, bool) {
	if index < 0 || index >= len(d.legacy) {
		return span{}, false
	}
	p := d.legacy[index]
	if p.Start == p.End { // the previous display contained only a heading or footer
		if next, ok := d.next(p.End, usual); ok {
			return next, true
		}
		return d.before(len(d.body))
	}
	return p, true
}

var noteID = regexp.MustCompile("^[[]([0-9]+)[]] ")
var noteRef = regexp.MustCompile("[[]([0-9]+)[]]")
var trailingNote = regexp.MustCompile(`\[[0-9]+\]$`)

// Nostromo restarts at CHAPTER ONE in every part. Keep the part number in
// citations, without adding any heading bytes to the bookmarked text.
func partLabel(heading string) string {
	fields := strings.Fields(heading)
	if len(fields) >= 2 && fields[0] == "PART" {
		return "PART " + fields[1]
	}
	return ""
}

func chapterLabel(part, heading string) string {
	if part != "" && strings.HasPrefix(heading, "CHAPTER ") {
		return part + " / " + heading
	}
	return heading
}

func openingPart(linesBeforeChapter []string) string {
	// Use the adjacent heading, not an earlier part in the contents.
	for i := len(linesBeforeChapter) - 1; i >= 0; i-- {
		if strings.TrimSpace(linesBeforeChapter[i]) != "" {
			return partLabel(linesBeforeChapter[i])
		}
	}
	return ""
}

func parseDocument(raw []byte, book *Book) (*document, error) {
	if !utf8.Valid(raw) {
		return nil, errors.New("source is not UTF-8")
	}
	switch book.Format {
	case "se-inferno":
		return parseSEInferno(raw, book.StartAfter)
	case "se-story":
		return parseSEStory(raw, book.StartAfter)
	case "se-poem":
		return parseSEPoem(raw, book.StartAfter)
	}
	lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
	aranda := book.Format == "aranda-infierno"
	if !aranda {
		var err error
		lines, err = gutenbergLines(lines)
		if err != nil {
			return nil, err
		}
	}
	start := -1
	for i, line := range lines {
		if strings.TrimSpace(line) == book.StartAfter {
			start = i + 1
			break
		}
	}
	if start < 0 {
		return nil, errors.New("source lacks starting heading")
	}

	doc := &document{footnotes: make(map[string]string)}
	var body strings.Builder
	section := book.StartAfter
	var part string
	canto := 1
	if aranda {
		section = "Canto 1"
	} else if strings.HasPrefix(section, "CHAPTER ") {
		part = openingPart(lines[:start-1])
		section = chapterLabel(part, section)
	}
	for i := start; i < len(lines); {
		if strings.TrimSpace(lines[i]) == "" {
			i++
			continue
		}
		var rows []string
		indented := true
		for i < len(lines) && strings.TrimSpace(lines[i]) != "" {
			indented = indented && strings.HasPrefix(lines[i], "    ")
			rows = append(rows, strings.Join(strings.Fields(lines[i]), " "))
			i++
		}
		paragraph := strings.Join(rows, " ")
		legacyParagraph := paragraph
		removed := 0
		if aranda {
			switch {
			case paragraph == "[Ilustración]":
				continue
			case strings.HasPrefix(paragraph, "_CANTO ") && strings.HasSuffix(paragraph, "_"):
				canto++
				section = fmt.Sprintf("Canto %d", canto)
				continue
			}
			if m := noteID.FindStringSubmatch(paragraph); m != nil {
				doc.footnotes[m[1]] = strings.TrimSpace(strings.TrimPrefix(paragraph, m[0]))
				continue
			}
		} else {
			// A heading can share a paragraph with the following sentence.
			header := rows[0]
			if strings.HasPrefix(header, "CHAPTER ") || strings.HasPrefix(header, "PART ") {
				if strings.HasPrefix(header, "PART ") {
					part = partLabel(header)
				}
				section = chapterLabel(part, header)
				rows = rows[1:]
				paragraph = strings.Join(rows, " ")
				removed = len(legacyParagraph) - len(paragraph)
			}
			if paragraph == "" || paragraph == "THE END" || strings.HasPrefix(paragraph, "End of Project Gutenberg") {
				doc.addLegacy(legacyParagraph, body.Len(), len(legacyParagraph))
				continue
			}
		}

		verse := !aranda && indented && len(rows) >= 2
		if verse {
			paragraph = strings.Join(rows, "\n")
		}
		if body.Len() > 0 {
			body.WriteString("\n\n")
		}
		offset := body.Len()
		body.WriteString(paragraph)
		if !aranda {
			doc.addLegacy(legacyParagraph, offset, removed)
		}
		var units []unit
		if aranda && len(doc.units) == 0 {
			rest := paragraph
			for i := range infiernoOpening {
				c := &infiernoOpening[i]
				if !strings.HasPrefix(rest, c.spanish) {
					return nil, errors.New("Infierno opening differs from the aligned edition")
				}
				from := len(paragraph) - len(rest)
				units = append(units, unit{span: span{from, from + len(c.spanish)}, standalone: true, joinsNext: c.joinsNext, study: c})
				rest = strings.TrimLeft(rest[len(c.spanish):], " ")
			}
			units = append(units, literaryUnits(rest, len(paragraph)-len(rest), false)...)
		} else {
			units = literaryUnits(paragraph, 0, verse)
		}
		for _, u := range units {
			u.Start += offset
			u.End += offset
			if u.study != nil {
				u.firstVerse, u.lastVerse = u.study.firstVerse, u.study.lastVerse
			}
			u.section = section
			doc.units = append(doc.units, u)
		}
	}
	if len(doc.units) == 0 {
		return nil, errors.New("source has no book passages")
	}
	doc.body = body.String()
	return doc, nil
}

// Map old folded pages back to their words. A verse newline occupies the
// same byte as a folded space. A suppressed heading maps to the next passage.
func (d *document) addLegacy(paragraph string, offset, removed int) {
	start := 0
	for _, old := range splitWords(paragraph, MaxPassageRunes) {
		for start < len(paragraph) && paragraph[start] == ' ' {
			start++
		}
		end := start + len(old)
		d.legacy = append(d.legacy, span{offset + max(0, start-removed), offset + max(0, end-removed)})
		start = end
	}
}

func gutenbergLines(lines []string) ([]string, error) {
	start := -1
	for i, line := range lines {
		s := strings.ToUpper(strings.TrimSpace(strings.TrimPrefix(line, "\ufeff")))
		if !strings.Contains(s, "PROJECT GUTENBERG EBOOK") {
			continue
		}
		if strings.HasPrefix(s, "*** START OF") {
			start = i + 1
		}
		if start >= 0 && i > start && strings.HasPrefix(s, "*** END OF") {
			return lines[start:i], nil
		}
	}
	return nil, errors.New("source lacks complete Gutenberg boundaries")
}

// A complete sentence or stanza can exceed the preferred reading length.
// Keep closing quotation marks and verse line breaks with their passage.
func literaryUnits(text string, offset int, verse bool) []unit {
	if verse {
		return []unit{{span: span{offset, offset + len(text)}, standalone: true}}
	}
	var units []unit
	for len(text) != 0 {
		start := len(text) - len(strings.TrimLeftFunc(text, unicode.IsSpace))
		text, offset = text[start:], offset+start
		if len(text) == 0 {
			break
		}
		end := len(text)
		for i, r := range text {
			if unicode.IsSpace(r) && endsSentence(text[:i], text[i:]) {
				end = i
				break
			}
		}
		units = append(units, unit{span: span{offset, offset + end}})
		text, offset = text[end:], offset+end
	}
	return units
}

func endsSentence(prefix, rest string) bool {
	word := prefix[strings.LastIndexByte(prefix, ' ')+1:]
	// Aranda prints some markers after the stop ("Cardenal.[10]").
	if strings.HasSuffix(word, "]") {
		word = trailingNote.ReplaceAllString(word, "")
	}
	word = strings.TrimRight(word, "\"'”’»)]")
	if word == "" || strings.IndexByte(".!?", word[len(word)-1]) < 0 {
		return false
	}
	next, _ := utf8.DecodeRuneInString(strings.TrimLeftFunc(rest, unicode.IsSpace))
	// Keep spaced ellipses together and keep dialogue with its attribution:
	// “Why made?” inquired Giorgio, gravely.
	if next == '.' || (unicode.IsLower(next) && (word == "." || strings.HasSuffix(prefix, "”"))) {
		return false
	}
	if !strings.HasSuffix(word, ".") {
		return true
	}
	if word == "." && strings.Trim(prefix, ". “\"‘'") == "" {
		return false // a quotation opening with an ellipsis
	}
	return !isAbbreviation(word)
}

func isAbbreviation(word string) bool {
	// A title can immediately follow an opening quote or dash, as in
	// “Mr. Decoud--Mr. Scarfe.”
	word = word[strings.LastIndexByte(word, '-')+1:]
	word = strings.TrimLeft(word, "\"'“‘«([")
	switch strings.ToLower(word) {
	case "mr.", "mrs.", "ms.", "dr.", "st.", "sta.", "sr.", "sra.", "d.", "e.g.", "i.e.":
		return true
	}
	// A character's initial belongs with the following surname.
	front := strings.TrimSuffix(word, ".")
	initial, n := utf8.DecodeRuneInString(front)
	return len(front) == n && unicode.IsUpper(initial)
}

type pagePlan struct {
	page            span
	single, carrier int
}

// Index standard turns before publication. Unusual pace, previews and
// mid-page continuations still go through the general reader.
func (d *document) planPages() {
	plans := make(map[int]pagePlan)
	for pos := 0; ; {
		p, ok := d.next(pos, usual)
		if !ok || p.End <= pos {
			break
		}
		text := d.body[p.Start:p.End]
		_, shortRest := sms.SingleSegmentPage(text)
		_, longRest := sms.CarrierPage(text)
		plan := pagePlan{p, len(text) - len(shortRest), len(text) - len(longRest)}
		plans[pos] = plan
		plans[p.Start] = plan
		pos = p.End
	}
	d.planned = plans
}
