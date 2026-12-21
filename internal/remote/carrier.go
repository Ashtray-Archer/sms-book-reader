package remote

import (
	"context"

	"github.com/isomorphisms/sms-book-reader/internal/sms"
)

// The visible part and unread bytes are saved with the inbound receipt. Keep
// a book's reading position independent of any oversized lookup or footnote.
type carrierPart struct {
	Book      string `json:"book,omitempty"`
	Source    string `json:"source,omitempty"`
	Passage   span   `json:"passage"`
	Text      *span  `json:"text,omitempty"` // edition span at the end of a reading reply
	Displayed string `json:"displayed"`
	Remaining string `json:"remaining,omitempty"`
}

func (p *carrierPart) matches(book, source string, position span) bool {
	return p != nil && p.Book == book && p.Source == source && p.Passage == position
}

// Continue and reread use the same parsed actions as the book reader.
func (s *Service) savedCarrierReply(st *State, act action) (string, bool) {
	mark := st.Bookmarks[st.Current]
	if st.Current != "" {
		b := s.Catalog.byID[st.Current]
		if b == nil || b.SourceBlob != mark.Source {
			return "", false // Let the reader validate the bookmark against its edition.
		}
	}
	part := st.CarrierAside
	if !part.matches(st.Current, mark.Source, mark.focus()) || (act == advance && part.Remaining == "") {
		// Reread during a cited lookup refers to the text in view. Next can
		// return to an unfinished passage in the ordinary reading sequence.
		if !mark.Carrier.matches(st.Current, mark.Source, mark.Page) || (act == repeat && mark.Preview != nil) {
			return "", false
		}
		part = mark.Carrier
	}
	var text span
	if part.Text != nil {
		text = *part.Text
	} else if part == mark.Carrier {
		text = mark.Page // ordinary reading cursor from before text spans were saved
	}
	if act == repeat {
		st.sourceReply = text.returnedPrefix(part.Remaining)
		return part.Displayed, true
	}
	if part.Remaining == "" {
		return "", false
	}
	if part == mark.Carrier {
		st.CarrierAside = nil
		st.Topic = nil
		if mark.Preview != nil {
			mark.Preview = nil
			st.Bookmarks[st.Current] = mark
		}
	}
	part.Displayed, part.Remaining = sms.CarrierPage(part.Remaining)
	st.sourceReply = text.returnedPrefix(part.Remaining)
	return part.Displayed, true
}

func (s *Service) carrierAnswer(ctx context.Context, st *State, input string) (string, error) {
	_, cmd := commandText(input)
	if act, _, ok := readingCommand(cmd); ok && (act == advance || act == repeat) {
		if part, found := s.savedCarrierReply(st, act); found {
			return part, nil
		}
	}

	answer, err := s.answer(ctx, st, input)
	if err != nil {
		return "", err
	}
	mark := st.Bookmarks[st.Current]
	if !st.CarrierAside.matches(st.Current, mark.Source, mark.focus()) || st.readingReply {
		st.CarrierAside = nil
	}
	if st.readingReply && st.readingAction == resume && mark.Carrier.matches(st.Current, mark.Source, mark.Page) {
		st.sourceReply = st.sourceReply.returnedPrefix(mark.Carrier.Remaining)
		return mark.Carrier.Displayed, nil
	}

	shown, remaining := sms.CarrierPage(answer)
	if st.readingReply {
		mark.Carrier = nil
	}
	if remaining != "" {
		part := &carrierPart{Book: st.Current, Source: mark.Source, Passage: mark.focus(), Displayed: shown, Remaining: remaining}
		if st.sourceReply.End > st.sourceReply.Start {
			full := st.sourceReply
			part.Text = &full
		}
		if st.readingReply {
			mark.Carrier = part
		} else {
			st.CarrierAside = part
		}
	}
	if st.readingReply {
		st.Bookmarks[st.Current] = mark
	}
	st.sourceReply = st.sourceReply.returnedPrefix(remaining)
	return shown, nil
}
