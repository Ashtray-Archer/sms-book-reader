package remote

import (
	"context"
	"errors"
	"strings"

	"github.com/isomorphisms/sms-book-reader/internal/sms"
)

// A comparison or footnote has no single source span. Keep it separate from
// the reading sequence so returning to the book restores the exact SMS.
type carrierPart struct {
	Book      string `json:"book,omitempty"`
	Source    string `json:"source,omitempty"`
	Passage   span   `json:"passage"`
	Displayed string `json:"displayed"`
	Remaining string `json:"remaining,omitempty"`
}

func (p *carrierPart) matches(book, source string, position span) bool {
	return p != nil && p.Book == book && p.Source == source && p.Passage == position
}

func (st *State) splitReply(text string) (string, string) {
	if st.SingleSegment {
		return sms.SingleSegmentPage(text)
	}
	if !st.carrierSMS {
		return text, ""
	}
	return sms.CarrierPage(text)
}

func (s *Service) carrierAnswer(ctx context.Context, st *State, input string) (string, error) {
	_, cmd := commandText(input)
	if act, _, ok := readingCommand(cmd); ok && (act == advance || act == repeat) {
		if part, found := s.savedAside(st, act); found {
			return part, nil
		}
	}
	answer, err := s.answer(ctx, st, input)
	if err != nil {
		return "", err
	}
	// Reading pages already fit. Other long replies need a separate continuation.
	shown, remaining := st.splitReply(answer)
	if remaining != "" {
		mark := st.Bookmarks[st.Current]
		st.CarrierAside = &carrierPart{Book: st.Current, Source: mark.Source, Passage: mark.focus(), Displayed: shown, Remaining: remaining}
	}
	return shown, nil
}

func (s *Service) savedAside(st *State, act action) (string, bool) {
	part := st.CarrierAside
	mark := st.Bookmarks[st.Current]
	if !part.matches(st.Current, mark.Source, mark.focus()) {
		return "", false
	}
	if st.Current != "" {
		book := s.Catalog.byID[st.Current]
		if book == nil || book.SourceBlob != part.Source {
			return "", false
		}
	}
	if act == advance {
		if part.Remaining == "" {
			return "", false
		}
		part.Displayed, part.Remaining = st.splitReply(part.Remaining)
	} else if st.SingleSegment && sms.SegmentCount(part.Displayed) > 1 {
		// The reader changed budget while looking at a longer reply.
		text := part.Displayed
		if part.Remaining != "" {
			text = strings.TrimSuffix(text, sms.MorePrompt) + part.Remaining
		}
		part.Displayed, part.Remaining = st.splitReply(text)
	}
	return part.Displayed, true
}

// Repeats and back/forward history use the same bytes as the original reply.
// A narrower budget may subdivide one of those pages. In that case the new
// remainder has to be read before any previously saved forward jump.
func (m *bookmark) carrierReading(st *State, doc *document) string {
	text := doc.body[m.Page.Start:m.Page.End]
	if m.Through > m.Page.End {
		text += sms.MorePrompt
	}
	var shown, rest string
	if plan, ok := doc.planned[m.Page.Start]; ok && plan.page == m.Page && m.Through == 0 && (st.SingleSegment || st.carrierSMS) {
		cut := plan.carrier
		if st.SingleSegment {
			cut = plan.single
		}
		shown, rest = text[:cut], text[cut:]
		if rest != "" {
			shown += sms.MorePrompt
		}
	} else {
		shown, rest = st.splitReply(text)
	}
	if rest == "" {
		return shown
	}
	if m.Through == 0 {
		m.Through = m.Page.End
	}
	cut := m.Page.Start + len(text) - len(rest)
	if len(m.Ahead) != 0 {
		m.Ahead = pushPage(m.Ahead, readingPage{span{cut, m.Page.End}, m.Through})
	}
	m.Page.End = cut
	return shown
}

// The old bookmark covered an entire passage, with the visible part and
// unread suffix stored verbatim. Recover offsets against the pinned book,
// even if today's splitter would choose a different line or word boundary.
func (m *bookmark) migrateCarrierPage(b *Book, doc *document) error {
	part := m.Carrier
	m.Carrier = nil
	if !part.matches(b.ID, b.SourceBlob, m.Page) {
		return nil
	}
	text := part.Displayed
	if part.Remaining != "" {
		text = strings.TrimSuffix(text, sms.MorePrompt)
	}
	end := m.Page.End - len(part.Remaining)
	visible := span{end - len(text), end}
	if visible.Start < m.Page.Start || !doc.hasPassage(visible) ||
		doc.body[visible.Start:end] != text || doc.body[end:m.Page.End] != part.Remaining {
		return errors.New("saved SMS does not match this edition")
	}
	if visible.Start > m.Page.Start {
		m.Trail = pushPage(m.Trail, readingPage{span{m.Page.Start, visible.Start}, m.Page.End})
	}
	m.Through, m.Page = m.Page.End, visible
	return nil
}
