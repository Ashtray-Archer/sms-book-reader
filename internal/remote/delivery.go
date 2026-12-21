package remote

import (
	"slices"
	"strings"

	"github.com/isomorphisms/sms-book-reader/internal/sms"
)

// A fresh reading reply ends with these exact source bytes. A cited preview
// can also have a heading before them. Provider prompts are outside the span.
func (d *document) trimmedRange(p span) span {
	text := d.body[p.Start:p.End]
	trimmed := strings.TrimSpace(text)
	start := p.Start + strings.Index(text, trimmed)
	return span{start, start + len(trimmed)}
}

// Each continuation replaces its earlier prefix. A retry from the inbound
// receipt cache never enters this path, so it cannot reorder newer evidence.
func (m *bookmark) remember(p span) {
	recent := slices.DeleteFunc(m.Delivered, func(old span) bool {
		return p.Start <= old.Start && p.End >= old.End
	})
	m.Delivered = append([]span{p}, recent[:min(len(recent), historyLimit-1)]...)
}

func (d *document) deliveredPassages(m bookmark) []span {
	var valid []span
	for _, p := range m.Delivered[:min(len(m.Delivered), historyLimit)] {
		if d.hasPassage(p) {
			valid = append(valid, p)
		}
	}
	return valid
}

// Old bookmarks retain the ordinary reading page and its unsent suffix.
// A saved citation is also safe if its complete reply fits a carrier page.
// Historical navigation targets and longer previews do not prove delivery.
func (d *document) recoverDeliveries(book *Book, m *bookmark) {
	if d.hasPassage(m.Page) {
		p := d.trimmedRange(m.Page)
		part := m.Carrier
		switch {
		case part == nil:
			m.remember(p)
		case part.matches(book.ID, m.Source, m.Page) &&
			strings.HasSuffix(d.body[p.Start:p.End], part.Remaining):
			p = p.returnedPrefix(part.Remaining)
			if d.hasPassage(p) {
				m.remember(p)
			}
		}
	}
	if m.Preview != nil && d.hasPassage(*m.Preview) {
		p := *m.Preview
		reply := d.reference(book, p) + "\n\n" + d.body[p.Start:p.End]
		if _, rest := sms.CarrierPage(reply); rest == "" {
			m.remember(p)
		}
	}
}

// A carrier request returns the prefix and keeps the exact remaining suffix.
// If a long citation heading consumes the first reply, the interval is empty.
func (p span) returnedPrefix(remaining string) span {
	return span{p.Start, max(p.Start, p.End-len(remaining))}
}
