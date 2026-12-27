package remote

import (
	"context"
	"strconv"
	"strings"
)

func (s *Service) answer(ctx context.Context, st *State, original string) (string, error) {
	raw, cmd := commandText(original)
	if answer, ok := s.readerControl(st, raw, cmd); ok {
		return answer, nil
	}
	if act, size, ok := readingCommand(cmd); ok {
		return s.turn(ctx, st, st.Current, act, size, "")
	}
	if ref, ok := strings.CutPrefix(cmd, "read from "); ok && cantoRequest.MatchString(ref) {
		return s.turn(ctx, st, st.Current, readCanto, usual, ref)
	}
	query := bookQuery(cmd)
	if shelf, address, ok := strings.Cut(query, " "); ok && decimal(shelf) {
		return s.openAddress(ctx, st, shelf, address)
	}
	if book := s.Catalog.FindNumber(query); book != nil {
		return s.turn(ctx, st, book.ID, resume, usual, "")
	}
	if st.Current == "" {
		return s.Catalog.List(), nil
	}
	if cantoRequest.MatchString(cmd) {
		return s.turn(ctx, st, st.Current, preview, usual, cmd)
	}
	return s.studyQuestion(ctx, st, original, raw, cmd)
}

func (s *Service) readerControl(st *State, raw, cmd string) (string, bool) {
	if number, ok := strings.CutPrefix(cmd, "#"); ok {
		first, _ := strconv.Atoi(strings.TrimSpace(number))
		return s.Catalog.listFrom(first), true
	}
	switch cmd {
	case "1 sms", "one sms":
		st.SingleSegment = true
		return "One SMS per reply. 00 rereads your place. 0 continues. Text NORMAL for whole passages.", true
	case "normal":
		st.SingleSegment = false
		return "Whole passages. Long replies may use several SMS segments. 00 rereads your place. 0 continues.", true
	}
	if raw == "?" || cmd == "help" || cmd == "ayuda" {
		if st.Current == "" {
			return "Text # for picks or #1 for all books. Send a number or READ and a title. Try 1 for Nostromo or 4 5 for Dante canto 5. Text 1 SMS to limit reply length.", true
		}
		return help(st.Current), true
	}
	switch cmd {
	case "", "book", "picks":
		return s.Catalog.List(), true
	case "all", "books", "libros", "list", "catalog", "library", "show books", "show me books", "what books do you have", "what books are available":
		return s.Catalog.listFrom(1), true
	case "edition", "source", "edicion", "edición":
		if b := s.Catalog.byID[st.Current]; b != nil {
			details := b.Title + " - " + b.Author
			if b.Edition != "" {
				details += "\n" + b.Edition
			}
			if b.SourcePage != "" {
				details += "\n" + b.SourcePage
			}
			return details, true
		}
		return s.Catalog.List(), true
	case "pause", "pausa", "stop here", "let's stop here", "hasta aquí":
		if st.Current == "" {
			return invitation, true
		}
		return "I’ll keep your place.", true
	}
	return "", false
}

func bookQuery(cmd string) string {
	query := cmd
	for _, prefix := range []string{"i'd like to start reading ", "i would like to start reading ", "i would like to read ", "i'd like to read ", "i want to start reading ", "i want to read ", "can i read ", "let me read ", "begin reading ", "start reading ", "read me ", "read ", "begin ", "start ", "select ", "choose ", "quiero leer ", "vamos a leer ", "leer ", "lee "} {
		if strings.HasPrefix(query, prefix) {
			query = strings.TrimSpace(strings.TrimPrefix(query, prefix))
			break
		}
	}
	return strings.TrimPrefix(strings.TrimPrefix(query, "the book "), "book ")
}

func (s *Service) openAddress(ctx context.Context, st *State, shelf, address string) (string, error) {
	b := s.Catalog.FindNumber(shelf)
	if b == nil {
		return s.Catalog.List(), nil
	}
	if b.Format == "course" {
		if !decimal(address) {
			return courseHelp, nil
		}
		return s.turn(ctx, st, b.ID, readChapter, usual, address)
	}
	if b.ID == "nostromo" {
		section, valid := nostromoSection(address)
		if !valid {
			return "For Nostromo text 1, part and chapter. Try 1 2 1 for part 2, chapter 1. # lists the books.", nil
		}
		return s.turn(ctx, st, b.ID, readChapter, usual, section)
	}
	if decimal(address) {
		return s.turn(ctx, st, b.ID, readCanto, usual, "canto "+address)
	}
	return "For a canto, send 3 or 4 followed by its number. Try 4 5. # lists the books.", nil
}

func (s *Service) studyQuestion(ctx context.Context, st *State, original, raw, cmd string) (string, error) {
	intent := parseContextIntent(original)
	switch intent.Kind {
	case "word":
		return s.turn(ctx, st, st.Current, wordQuestion, usual, intent.Word)
	case "search-again":
		return s.turn(ctx, st, st.Current, searchWord, usual, "")
	case "search":
		return s.turn(ctx, st, st.Current, searchWord, usual, intent.Word)
	case "more-results":
		return s.turn(ctx, st, st.Current, moreResults, usual, "")
	case "choose":
		return s.turn(ctx, st, st.Current, readResult, usual, strconv.Itoa(intent.Ordinal))
	case "parallel":
		return s.turn(ctx, st, st.Current, ordinalParallel, usual, strconv.Itoa(intent.Ordinal))
	}
	// Keep the older keypad spellings for word questions and edition notes.
	// An unrecognized question may quote a word for an entirely different reason.
	note, explicitNote := strings.CutPrefix(cmd, "note ")
	if !explicitNote {
		note, explicitNote = strings.CutPrefix(cmd, "nota ")
	}
	if explicitNote {
		if note != "" && strings.Trim(note, "0123456789") == "" {
			return s.turn(ctx, st, st.Current, annotation, usual, note)
		}
		if readingWord(note) {
			return s.turn(ctx, st, st.Current, wordQuestion, usual, note)
		}
	}
	question := strings.HasSuffix(raw, "?") || strings.HasPrefix(raw, "?") || strings.HasPrefix(raw, "¿")
	if question && readingWord(cmd) {
		return s.turn(ctx, st, st.Current, wordQuestion, usual, cmd)
	}
	// Some glossary headings are full phrases, e.g. "solitaria playa".
	if !explicitNote {
		note = cmd
	}
	if question || explicitNote {
		for _, gloss := range glossary {
			if note == gloss.word {
				return s.turn(ctx, st, st.Current, annotation, usual, note)
			}
		}
		st.Topic = nil
		return "No reading note for that question. Which word or numbered note do you mean?", nil
	}
	st.Topic = nil
	return "Would you like to keep reading, see that passage again, or ask about a word?", nil
}

func help(current string) string {
	keys := "0 next, 00 reread, 000 back, # picks, #1 all. WHERE place, EDITION source. 1 SMS limits replies."
	switch current {
	case "oberlin", "oberlin-texts":
		return courseHelp
	case "nostromo":
		return keys + " Text 1 2 1 for part 2, chapter 1. Try FIND SILVER AHEAD."
	case "infierno":
		return keys + " CANTO 5 looks up V. READ FROM CANTO 5 starts it. IT Italian."
	case "inferno-longfellow":
		return keys + " CANTO 5 looks up V. READ FROM CANTO 5 starts it."
	}
	return keys + " Ask about a word or text FIND followed by the word and AHEAD."
}

func decimal(s string) bool {
	return s != "" && strings.Trim(s, "0123456789") == ""
}

func commandText(original string) (string, string) {
	raw := normalized(strings.ReplaceAll(original, "’", "'"))
	cmd := strings.Trim(strings.TrimSpace(raw), " \t.!?¿¡")
	cmd = strings.TrimPrefix(cmd, "please ")
	cmd = strings.TrimSuffix(cmd, " please")
	cmd = strings.TrimPrefix(cmd, "could you ")
	cmd = strings.TrimPrefix(cmd, "can you ")
	return raw, cmd
}

// Ordinary reading controls are shared by every edition.
func readingCommand(cmd string) (action, pace, bool) {
	switch cmd {
	case "hi", "hello", "hola", "read", "leer", "start", "start reading", "begin reading", "i want to read",
		"resume", "resume reading", "where was i", "pick up where i left off", "where did i leave off", "resume my book", "back to reading", "volvamos a la lectura", "retomar la lectura":
		return resume, usual, true
	case "0", "n", "next", "more", "siguiente", "sigue", "otro", "continúa", "continue", "continue reading", "next passage", "the next passage", "keep reading", "go on", "another passage", "keep going", "read some more", "what happens next", "yes":
		return advance, usual, true
	case "longer", "more text", "más largo", "mas largo", "un poco más largo", "un poco mas largo":
		return advance, long, true
	case "shorter", "less text", "más corto", "mas corto", "menos":
		return advance, short, true
	case "00", "just the text", "solo el texto", "sólo el texto", "again", "otra vez", "repite", "repeat", "repeat that", "read that again", "can i see that again", "show me that again":
		return repeat, usual, true
	case "000", "b", "back", "previous", "atrás", "atras", "anterior", "the previous passage", "show me the previous passage", "go back one passage", "el pasaje anterior":
		return previous, usual, true
	case "start over", "restart", "from the beginning", "desde el principio":
		return restart, usual, true
	case "where", "dónde", "donde", "lugar":
		return location, usual, true
	case "otra", "otra versión", "otra version", "versión de trabajo", "version de trabajo", "working translation", "show me the working translation":
		return workingVersion, usual, true
	case "compare", "compare translations", "compare the translations", "compare the versions", "compare with the italian", "comparar traducciones", "compara las traducciones", "en paralelo":
		return compareVersions, usual, true
	case "it", "italian", "italiano", "original", "in italian", "en italiano", "and in italian", "show me the italian", "y en italiano", "muéstrame el original":
		return italian, usual, true
	case "*", "what does that mean", "what does this mean", "qué significa eso", "qué significa esto", "que significa eso", "que significa esto", "note", "notes", "reading notes", "nota", "notas", "what changes here", "explain", "por qué", "why":
		return annotation, usual, true
	}
	return repeat, usual, false
}
