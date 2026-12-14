package remote

import "fmt"

// The ordinal counts occurrences of the last word in the displayed Spanish
// or English text. The available Italian is aligned to passages, so return
// the whole corresponding quotation with its original line breaks.
func (d *document) wordParallel(book *Book, focus span, word string, ordinal int) (string, bool) {
	if word == "" {
		return "Which word? Ask about a word in the passage first.", false
	}
	if ordinal < 1 {
		return "Which occurrence do you mean? Count from 1.", false
	}
	hits := d.wordOccurrences(focus, word, ordinal)
	if len(hits) < ordinal {
		return fmt.Sprintf("There is no occurrence %d of ‘%s’ in this passage.", ordinal, word), false
	}
	units := d.onPage(hits[ordinal-1])
	if len(units) != 1 || (units[0].study != nil && units[0].study.italian == "") {
		return "No aligned Italian for this occurrence.", false
	}
	u := units[0]
	return d.versions(book, span{max(u.Start, focus.Start), min(u.End, focus.End)}, italian)
}
