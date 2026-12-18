package remote

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// Text checksums cannot detect a chapter attributed to the wrong part or a
// missing annotation. Check these against the structure of the pinned books.
func checkEditionLocations(t *testing.T, book *Book, doc *document) {
	t.Helper()
	switch book.ID {
	case "nostromo":
		var got, want []string
		for _, u := range doc.units {
			if len(got) == 0 || got[len(got)-1] != u.section {
				got = append(got, u.section)
			}
			if text := doc.body[u.Start:u.End]; strings.Trim(text, " .“”") == "" || strings.HasSuffix(text, "Sta.") {
				t.Fatalf("broken sentence in %s: %q", u.section, text)
			}
		}
		chapters := strings.Fields("ONE TWO THREE FOUR FIVE SIX SEVEN EIGHT NINE TEN ELEVEN TWELVE THIRTEEN")
		chaptersPerPart := []int{8, 8, 13}
		for i, part := range []string{"FIRST", "SECOND", "THIRD"} {
			for j, chapter := range chapters[:chaptersPerPart[i]] {
				section := "PART " + part + " / CHAPTER " + chapter
				want = append(want, section)
				address, ok := nostromoSection(fmt.Sprintf("%d %d", i+1, j+1))
				page, found := doc.chapterOpening(address)
				if !ok || !found || doc.onPage(page)[0].section != section {
					t.Fatalf("cannot open %s", section)
				}
			}
		}
		if !slices.Equal(got, want) {
			t.Fatalf("unexpected chapter sequence %v", got)
		}
	case "infierno":
		for canto := 1; canto <= 34; canto++ {
			page, ok := doc.lookupCanto(fmt.Sprintf("canto %d", canto))
			if !ok || doc.onPage(page)[0].section != fmt.Sprintf("Canto %d", canto) {
				t.Fatalf("cannot open canto %d", canto)
			}
		}
		if len(doc.footnotes) != 45 {
			t.Fatalf("got %d Aranda notes, want 45", len(doc.footnotes))
		}
		for n := 1; n <= 45; n++ {
			id := fmt.Sprint(n)
			marker := "[" + id + "]"
			if doc.footnotes[id] == "" || strings.Count(doc.body, marker) != 1 {
				t.Fatalf("Aranda note %s missing or ambiguous", id)
			}
			passage := doc.units[doc.unitIndex(strings.Index(doc.body, marker))].span
			if note, ok := doc.notes(book, passage, id); !ok || note != marker+" "+doc.footnotes[id] {
				t.Fatalf("cannot read Aranda note %s at its marker", id)
			}
		}
	case "inferno-longfellow":
		checkLongfellowVerses(t, doc)
	}
}

func TestNostromoChapterNumbersRestartWithEachPart(t *testing.T) {
	raw := strings.Join([]string{
		"*** START OF THIS PROJECT GUTENBERG EBOOK NOSTROMO ***",
		"PART THIRD   THE LIGHTHOUSE", // final entry in the contents
		"NOSTROMO", "PART FIRST THE SILVER OF THE MINE", "CHAPTER ONE",
		"In the time of Spanish rule.", "CHAPTER TWO", "More silver.",
		"PART SECOND THE ISABELS", "CHAPTER ONE", "Through good and evil report.",
		"PART THIRD THE LIGHTHOUSE", "CHAPTER ONE", "Directly the cargo boat had slipped away.",
		"*** END OF THIS PROJECT GUTENBERG EBOOK NOSTROMO ***",
	}, "\r\n\r\n")
	book := &Book{ID: "nostromo", Title: "Nostromo", StartAfter: "CHAPTER ONE"}
	doc, err := parseDocument([]byte(raw), book)
	if err != nil {
		t.Fatal(err)
	}
	var end int
	for _, want := range []struct {
		section string
		prose   string
		legacy  int
	}{
		{"PART FIRST / CHAPTER ONE", "In the time of Spanish rule.", 0},
		{"PART FIRST / CHAPTER TWO", "More silver.", 2},
		{"PART SECOND / CHAPTER ONE", "Through good and evil report.", 5},
		{"PART THIRD / CHAPTER ONE", "Directly the cargo boat had slipped away.", 8},
	} {
		page, ok := doc.next(end, long)
		if !ok || doc.body[page.Start:page.End] != want.prose {
			t.Fatalf("wrong text for %s: %+v", want.section, page)
		}
		if got := doc.reference(book, page); got != "Nostromo / "+want.section {
			t.Fatalf("location %q, want %q", got, want.section)
		}
		if old, ok := doc.oldPage(want.legacy); !ok || old != page {
			t.Fatalf("legacy position %d no longer reaches %s", want.legacy, want.section)
		}
		end = page.End
	}
}

func TestShortProseKeepsNamesDialogueAndNoteMarkers(t *testing.T) {
	for _, pair := range [][2]string{
		{"He wrote from Sta. Marta.", "Then they left."},
		{"“Mr. Holroyd’s sense of religion,” Mrs. Gould pursued.", "More."},
		{"“Mr. Decoud--Mr. Scarfe.”", "More."},
		{"“Why made?” inquired Giorgio, gravely.", "“Does she not want to?”"},
		{"Everything was at stake. . . .", "No!"},
		{"To save this town and . . . everybody.", "More."},
		{"El Cardenal.[10]", "En cuanto a los demás, me callo."},
		{"--¿Estás ya aquí derecho, Bonifacio?[21]", "Me engañó."},
		{"La ciudad de Baco,[24] Manto anduvo lejos.", "Después volvió."},
	} {
		text := strings.Join(pair[:], " ")
		units := literaryUnits(text, 0, false)
		if len(units) != 2 || text[units[0].Start:units[0].End] != pair[0] || text[units[1].Start:units[1].End] != pair[1] {
			t.Errorf("want %q as separate turns, got %+v", pair, units)
		}
	}
}
