package remote

import (
	"fmt"
	"strings"
	"unicode"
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

func (d *document) place(book *Book, p span) string {
	where := d.reference(book, p)
	// An incipit distinguishes two places in the same chapter.
	words := strings.Fields(d.body[p.Start:p.End])
	if len(words) > 9 {
		return where + "\n" + strings.Join(words[:9], " ") + "…"
	}
	return where + "\n" + strings.Join(words, " ")
}

type gloss struct {
	verse   int // first verse of the alignment, zero for general vocabulary
	word    string
	aliases string
	answer  string
}

// A gloss can only answer a question if its word occurs on the current page.
// Spellings without accents are accepted from a phone keypad.
var glossary = []gloss{
	{1, "obscura", "oscura oscuridad", "«Obscura» es una grafía de «oscura». Dante escribe «selva oscura». Aranda conserva la imagen del bosque."},
	{1, "viaje", "camino cammin diritta", "Aranda usa «viaje» para el curso de la vida y «camino recto» para «diritta via», la senda de la que Dante se apartó."},
	{1, "selva", "forest wood bosque", "«Selva» es el bosque en el que Dante se encuentra perdido. Aranda conserva la palabra del italiano."},
	{4, "espesa", "espeso densa", "«Espesa» describe una selva tan densa que cuesta atravesarla."},
	{4, "pavor", "miedo", "«Pavor» es un miedo intenso. Aquí regresa cuando Dante recuerda la selva."},
	{13, "cima", "spalle hombros", "Dante escribe «spalle», hombros. Donde el monte italiano tiene cuerpo, Aranda hace que Dante vea su «cima»."},
	{19, "angustia", "pieta piedad", "Aranda traduce «pieta» por «angustia» para expresar el sufrimiento de la noche que acaba de pasar."},
	{22, "piélago", "pelago mar", "«Piélago» es el mar abierto. El náufrago ya está en la orilla cuando se vuelve para mirarlo."},
	{22, "playa", "orilla riva", "En el símil del náufrago, «playa» es la orilla a la que llega. El italiano dice «riva»."},
	{28, "solitaria playa", "playa piaggia ladera", "Dante escribe «piaggia diserta». Aquí es la ladera por la que sube. «Playa» prolonga la imagen del náufrago de la frase anterior."},
	{0, "ox-hides", "ox hide hides", "Ox-hides are the skins of cattle. They are one of the goods traded through Sulaco."},
	{0, "galleons", "galleon", "A galleon is a large sailing ship. Conrad pictures these heavy vessels waiting for enough wind to move."},
	{0, "daisy-chain", "daisy daisies", "A daisy-chain is a string of flowers linked by their stems. Alice is wondering whether to get up and pick them."},
}

func searchable(s string) string {
	s = strings.Map(func(r rune) rune {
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
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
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
	if p.Start != units[0].Start || p.End != units[len(units)-1].End {
		return "This saved passage covers part of an alignment. You can look up a complete range by verse in canto I.", false
	}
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
	italianText := strings.Join(original, "\n\n")
	if act == italian {
		return italianText, true
	}
	workingText := "Versión de trabajo\n" + strings.Join(working, " ")
	if act == workingVersion {
		if len(working) != len(units) {
			return "The working Spanish covers Infierno I, vv. 13–30.", false
		}
		return workingText, true
	}
	reply := d.reference(book, p) + "\n\nItaliano\n" + italianText + "\n\nAranda y Sanjuán\n" + d.body[p.Start:p.End]
	if len(working) == len(units) {
		reply += "\n\n" + workingText
	}
	return reply, true
}

func (d *document) notes(p span, query string) (string, bool) {
	units := d.onPage(p)
	var answers []string
	page := d.body[p.Start:p.End]
	words, asked := searchable(page), searchable(query)
	var glosses []string
	for _, g := range glossary {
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
