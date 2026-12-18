package remote

import (
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/isomorphisms/sms-book-reader/internal/sms"
)

func TestWhereUsesSourceWordsDespitePaceAndSplitWords(t *testing.T) {
	first, second := "¡Ah! Es él[1].", "Two ox-hides aren't three."
	whole := first + "\n\n" + second
	start := len(first) + 2
	doc := &document{
		body: whole, footnotes: map[string]string{"1": "a note"},
		units: []unit{
			{span: span{0, len(first)}},
			{span: span{start, len(whole)}},
		},
	}
	atHyphen := start + len("Two ox")
	var readers sync.WaitGroup
	for location, want := range map[span]string{
		{0, len(first)}:                          "Words 1-3 of 7",
		{0, len(whole)}:                          "Words 1-7 of 7",
		{len(first), len(whole)}:                 "Words 4-7 of 7",
		{start, atHyphen}:                        "Words 4-5 of 7",
		{atHyphen, len(whole)}:                   "Words 5-7 of 7",
		{start + len("Two "), atHyphen}:          "Word 5 of 7",
		{len(whole) - len("three."), len(whole)}: "Word 7 of 7",
	} {
		readers.Add(1)
		go func() {
			defer readers.Done()
			if got := strings.TrimSpace(doc.wordPosition(location)); got != want {
				t.Errorf("position of %q = %q, want %q", whole[location.Start:location.End], got, want)
			}
		}()
	}
	readers.Wait()
}

func TestWhereKeepsTheVisibleSMSAndBook(t *testing.T) {
	reader, server, _ := testService(t)
	defer server.Close()
	say := func(body string) string {
		t.Helper()
		out, err := reader.Handle(context.Background(), sms.Inbound{From: "reader", Body: body, CarrierSMS: true})
		if err != nil || len(out) != 1 || sms.SegmentCount(out[0].Body) != 1 {
			t.Fatalf("%s gave %v, %v", body, out, err)
		}
		return out[0].Body
	}
	say("1 SMS")
	first := say("1")
	firstPlace := say("where")
	if !strings.Contains(firstPlace, "PART FIRST / CHAPTER ONE") ||
		!strings.Contains(firstPlace, "Words 1-") || say("00") != first {
		t.Fatal(firstPlace)
	}
	second := say("0")
	secondPlace := say("where")
	if secondPlace == firstPlace || say("00") != second {
		t.Fatalf("second page lost its position: %q", secondPlace)
	}
	say("3")
	if got := say("where"); !strings.Contains(got, "Canto 1") || !strings.Contains(got, "Words 1-") {
		t.Fatal(got)
	}
	say("4")
	if got := say("where"); !strings.Contains(got, "vv. 1-3") || !strings.Contains(got, "Words 1-") {
		t.Fatal(got)
	}
	server.Close()
	reader = &Service{Catalog: reader.Catalog, Texts: &Texts{CacheDir: reader.Store.Dir}, Store: reader.Store}
	if say("1") != second || say("where") != secondPlace || say("b") != first || say("where") != firstPlace {
		t.Fatal("book change, reopen or Back changed the source coordinates")
	}
}

func TestVocabularyStaysWithItsBookAndSpelling(t *testing.T) {
	whole := "Galleons, ox-hides. Si, piélago."
	p := span{0, len(whole)}
	doc := &document{body: whole, units: []unit{{span: p}}}
	if _, ok := doc.notes(&Book{ID: "other"}, p, "galleons"); ok {
		t.Fatal("a different book borrowed Conrad's galleon note")
	}
	if answer, ok := doc.notes(&Book{ID: "nostromo"}, p, "galleons"); !ok || !strings.Contains(answer, "Conrad") {
		t.Fatal(answer)
	}
	for term, want := range map[string]string{"si": "Si", "sí": "", "pielago": "piélago", "ox'hides": ""} {
		if got := doc.shownSpelling(p, term); got != want {
			t.Fatalf("%q bound to %q, want %q", term, got, want)
		}
	}
}

func TestSplitSpanishPageGivesUsableAlignmentLookup(t *testing.T) {
	reader, server, _ := testService(t)
	defer server.Close()
	say := func(body string) string {
		t.Helper()
		return send(t, reader, "study", "", body)
	}
	say("1 SMS")
	say("3")
	saved := say("0")
	if !strings.HasSuffix(saved, sms.MorePrompt) {
		t.Fatal(saved)
	}
	if hint := say("IT"); !strings.Contains(hint, "CANTO 1 VV. 4-9, then IT") ||
		sms.SegmentCount(hint) != 1 || say("00") != saved {
		t.Fatal(hint)
	}
	say("CANTO 1 VV. 4-9")
	if got := say("IT"); !strings.HasPrefix(got, "Ahi quanto a dir") || say("B") != saved {
		t.Fatalf("lookup lost the aligned Italian or moved the bookmark: %q", got)
	}
	say("read from canto 1 vv. 22-24")
	for _, command := range []string{"OTRA", "COMPARE"} {
		if hint := say(command); !strings.Contains(hint, "CANTO 1 VV. 19-27, then "+command) {
			t.Fatal("the complete Spanish sentence should include both alignments", hint)
		}
	}
}
