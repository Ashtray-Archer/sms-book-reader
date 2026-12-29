package remote

import (
	"path/filepath"
	"strings"
	"testing"
)

// The carriage and concert examples are counterfactual controls, not Conrad.
func wordUseService(t *testing.T, paragraphs ...string) *Service {
	t.Helper()
	return wordUseServiceForBook(t, "uses", "Uses", paragraphs...)
}

func wordUseServiceForBook(t *testing.T, id, title string, paragraphs ...string) *Service {
	t.Helper()
	raw := []byte("*** START OF THIS PROJECT GUTENBERG EBOOK USES ***\n\nCHAPTER ONE\n\n" +
		strings.Join(paragraphs, "\n\n") + "\n\n*** END OF THIS PROJECT GUTENBERG EBOOK USES ***")
	book := Book{ID: id, Title: title, StartAfter: "CHAPTER ONE", SourceBlob: gitHash(raw)}
	dir := t.TempDir()
	if err := atomicWrite(filepath.Join(dir, "books", id+"-"+book.SourceBlob+".txt"), raw); err != nil {
		t.Fatal(err)
	}
	return &Service{Catalog: &Catalog{Books: []Book{book}, byID: map[string]*Book{id: &book}}, Texts: &Texts{CacheDir: dir}, Store: Store{Dir: dir}}
}

func TestWordUseChoiceAndHistoricalFollowup(t *testing.T) {
	r := wordUseService(t, "The gig lay at the jetty.", "The band played a gig.", "She took the reins of her gig.", "They waited.", "The rain stopped.")
	say := func(body string) string { return send(t, r, "ada", "", body) }
	say("read Uses")
	send(t, r, "ben", "", "read Uses")
	for range 3 {
		say("next")
	}
	place := say("where")
	choices := say("gig?")
	for _, snippet := range []string{"Reply with its letter", "reins", "band", "jetty"} {
		if !strings.Contains(choices, snippet) {
			t.Fatal(choices)
		}
	}
	ben := send(t, r, "ben", "", "gig?")
	if !strings.Contains(ben, "boat") || strings.Contains(ben, "band") {
		t.Fatal(ben)
	}
	r = &Service{Catalog: r.Catalog, Texts: &Texts{CacheDir: r.Store.Dir}, Store: r.Store}
	if got := say("z"); !strings.Contains(got, "boat") || !strings.Contains(got, "Wiktionary") {
		t.Fatal(got)
	}
	if got := say("does he use it again?"); !strings.Contains(got, "band") || !strings.Contains(got, "reins") {
		t.Fatalf("forward search lost the selected historical anchor: %q", got)
	}
	if got := say("where"); got != place {
		t.Fatal(got)
	}
	say("gig?")
	if got := say("y"); !strings.Contains(got, "musician") {
		t.Fatal(got)
	}
	say("gig?")
	if got := say("x"); !strings.Contains(got, "carriage") {
		t.Fatal(got)
	}
	if got := say("go on"); got != "The rain stopped." {
		t.Fatal(got)
	}
}

func TestHistoricalExactSpellingWinsOverNewerFold(t *testing.T) {
	r := wordUseService(t, "Escribió si en la carta.", "Recibió un sí.", "Dijo que sí en el café.", "Los árboles eran altos.")
	say := func(body string) string { return send(t, r, "reader", "", body) }
	say("read Uses")
	say("next")
	say("next")
	say("next")
	if got := say("si?"); !strings.Contains(got, "«si» en la carta") || strings.Contains(got, "«sí»") {
		t.Fatal(got)
	}
	if got := say("cafe?"); !strings.Contains(got, "«café»") || !strings.Contains(got, "No sourced gloss") {
		t.Fatal(got)
	}
}

func TestUnsupportedGigSenseDoesNotDefaultToBoat(t *testing.T) {
	for _, example := range []string{"I remembered that gig.", "The band saw a boat near the gig."} {
		if answer, _ := readingSense("gig", example); answer != "" {
			t.Fatal(example, answer)
		}
	}
}

func TestHistoricalOriginCannotSupplyAnUndeliveredAntecedent(t *testing.T) {
	r := wordUseService(t, "The gig lay at the jetty.", "The boat waited.", "A band's gig was tomorrow.")
	say := func(body string) string { return send(t, r, "reader", "", body) }
	say("read Uses")
	say("next")
	say("gig?")
	st, err := r.Store.Load("reader")
	if err != nil {
		t.Fatal(err)
	}
	if st.Topic == nil || st.Topic.Origin == nil {
		t.Fatal("missing historical origin")
	}
	st.Topic.Origin.End = len("The gig lay at the jetty.\n\nThe boat waited.\n\nA band's gig was tomorrow.")
	if err := r.Store.Save("reader", st); err != nil {
		t.Fatal(err)
	}
	if got := say("does he use it again?"); !strings.Contains(got, "Which word") {
		t.Fatalf("stale origin supplied an antecedent: %q", got)
	}
}

func TestArandaDoesNotBorrowTheEnglishSense(t *testing.T) {
	const sentence = "Note el contraste entre voz y voice."
	if gloss, _ := readingSense("note", sentence); gloss == "" {
		t.Fatal("missing English-language control")
	}
	d := &document{body: sentence, units: []unit{{span: span{0, len(sentence)}}}}
	use := wordUse{Passage: span{0, len(sentence)}, Hit: span{0, 4}}
	b := &Book{Format: "aranda-infierno"}
	if got := d.useAnswer(b, use, "Note"); got != "" {
		t.Fatal(got)
	}
}

func TestNostromoHeadwordsFindOnlyDeliveredInflections(t *testing.T) {
	for singular, plural := range nostromoPlurals {
		body := "The " + singular + " returned. The " + plural + " stayed."
		split := strings.Index(body, ". ") + 1
		older, newer := span{0, split}, span{split + 1, len(body)}
		d := &document{body: body, units: []unit{{span: older}, {span: newer}}}
		b := &Book{ID: "nostromo"}
		matches := d.recentUses(b, []span{newer}, singular)
		if len(matches) != 1 || body[matches[0].Hit.Start:matches[0].Hit.End] != plural {
			t.Fatalf("%s did not identify the delivered %s: %v", singular, plural, matches)
		}
		if hits := d.recentUses(b, []span{newer, older}, singular); len(hits) != 1 || hits[0].Passage != older {
			t.Fatalf("newer inflection outweighed exact spelling %s: %v", singular, hits)
		}
		if hits := d.recentUses(b, nil, singular); len(hits) != 0 {
			t.Fatalf("unseen inflection supplied %s: %v", singular, hits)
		}
		if hits := d.recentUses(&Book{ID: "other"}, []span{newer}, singular); len(hits) != 0 {
			t.Fatalf("Nostromo correspondence leaked into another book: %v", hits)
		}
	}
}

// Third use in chapter two of the pinned GITenberg edition, after the rescue.
func TestGigAfterTheFirstPortOfCall(t *testing.T) {
	const passage = "Captain Mitchell, after directing the commander of the Minerva to land “these gentlemen” in the first port of call outside Costaguana, went back in his gig to see what could be done for the protection of the Company’s property."
	if gloss, _ := readingSense("gig", passage); !strings.Contains(gloss, "boat") {
		t.Fatal(gloss)
	}
}
