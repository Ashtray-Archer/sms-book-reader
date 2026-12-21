package remote

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"

	"github.com/isomorphisms/sms-book-reader/internal/sms"
)

var safeSender = regexp.MustCompile(`^\+?[a-zA-Z0-9][a-zA-Z0-9_-]{0,79}$`)

type Service struct {
	Catalog *Catalog
	Texts   *Texts
	Store   Store
}

func (s *Service) Handle(ctx context.Context, in sms.Inbound) ([]sms.Outbound, error) {
	if !safeSender.MatchString(in.From) || len(in.Body) > 512 || len(in.ID) > 128 {
		return nil, errors.New("invalid sender, message, or inbound ID")
	}
	if s.Catalog == nil || s.Texts == nil {
		return nil, errors.New("reader not configured")
	}
	unlock, err := s.Store.lock(ctx, in.From)
	if err != nil {
		return nil, err
	}
	defer unlock()

	st, err := s.Store.Load(in.From)
	if err != nil {
		return nil, err
	}
	bodyHashBytes := sha256.Sum256([]byte(in.Body))
	bodyHash := hex.EncodeToString(bodyHashBytes[:])
	if in.ID != "" {
		for _, receipt := range st.Recent {
			if receipt.ID == in.ID && receipt.CarrierSMS == in.CarrierSMS {
				if receipt.BodyHash != bodyHash {
					return nil, errors.New("inbound ID reused with different body")
				}
				return []sms.Outbound{{To: in.From, Body: receipt.Reply}}, nil
			}
		}
	}
	var answer string
	if in.CarrierSMS {
		answer, err = s.carrierAnswer(ctx, st, in.Body)
	} else {
		answer, err = s.answer(ctx, st, in.Body)
	}
	if err != nil {
		return nil, err // do not advance if remote retrieval or storage fails
	}
	if st.sourceReply.End > st.sourceReply.Start {
		mark := st.Bookmarks[st.Current]
		mark.remember(st.sourceReply)
		st.Bookmarks[st.Current] = mark
	}
	if in.ID != "" {
		st.Recent = append(st.Recent, Receipt{ID: in.ID, CarrierSMS: in.CarrierSMS, BodyHash: bodyHash, Reply: answer})
		if len(st.Recent) > maxReceipts {
			st.Recent = st.Recent[len(st.Recent)-maxReceipts:]
		}
	}
	if err := s.Store.Save(in.From, st); err != nil {
		return nil, err
	}
	return []sms.Outbound{{To: in.From, Body: answer}}, nil
}

const invitation = "What would you like to read? Try a title, or ask what books are available."

type action int

const (
	repeat action = iota
	resume
	advance
	previous
	restart
	location
	italian
	workingVersion
	compareVersions
	annotation
	preview
	readCanto
	wordQuestion
	searchWord
	readResult
	ordinalParallel
	moreResults
	chooseWordUse
	suggestWords
	pictureRequest
	passageQuestion
)

func (s *Service) turn(ctx context.Context, st *State, bookID string, act action, size pace, query string) (string, error) {
	b := s.Catalog.byID[bookID]
	if b == nil {
		return s.Catalog.List(), nil
	}
	if (act == preview || act == readCanto) && b.Format != "aranda-infierno" && b.Format != "se-inferno" {
		return "Choose a Dante edition for canto numbers. # lists the books.", nil
	}
	doc, err := s.Texts.load(ctx, b)
	if err != nil {
		return "", fmt.Errorf("%w; bookmark unchanged: %v", sms.ErrUpstream, err)
	}
	mark, found := st.Bookmarks[b.ID]
	if found && mark.Source == b.SourceBlob && len(mark.Delivered) == 0 {
		doc.recoverDeliveries(b, &mark)
	}
	if act == restart {
		found = false
	} else if found {
		if mark.Source != b.SourceBlob || !doc.hasPassage(mark.Page) || !doc.hasPassage(mark.focus()) {
			return "", errors.New("saved place does not match this edition")
		}
	} else if old, ok := st.Positions[b.ID]; ok {
		mark.Page, found = doc.oldPage(old)
		if !found {
			return "", errors.New("invalid bookmark from the previous reader")
		}
		if doc.hasPassage(doc.legacy[old]) {
			mark.remember(doc.legacy[old]) // former word-wrapped reply; headings can map to empty spans
		}
	}
	if !found {
		first, _ := doc.next(0, size) // parseDocument requires a nonempty edition
		fresh := bookmark{Page: first}
		if mark.Source == b.SourceBlob {
			fresh.Delivered = mark.Delivered
		}
		mark = fresh
	}
	var target span
	if act == preview || act == readCanto {
		var ok bool
		target, ok = doc.lookupCanto(query)
		if !ok {
			if b.Format == "se-inferno" {
				return "Choose a canto from 1 to 34 and verses within that canto.", nil
			}
			return "You can look up a canto by number, or a verse range in canto I, verses 1–30.", nil
		}
	}
	if st.Topic != nil && !st.Topic.applies(b, mark) {
		st.Topic = nil
	}
	var reply string
	atEnd := false
	switch act {
	case suggestWords, pictureRequest, passageQuestion:
		st.CarrierAside = nil
		reply = doc.studyReply(b, st, mark, act, query)
	case wordQuestion, chooseWordUse, searchWord, readResult, ordinalParallel, moreResults:
		// A new question supersedes an unfinished lookup, while the reading
		// cursor stays available for "go on".
		st.CarrierAside = nil
		reply = doc.wordTurn(b, st, &mark, act, query)
	case resume:
		mark.Preview = nil
	case advance:
		if !found {
			break
		}
		mark.Preview = nil
		var next span
		if n := len(mark.Ahead); n > 0 && size == usual {
			next = mark.Ahead[n-1]
			if !doc.hasPassage(next) {
				return "", errors.New("invalid saved next passage")
			}
			mark.Ahead = mark.Ahead[:n-1]
		} else {
			var ok bool
			next, ok = doc.next(mark.Page.End, size)
			if !ok {
				atEnd = true
				break
			}
			mark.Ahead = nil
		}
		mark.Trail = pushPage(mark.Trail, mark.Page)
		mark.Page = next
	case previous:
		if mark.Preview != nil {
			mark.Preview = nil
			break
		}
		old := mark.Page
		if n := len(mark.Trail); n > 0 {
			mark.Page = mark.Trail[n-1]
			if !doc.hasPassage(mark.Page) {
				return "", errors.New("invalid saved previous passage")
			}
			mark.Trail = mark.Trail[:n-1]
		} else if p, ok := doc.before(old.Start); ok {
			mark.Page = p
		}
		if mark.Page != old {
			mark.Ahead = pushPage(mark.Ahead, old)
		}
	case preview, readCanto:
		if act == preview {
			mark.Preview = &target
		} else if found {
			mark.readFrom(target)
		} else {
			mark.Page = target
		}
	}
	switch act {
	case advance, previous, restart, preview, readCanto, annotation:
		st.Topic = nil
	case resume:
		if st.Topic != nil && !st.Topic.applies(b, mark) {
			st.Topic = nil
		}
	}
	mark.Source = b.SourceBlob
	st.Current = b.ID
	st.Bookmarks[b.ID] = mark
	delete(st.Positions, b.ID)
	if reply != "" {
		return reply, nil
	}
	if atEnd {
		return "End of " + b.Title + ". You can reread the ending.", nil
	}
	p := mark.focus()
	switch act {
	case location:
		return doc.place(b, p), nil
	case preview:
		st.sourceReply = p
		return doc.reference(b, p) + "\n\n" + doc.body[p.Start:p.End], nil
	case italian, workingVersion, compareVersions:
		text, translated := doc.versions(b, p, act)
		if translated && st.Topic != nil {
			st.Topic.OtherEditionShown = true
		}
		return text, nil
	case annotation:
		text, _ := doc.notes(p, query)
		return text, nil
	default:
		st.readingReply = mark.Preview == nil
		st.readingAction = act
		st.sourceReply = doc.trimmedRange(p)
		return doc.body[st.sourceReply.Start:st.sourceReply.End], nil
	}
}
