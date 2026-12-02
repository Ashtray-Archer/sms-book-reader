package remote

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"

	"github.com/isomorphisms/sms-book-reader/internal/sms"
)

var safeSender = regexp.MustCompile(`^\+?[a-zA-Z0-9][a-zA-Z0-9_-]{0,79}$`)

type Service struct {
	Catalog *Catalog
	Texts   *Texts
	Store   Store
	mu      sync.Mutex // single-process cursor transitions; only one instance per state dir
}

func (s *Service) Handle(ctx context.Context, in sms.Inbound) ([]sms.Outbound, error) {
	if !safeSender.MatchString(in.From) || len(in.Body) > 512 || len(in.ID) > 128 {
		return nil, errors.New("invalid sender, message, or inbound ID")
	}
	if s.Catalog == nil || s.Texts == nil {
		return nil, errors.New("reader not configured")
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	st, err := s.Store.Load(in.From)
	if err != nil {
		return nil, err
	}
	bodyHashBytes := sha256.Sum256([]byte(in.Body))
	bodyHash := hex.EncodeToString(bodyHashBytes[:])
	if in.ID != "" {
		for _, receipt := range st.Recent {
			if receipt.ID == in.ID {
				if receipt.BodyHash != bodyHash {
					return nil, errors.New("inbound ID reused with different body")
				}
				return []sms.Outbound{{To: in.From, Body: receipt.Reply}}, nil
			}
		}
	}
	answer, err := s.answer(ctx, st, in.Body)
	if err != nil {
		return nil, err // do not advance if remote retrieval or storage fails
	}
	if in.ID != "" {
		st.Recent = append(st.Recent, Receipt{ID: in.ID, BodyHash: bodyHash, Reply: answer})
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

func (s *Service) answer(ctx context.Context, st *State, original string) (string, error) {
	raw := normalized(strings.ReplaceAll(original, "’", "'"))
	cmd := strings.Trim(strings.TrimSpace(raw), " \t.!?¿¡")
	cmd = strings.TrimPrefix(cmd, "please ")
	cmd = strings.TrimSuffix(cmd, " please")
	cmd = strings.TrimPrefix(cmd, "could you ")
	cmd = strings.TrimPrefix(cmd, "can you ")
	if raw == "?" || cmd == "help" || cmd == "ayuda" {
		if st.Current == "" {
			return s.Catalog.List(), nil
		}
		return help(st.Current), nil
	}
	switch cmd {
	case "", "book", "books", "libros", "list", "catalog", "library", "#", "show books", "show me books", "what books do you have", "what books are available":
		return s.Catalog.List(), nil
	case "hi", "hello", "hola", "read", "leer", "start", "start reading", "begin reading", "i want to read",
		"resume", "resume reading", "where was i", "pick up where i left off", "where did i leave off", "resume my book", "back to reading", "volvamos a la lectura", "retomar la lectura":
		return s.turn(ctx, st, st.Current, resume, usual, "")
	case "0", "n", "next", "more", "siguiente", "sigue", "otro", "continúa", "continue", "continue reading", "next passage", "the next passage", "keep reading", "go on", "another passage", "keep going", "read some more", "what happens next", "yes":
		return s.turn(ctx, st, st.Current, advance, usual, "")
	case "longer", "more text", "más largo", "mas largo", "un poco más largo", "un poco mas largo":
		return s.turn(ctx, st, st.Current, advance, long, "")
	case "shorter", "less text", "más corto", "mas corto", "menos":
		return s.turn(ctx, st, st.Current, advance, short, "")
	case "00", "just the text", "solo el texto", "sólo el texto", "again", "otra vez", "repite", "repeat", "repeat that", "read that again", "can i see that again", "show me that again":
		return s.turn(ctx, st, st.Current, repeat, usual, "")
	case "b", "back", "previous", "atrás", "atras", "anterior", "the previous passage", "show me the previous passage", "go back one passage", "el pasaje anterior":
		return s.turn(ctx, st, st.Current, previous, usual, "")
	case "start over", "restart", "from the beginning", "desde el principio":
		return s.turn(ctx, st, st.Current, restart, usual, "")
	case "where", "dónde", "donde", "lugar":
		return s.turn(ctx, st, st.Current, location, usual, "")
	case "otra", "otra versión", "otra version", "versión de trabajo", "version de trabajo", "working translation", "show me the working translation":
		return s.turn(ctx, st, st.Current, workingVersion, usual, "")
	case "compare", "compare translations", "compare the translations", "compare the versions", "compare with the italian", "comparar traducciones", "compara las traducciones", "en paralelo":
		return s.turn(ctx, st, st.Current, compareVersions, usual, "")
	case "it", "italian", "italiano", "original", "in italian", "en italiano", "and in italian", "show me the italian", "y en italiano", "muéstrame el original":
		return s.turn(ctx, st, st.Current, italian, usual, "")
	case "*", "what does that mean", "what does this mean", "qué significa eso", "qué significa esto", "que significa eso", "que significa esto", "note", "notes", "reading notes", "nota", "notas", "what changes here", "explain", "por qué", "why":
		return s.turn(ctx, st, st.Current, annotation, usual, "")
	case "pause", "pausa", "stop here", "let's stop here", "hasta aquí":
		if st.Current == "" {
			return invitation, nil
		}
		return "I’ll keep your place.", nil
	}
	query := cmd
	for _, prefix := range []string{"i'd like to start reading ", "i would like to start reading ", "i would like to read ", "i'd like to read ", "i want to start reading ", "i want to read ", "can i read ", "let me read ", "begin reading ", "start reading ", "read me ", "read ", "begin ", "start ", "select ", "choose ", "quiero leer ", "vamos a leer ", "leer ", "lee "} {
		if strings.HasPrefix(query, prefix) {
			query = strings.TrimSpace(strings.TrimPrefix(query, prefix))
			break
		}
	}
	if book := s.Catalog.FindNumber(strings.TrimPrefix(query, "the book ")); book != nil {
		return s.turn(ctx, st, book.ID, resume, usual, "")
	}
	if st.Current == "" {
		return invitation, nil
	}
	if cantoRequest.MatchString(cmd) {
		return s.turn(ctx, st, st.Current, preview, usual, cmd)
	}
	if strings.HasSuffix(raw, "?") {
		return s.turn(ctx, st, st.Current, annotation, usual, cmd)
	}
	for _, prefix := range []string{"?", "¿", "note ", "nota ", "why ", "what ", "qué ", "que ", "por qué ", "por que "} {
		if strings.HasPrefix(raw, prefix) {
			return s.turn(ctx, st, st.Current, annotation, usual, cmd)
		}
	}
	return "Would you like to keep reading, see that passage again, or ask about a word?", nil
}

func help(current string) string {
	keys := "Try ‘keep reading’, ‘read that again’, ‘back’, or a question about a word. The shortcuts 0, 00, B and # also work."
	if current == "infierno" {
		keys += " Try ‘compare translations’ or ‘show me canto I, verses 13–30’."
	}
	return keys
}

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
)

func (s *Service) turn(ctx context.Context, st *State, bookID string, act action, size pace, query string) (string, error) {
	b := s.Catalog.byID[bookID]
	if b == nil {
		return invitation, nil
	}
	doc, err := s.Texts.load(ctx, b)
	if err != nil {
		return "", fmt.Errorf("%w; bookmark unchanged: %v", sms.ErrUpstream, err)
	}
	mark, found := st.Bookmarks[b.ID]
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
	}
	if !found {
		first, _ := doc.next(0, size) // parseDocument requires a nonempty edition
		mark = bookmark{Page: first}
	}
	atEnd := false
	switch act {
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
			if !doc.hasPassage(next) || next.Start < mark.Page.End {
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
			if !doc.hasPassage(mark.Page) || mark.Page.End > old.Start {
				return "", errors.New("invalid saved previous passage")
			}
			mark.Trail = mark.Trail[:n-1]
		} else if p, ok := doc.before(old.Start); ok {
			mark.Page = p
		}
		if mark.Page != old {
			mark.Ahead = pushPage(mark.Ahead, old)
		}
	case preview:
		if b.Format != "aranda-infierno" {
			return "Canto references are available in Infierno.", nil
		}
		p, ok := doc.lookupCanto(query)
		if !ok {
			return "You can look up a canto by number, or a verse range in canto I, verses 1–30.", nil
		}
		mark.Preview = &p
	}
	mark.Source = b.SourceBlob
	st.Current = b.ID
	st.Bookmarks[b.ID] = mark
	delete(st.Positions, b.ID)
	if atEnd {
		return "End of " + b.Title + ". You can reread the ending.", nil
	}
	p := mark.focus()
	switch act {
	case location:
		return doc.place(b, p), nil
	case preview:
		return doc.reference(b, p) + "\n\n" + doc.body[p.Start:p.End], nil
	case italian, workingVersion, compareVersions, annotation:
		return doc.studyReply(b, p, act, query), nil
	default:
		return strings.TrimSpace(doc.body[p.Start:p.End]), nil
	}
}
