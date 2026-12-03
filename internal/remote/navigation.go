package remote

import (
	"fmt"
	"regexp"
	"strconv"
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

const historyLimit = 20

func pushPage(pages []span, p span) []span {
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

// Both a word-search selection and a direct canto address start a new
// reading sequence. Back still returns to the previously saved passage.
func (m *bookmark) readFrom(p span) {
	if m.Page != p {
		m.Trail = pushPage(m.Trail, m.Page)
	}
	m.Page, m.Preview, m.Ahead = p, nil, nil
}
