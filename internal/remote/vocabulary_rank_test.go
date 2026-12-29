package remote

import (
	"os"
	"strings"
	"testing"
)

func TestUncommonWordsRanksSurfaceFormsWithinScope(t *testing.T) {
	body := "Note gig. Sepulchral capataz. Oleander."
	d := &document{body: body, units: []unit{
		{span: span{0, 9}}, {span: span{10, 29}}, {span: span{30, len(body)}},
	}}
	b := &Book{ID: "nostromo"}
	if got := d.vocabularySuggestions(b, span{0, 29}, false); got != "Words here (wordfreq): Sepulchral, gig, Note\nUnlisted: capataz" {
		t.Fatal(got)
	}
	b.ID = "infierno"
	if got := d.vocabularySuggestions(b, span{0, 9}, false); strings.Contains(got, "Words here") {
		t.Fatal(got)
	}
}

func TestOpeningFourStopsBeforeLaterChapterAndPart(t *testing.T) {
	sections := []string{"CHAPTER ONE", "CHAPTER TWO", "CHAPTER THREE", "CHAPTER FOUR", "CHAPTER FIVE", "CHAPTER ONE"}
	var d document
	for i, section := range sections {
		d.units = append(d.units, unit{span: span{i * 2, i*2 + 1}, section: section})
	}
	if window, ok := d.openingFour(); !ok || window != (span{0, 7}) {
		t.Fatalf("opening = %v, %t", window, ok)
	}
	d.units = d.units[:3]
	if _, ok := d.openingFour(); ok {
		t.Fatal("accepted a three-chapter excerpt as four chapters")
	}
}

// The complete source remains optional. The simple shortlist here is computed
// independently by compare.py from the same pinned raw bytes.
func TestNostromoPublishedRanking(t *testing.T) {
	path := os.Getenv("SMS_READER_NOSTROMO_TEXT")
	if path == "" {
		t.Skip("set SMS_READER_NOSTROMO_TEXT to the pinned 2021-0.txt")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !verifyBlob(raw, "aa01da0b011767f84b1f5bc3e491d8fbd7d87615") {
		t.Fatal("edition hash mismatch")
	}
	b := &Book{ID: "nostromo", StartAfter: "CHAPTER ONE"}
	d, err := parseDocument(raw, b)
	if err != nil {
		t.Fatal(err)
	}
	window, ok := d.openingFour()
	if !ok {
		t.Fatal("opening chapters missing")
	}
	known, unknown := d.uncommonWords(window)
	if len(known) != 2381 || unknown != "ox-hides" || known[951].word != "gig" {
		t.Errorf("forms %d, first unlisted %q, gig rank differs from evaluation", len(known), unknown)
	}
	if got := d.vocabularySuggestions(b, span{}, true); got != "Words in chapters 1–4 (wordfreq): execrated, bos’n, shopkeeping\nUnlisted: ox-hides" {
		t.Fatal(got)
	}
}
