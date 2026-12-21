package remote

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/isomorphisms/sms-book-reader/internal/sms"
)

var safeSender = regexp.MustCompile(`^\+?[a-zA-Z0-9][a-zA-Z0-9_-]{0,79}$`)

type Service struct {
	Journal *Journal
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
	var unlock func()
	var err error
	if s.Journal != nil {
		stripe := s.Journal.stripe(sha256.Sum256([]byte(in.From)))
		stripe.Lock()
		unlock = stripe.Unlock
		if ctx.Err() != nil {
			unlock()
			return nil, ctx.Err()
		}
	} else {
		unlock, err = s.Store.lock(ctx, in.From)
	}
	if err != nil {
		return nil, err
	}
	defer unlock()

	var st *State
	if s.Journal != nil {
		st, err = s.Journal.load(in.From)
	} else {
		st, err = s.Store.Load(in.From)
	}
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
	st.carrierSMS = in.CarrierSMS
	if st.carrierSMS || st.SingleSegment || st.CarrierAside != nil {
		answer, err = s.carrierAnswer(ctx, st, in.Body)
	} else {
		answer, err = s.answer(ctx, st, in.Body)
	}
	if err != nil {
		return nil, err // do not advance if remote retrieval or storage fails
	}
	if in.ID != "" {
		st.Recent = append(st.Recent, Receipt{ID: in.ID, CarrierSMS: in.CarrierSMS, BodyHash: bodyHash, Reply: answer})
		if len(st.Recent) > maxReceipts {
			st.Recent = st.Recent[len(st.Recent)-maxReceipts:]
		}
	}
	if s.Journal != nil {
		err = s.Journal.save(in.From, st, in.ID != "")
	} else {
		err = s.Store.Save(in.From, st)
	}
	if err != nil {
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
	readChapter
	wordQuestion
	searchWord
	readResult
	ordinalParallel
	moreResults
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
	target, hint := doc.requestedPassage(b, act, query)
	if hint != "" {
		return hint, nil
	}
	mark, found, err := st.openBookmark(b, doc, act, size)
	if err != nil {
		return "", err
	}
	reply, err := doc.applyRequest(b, st, &mark, found, act, size, query, target)
	if err != nil {
		return "", err
	}
	mark.Source = b.SourceBlob
	st.Current = b.ID
	st.Bookmarks[b.ID] = mark
	delete(st.Positions, b.ID)
	return reply, nil
}

func (st *State) openBookmark(b *Book, doc *document, act action, size pace) (bookmark, bool, error) {
	mark, found := st.Bookmarks[b.ID]
	if act == restart {
		found = false
	} else if found {
		if mark.Source != b.SourceBlob || !doc.hasReadingPage(mark.position()) || !doc.hasPassage(mark.focus()) {
			return bookmark{}, false, errors.New("saved place does not match this edition")
		}
		if err := mark.migrateCarrierPage(b, doc); err != nil {
			return bookmark{}, false, err
		}
	} else if old, ok := st.Positions[b.ID]; ok {
		mark.Page, found = doc.oldPage(old)
		if !found {
			return bookmark{}, false, errors.New("invalid bookmark from the previous reader")
		}
	}
	if !found {
		first, _ := doc.next(0, size) // parseDocument requires a nonempty edition
		mark = bookmark{Page: first}
	}
	return mark, found, nil
}

// Invalid chapter and canto addresses never change the active book or position.
func (doc *document) requestedPassage(b *Book, act action, query string) (span, string) {
	var target span
	switch act {
	case readChapter:
		var ok bool
		target, ok = doc.chapterOpening(query)
		if !ok {
			return span{}, "No such chapter. Parts 1 and 2 have 8 chapters each. Part 3 has 13. Try 1 3 1."
		}
	case preview, readCanto:
		var ok bool
		target, ok = doc.lookupCanto(query)
		if !ok {
			if b.Format == "se-inferno" {
				return span{}, "Choose a canto from 1 to 34 and verses within that canto."
			}
			return span{}, "You can look up a canto by number, or a verse range in canto I, verses 1–30."
		}
	}
	return target, ""
}

func (doc *document) applyRequest(b *Book, st *State, mark *bookmark, found bool, act action, size pace, query string, target span) (string, error) {
	if st.Topic != nil && !st.Topic.applies(b, *mark) {
		st.Topic = nil
	}
	if act != location {
		st.CarrierAside = nil // A new reading or study request replaces any pending lookup.
	}
	var reply string
	atEnd := false
	switch act {
	case wordQuestion, searchWord, readResult, ordinalParallel, moreResults:
		reply = doc.wordTurn(b, st, mark, act, query)
	case resume:
		mark.Preview = nil
	case advance:
		if !found {
			break
		}
		mark.Preview = nil
		next, ok := mark.nextPage(doc, size)
		if !ok {
			atEnd = true
			break
		}
		if !doc.hasReadingPage(next) {
			return "", errors.New("invalid saved next passage")
		}
		mark.Trail = pushPage(mark.Trail, mark.position())
		mark.setPosition(next)
	case previous:
		if mark.Preview != nil {
			mark.Preview = nil
			break
		}
		if prior, ok := mark.previousPage(doc); ok {
			if !doc.hasReadingPage(prior) {
				return "", errors.New("invalid saved previous passage")
			}
			mark.Ahead = pushPage(mark.Ahead, mark.position())
			mark.setPosition(prior)
		}
	case preview, readCanto, readChapter:
		if act == preview {
			mark.Preview = &target
		} else if found {
			mark.readFrom(target)
		} else {
			mark.Page = target
		}
	}
	switch act {
	case advance, previous, restart, preview, readCanto, readChapter, annotation:
		st.Topic = nil
	case resume:
		if st.Topic != nil && !st.Topic.applies(b, *mark) {
			st.Topic = nil
		}
	}
	if reply != "" {
		return reply, nil
	}
	if atEnd {
		return "End of " + b.Title + ". You can reread the ending.", nil
	}
	return doc.showPassage(b, st, mark, act, query), nil
}

func (doc *document) showPassage(b *Book, st *State, mark *bookmark, act action, query string) string {
	p := mark.focus()
	switch act {
	case location:
		return doc.place(b, p, st.SingleSegment)
	case preview:
		return doc.reference(b, p) + "\n\n" + doc.body[p.Start:p.End]
	case italian, workingVersion, compareVersions:
		text, translated := doc.versions(b, p, act)
		if translated && st.Topic != nil {
			st.Topic.OtherEditionShown = true
		}
		return text
	case annotation:
		text, _ := doc.notes(b, p, query)
		return text
	default:
		if mark.Preview == nil && (st.carrierSMS || st.SingleSegment || mark.Through != 0) {
			return mark.carrierReading(st, doc)
		}
		return strings.TrimSpace(doc.body[p.Start:p.End])
	}
}
