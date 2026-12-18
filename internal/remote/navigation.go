package remote

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var cantoRequest = regexp.MustCompile(`^(?:(?:show(?: me)?|let me see|revisit|go back to|mu[eé]strame|ver|vuelve al|volver al) (?:the |el )?)?canto ([0-9]+|[ivx]+)(?:[,.:]? (?:vv?\.?|verses?|versos?)\s*([0-9]+)(?:\s*[-–—]\s*([0-9]+))?)?$`)

var romanCantos = [...]string{
	"", "i", "ii", "iii", "iv", "v", "vi", "vii", "viii", "ix", "x",
	"xi", "xii", "xiii", "xiv", "xv", "xvi", "xvii", "xviii", "xix", "xx",
	"xxi", "xxii", "xxiii", "xxiv", "xxv", "xxvi", "xxvii", "xxviii", "xxix", "xxx",
	"xxxi", "xxxii", "xxxiii", "xxxiv",
}

func (d *document) lookupCanto(query string) (span, bool) {
	m := cantoRequest.FindStringSubmatch(query)
	if m == nil {
		return span{}, false
	}
	canto, _ := strconv.Atoi(m[1])
	if canto == 0 {
		for i, name := range romanCantos {
			if m[1] == name {
				canto = i
				break
			}
		}
	}
	section := fmt.Sprintf("Canto %d", canto)
	first, _ := strconv.Atoi(m[2])
	last := first
	if m[3] != "" {
		last, _ = strconv.Atoi(m[3])
	}
	if m[2] != "" && (first < 1 || last < first) {
		return span{}, false
	}
	for i, u := range d.units {
		if u.section != section {
			continue
		}
		if m[2] == "" {
			return d.next(u.Start, usual)
		}
		if u.firstVerse == 0 || first < u.firstVerse || first > u.lastVerse {
			continue
		}
		for j := i; j < len(d.units); j++ {
			end := d.units[j]
			if end.section != section || end.firstVerse == 0 {
				break
			}
			if last <= end.lastVerse {
				return span{d.units[d.completeFrom(i)].Start, d.units[d.completeThrough(j)].End}, true
			}
		}
		break
	}
	return span{}, false
}

// Match the printed part and chapter, never an absolute chapter count.
func nostromoSection(address string) (string, bool) {
	part, chapter, ok := strings.Cut(address, " ")
	if !ok || !decimal(part) || !decimal(chapter) {
		return "", false
	}
	parts := [...]string{"", "FIRST", "SECOND", "THIRD"}
	chapters := [...]string{"", "ONE", "TWO", "THREE", "FOUR", "FIVE", "SIX", "SEVEN", "EIGHT", "NINE", "TEN", "ELEVEN", "TWELVE", "THIRTEEN"}
	partNumber, _ := strconv.Atoi(part)
	chapterNumber, _ := strconv.Atoi(chapter)
	if partNumber < 1 || partNumber >= len(parts) || chapterNumber < 1 || chapterNumber >= len(chapters) {
		return "", false
	}
	return "PART " + parts[partNumber] + " / CHAPTER " + chapters[chapterNumber], true
}

func (d *document) chapterOpening(section string) (span, bool) {
	for _, u := range d.units {
		if u.section == section {
			return d.next(u.Start, usual)
		}
	}
	return span{}, false
}

const historyLimit = 20

func pushPage(pages []readingPage, p readingPage) []readingPage {
	pages = append(pages, p)
	if len(pages) > historyLimit {
		return pages[len(pages)-historyLimit:]
	}
	return pages
}

func (m bookmark) focus() span {
	if m.Preview != nil {
		return *m.Preview
	}
	return m.Page
}

// A saved span may start or end inside a unit after migrating a word-wrapped
// bookmark. Its edition bytes still identify the passage the reader saw.
func (d *document) hasPassage(p span) bool {
	return d.valid(p) && len(d.onPage(p)) != 0
}

func (d *document) hasReadingPage(p readingPage) bool {
	return d.hasPassage(p.span) && (p.Through == 0 ||
		(p.End <= p.Through && d.hasPassage(span{p.Start, p.Through})))
}

func (m *bookmark) nextPage(d *document, size pace) (readingPage, bool) {
	unfinished := m.Through > m.Page.End
	if n := len(m.Ahead); n > 0 && (size == usual || unfinished) {
		next := m.Ahead[n-1]
		// A jump can be on the forward stack while the displayed SMS
		// still promises more of this passage. Finish those bytes first.
		if !unfinished || next.Start == m.Page.End {
			m.Ahead = m.Ahead[:n-1]
			return next, true
		}
	}
	if unfinished {
		return readingPage{span{m.Page.End, m.Through}, m.Through}, true
	}
	next, ok := d.next(m.Page.End, size)
	if ok {
		m.Ahead = nil
	}
	return readingPage{span: next}, ok
}

func (m *bookmark) previousPage(d *document) (readingPage, bool) {
	if n := len(m.Trail); n > 0 {
		previous := m.Trail[n-1]
		m.Trail = m.Trail[:n-1]
		return previous, true
	}
	previous, ok := d.before(m.Page.Start)
	return readingPage{span: previous}, ok
}

// Both a word-search selection and a direct canto address start a new
// reading sequence. Back still returns to the previously saved passage.
func (m *bookmark) readFrom(p span) {
	if m.Page != p {
		m.Trail = pushPage(m.Trail, m.position())
	}
	m.setPosition(readingPage{span: p})
	m.Preview, m.Ahead = nil, nil
}
