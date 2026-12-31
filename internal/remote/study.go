package remote

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/isomorphisms/sms-book-reader/internal/sms"
)

func (d *document) reference(book *Book, p span) string {
	on := d.onPage(p)
	where := book.Title + " / " + on[0].section
	if first, last := on[0].firstVerse, on[len(on)-1].lastVerse; first > 0 && last > 0 {
		if first == last {
			where += fmt.Sprintf(", v. %d", first)
		} else {
			where += fmt.Sprintf(", vv. %d-%d", first, last)
		}
		if p.Start > on[0].Start || p.End < on[len(on)-1].End {
			where += " (fragment)"
		}
	}
	if book.Edition != "" {
		where += " (" + book.Edition + ")"
	}
	return where
}

func (d *document) place(book *Book, p span, singleSegment bool) string {
	progress := d.wordPosition(p)
	where := d.reference(book, p) + progress
	// An incipit distinguishes two places in the same chapter.
	words := strings.Fields(d.body[p.Start:p.End])
	opening := strings.Join(words[:min(9, len(words))], " ")
	if len(words) > 9 {
		opening += "..."
	}
	full := where + "\n" + opening
	if !singleSegment || sms.SegmentCount(full) == 1 {
		return full
	}
	// A location check should never make the next 0 page through a
	// description of the book instead of returning to the literature.
	if sms.SegmentCount(where) == 1 {
		return where
	}
	brief := Book{Title: book.Title}
	where = d.reference(&brief, p) + progress
	if sms.SegmentCount(where) == 1 {
		return where
	}
	return book.ID + progress
}

// The displayed words identify a place independently of the chosen pace,
// carrier budget and number of previous requests. Count a split word on
// both pages where part of it is visible. Omit edition footnote markers.
func (d *document) wordPosition(p span) string {
	d.wordOffsets.Do(d.indexWords)
	first := d.unitIndex(p.Start)
	last := first + len(d.onPage(p)) - 1
	before, through := d.wordsBefore[first], d.wordsBefore[last+1]
	if p.Start > d.units[first].Start {
		before += d.countWords(span{d.units[first].Start, p.Start})
	}
	if p.End < d.units[last].End {
		through -= d.countWords(span{p.End, d.units[last].End})
	}
	total := d.wordsBefore[len(d.units)]
	switch {
	case before == through:
		return ""
	case before+1 == through:
		return fmt.Sprintf("\nWord %d of %d", through, total)
	default:
		return fmt.Sprintf("\nWords %d-%d of %d", before+1, through, total)
	}
}

func (d *document) indexWords() {
	d.wordsBefore = make([]int, len(d.units)+1)
	for i, u := range d.units {
		d.wordsBefore[i+1] = d.wordsBefore[i] + d.countWords(u.span)
	}
}

func (d *document) countWords(window span) int {
	count := 0
	for hit := range d.sourceWords(window) {
		if hit.Start > 0 && hit.End < len(d.body) && d.body[hit.Start-1] == '[' &&
			d.body[hit.End] == ']' && d.footnotes[d.body[hit.Start:hit.End]] != "" {
			continue
		}
		count++
	}
	return count
}

type gloss struct {
	book    string
	verse   int // first verse of the alignment, zero for general vocabulary
	word    string
	aliases string
	answer  string
}

// A gloss can only answer a question if its word occurs on the current page.
// Spellings without accents are accepted from a phone keypad.
var glossary = []gloss{
	{"infierno", 1, "obscura", "oscura oscuridad", "«Obscura» es una grafía de «oscura». Dante escribe «selva oscura». Aranda conserva la imagen del bosque."},
	{"infierno", 1, "viaje", "camino cammin diritta", "Aranda usa «viaje» para el curso de la vida y «camino recto» para «diritta via», la senda de la que Dante se apartó."},
	{"infierno", 1, "selva", "forest wood bosque", "«Selva» es el bosque en el que Dante se encuentra perdido. Aranda conserva la palabra del italiano."},
	{"infierno", 4, "espesa", "espeso densa", "«Espesa» describe una selva tan densa que cuesta atravesarla."},
	{"infierno", 4, "pavor", "miedo", "«Pavor» es un miedo intenso. Aquí regresa cuando Dante recuerda la selva."},
	{"infierno", 13, "cima", "spalle hombros", "Dante escribe «spalle», hombros. Donde el monte italiano tiene cuerpo, Aranda hace que Dante vea su «cima»."},
	{"infierno", 19, "angustia", "pieta piedad", "Aranda traduce «pieta» por «angustia» para expresar el sufrimiento de la noche que acaba de pasar."},
	{"infierno", 22, "piélago", "pelago mar", "«Piélago» es el mar abierto. El náufrago ya está en la orilla cuando se vuelve para mirarlo."},
	{"infierno", 22, "playa", "orilla riva", "En el símil del náufrago, «playa» es la orilla a la que llega. El italiano dice «riva»."},
	{"infierno", 28, "solitaria playa", "playa piaggia ladera", "Dante escribe «piaggia diserta». Aquí es la ladera por la que sube. «Playa» prolonga la imagen del náufrago de la frase anterior."},
	{"nostromo", 0, "ox-hides", "ox hide hides", "Ox-hides are the skins of cattle. They are one of the goods traded through Sulaco."},
	{"nostromo", 0, "galleons", "galleon", "A galleon is a large sailing ship. Conrad pictures these heavy vessels waiting for enough wind to move."},
	{"alice", 0, "daisy-chain", "daisy daisies", "A daisy-chain is a string of flowers linked by their stems. Alice is wondering whether to get up and pick them."},
}

func keypadLetter(r rune) rune {
	switch unicode.ToLower(r) {
	case 'á', 'à':
		return 'a'
	case 'é', 'è':
		return 'e'
	case 'í', 'ì':
		return 'i'
	case 'ó', 'ò':
		return 'o'
	case 'ú', 'ù', 'ü':
		return 'u'
	}
	return unicode.ToLower(r)
}

func searchable(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return keypadLetter(r)
		}
		return ' '
	}, s)
	return " " + strings.Join(strings.Fields(s), " ") + " "
}

func (d *document) versions(book *Book, p span, act action) (string, bool) {
	if book.Format == "se-inferno" {
		return "No parallel text is linked to this English passage. For the Spanish edition, send Infierno.", false
	}
	if book.Format != "aranda-infierno" {
		return "The shelf has one edition of " + book.Title + ".", false
	}
	units := d.onPage(p)
	var original, working []string
	for _, u := range units {
		if u.study == nil {
			return "No aligned Italian for this passage. The aligned text covers Infierno I, vv. 1–30.", false
		}
		original = append(original, u.study.italian)
		if u.study.working != "" {
			working = append(working, u.study.working)
		}
	}
	if act == workingVersion && len(working) != len(units) {
		return "The working Spanish covers Infierno I, vv. 13–30.", false
	}
	if p.Start != units[0].Start || p.End != units[len(units)-1].End {
		return d.alignmentLookup(units, act), false
	}
	italianText := strings.Join(original, "\n\n")
	if act == italian {
		return italianText, true
	}
	workingText := "Versión de trabajo\n" + strings.Join(working, " ")
	if act == workingVersion {
		return workingText, true
	}
	reply := d.reference(book, p) + "\n\nItaliano\n" + italianText + "\n\nAranda y Sanjuán\n" + d.body[p.Start:p.End]
	if len(working) == len(units) {
		reply += "\n\n" + workingText
	}
	return reply, true
}

// A partial SMS cannot identify exactly which Italian words correspond.
// Offer the complete aligned passage without moving the reading bookmark.
func (d *document) alignmentLookup(units []unit, act action) string {
	first := d.units[d.completeFrom(d.unitIndex(units[0].Start))]
	last := d.units[d.completeThrough(d.unitIndex(units[len(units)-1].Start))]
	command := "IT"
	switch act {
	case workingVersion:
		command = "OTRA"
	case compareVersions:
		command = "COMPARE"
	}
	return fmt.Sprintf("This is part of an alignment. Text CANTO 1 VV. %d-%d, then %s. Text B to return.", first.firstVerse, last.lastVerse, command)
}

func (d *document) notes(book *Book, p span, query string) (string, bool) {
	units := d.onPage(p)
	var answers []string
	page := d.body[p.Start:p.End]
	words, asked := searchable(page), searchable(query)
	var glosses []string
	for _, g := range glossary {
		if g.book != book.ID {
			continue
		}
		if g.verse != 0 {
			matched := false
			for _, u := range units {
				if u.study != nil && u.study.firstVerse == g.verse && strings.Contains(searchable(d.body[max(p.Start, u.Start):min(p.End, u.End)]), searchable(g.word)) {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}
		if !strings.Contains(words, searchable(g.word)) {
			continue
		}
		if query == "" || strings.Contains(asked, searchable(g.word)) {
			glosses = append(glosses, g.answer)
			continue
		}
		for _, alias := range strings.Fields(g.aliases) {
			if strings.Contains(asked, searchable(alias)) {
				glosses = append(glosses, g.answer)
				break
			}
		}
	}
	for _, ref := range noteRef.FindAllStringSubmatchIndex(page, -1) {
		id := page[ref[2]:ref[3]]
		note := d.footnotes[id]
		if note == "" {
			continue
		}
		// The edition attaches the number directly to the word it glosses.
		before := strings.Fields(searchable(page[:ref[0]]))
		matchesWord := len(before) > 0 && strings.Contains(asked, searchable(before[len(before)-1]))
		if query == "" || strings.Contains(asked, searchable(id)) || matchesWord {
			answers = append(answers, "["+id+"] "+note)
		}
	}
	if len(answers) == 0 && query == "" {
		for _, u := range units {
			if u.study != nil {
				answers = append(answers, u.study.note)
			}
		}
	}
	if len(answers) == 0 {
		answers = glosses
	}
	if len(answers) == 0 {
		return "No reading note for that here. You can keep reading whenever you’re ready.", false
	}
	return strings.Join(answers, "\n\n"), true
}
