package remote

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/isomorphisms/sms-book-reader/internal/sms"
)

func TestCarrierReadsEveryPartAcrossRetriesAndDetours(t *testing.T) {
	r, server, _ := testService(t)
	defer server.Close()
	var lines []string
	for i := 1; i <= 80; i++ {
		lines = append(lines, fmt.Sprintf("Line %d — stars above the sea.", i))
	}
	const ending = "The final passage."
	raw := []byte("*** START OF THE PROJECT GUTENBERG EBOOK TEST ***\nCHAPTER I. Down the Rabbit-Hole\n\n    " + strings.Join(lines, "\n    ") + "\n\n" + ending + "\n*** END OF THE PROJECT GUTENBERG EBOOK TEST ***\n")
	book := r.Catalog.byID["alice"]
	book.SourceBlob = gitHash(raw)
	if err := atomicWrite(filepath.Join(r.Texts.CacheDir, "books", book.ID+"-"+book.SourceBlob+".txt"), raw); err != nil {
		t.Fatal(err)
	}
	text := func(id, cmd string) string {
		t.Helper()
		out, err := r.Handle(context.Background(), sms.Inbound{From: "reader", ID: id, Body: cmd, CarrierSMS: true})
		if err != nil || len(out) != 1 || out[0].To != "reader" {
			t.Fatalf("%q: %v, %v", cmd, out, err)
		}
		if _, rest := sms.CarrierPage(out[0].Body); rest != "" {
			t.Fatalf("%q produced oversized SMS", cmd)
		}
		return out[0].Body
	}
	whole := strings.Join(lines, "\n")
	if cli := send(t, r, "terminal", "", "read alice"); cli != whole {
		t.Fatal("terminal lost the unsegmented verse")
	}
	first := text("first", "read Alice")
	if first == whole || text("", "00") != first {
		t.Fatal("first carrier part was not repeatable")
	}
	second := text("next", "siguiente")
	if second == first || text("first", "read Alice") != first || text("next", "siguiente") != second {
		t.Fatal("inbound retry changed the page")
	}
	r = &Service{Catalog: r.Catalog, Texts: &Texts{CacheDir: r.Texts.CacheDir, Client: server.Client()}, Store: r.Store}
	for _, other := range []string{"?", "#", "where", "xyzzy"} {
		if text("", other) == "" || text("", "00") != second {
			t.Fatalf("%s consumed the unfinished verse", other)
		}
	}
	text("", "read Infierno")
	if text("", "read Alice") != second || text("", "resume") != second {
		t.Fatal("failed to reopen the partly read verse after a book switch")
	}
	const prompt = "\n[Text 0 for more.]"
	parts := strings.TrimSuffix(first, prompt) + strings.TrimSuffix(second, prompt)
	current := second
	for steps := 0; strings.HasSuffix(current, prompt); steps++ {
		if steps > 10 {
			t.Fatal("stuck on the same page")
		}
		current = text("", "0")
		parts += strings.TrimSuffix(current, prompt)
	}
	if parts != whole || text("", "00") != current || text("", "0") != ending {
		t.Fatal("continuation changed the verse or skipped the next passage")
	}
	if text("", "restart") != first || text("", "next") != second {
		t.Fatal("restart did not return to the first part")
	}
}

func TestCarrierReadingSurvivesLongCitedLookup(t *testing.T) {
	reader, server, _ := testService(t)
	defer server.Close()
	text := func(cmd string) string {
		t.Helper()
		got, err := reader.Handle(context.Background(), sms.Inbound{From: "reader", Body: cmd, CarrierSMS: true})
		if err != nil {
			t.Fatal(err)
		}
		return got[0].Body
	}
	start := text("3")
	// Exercise a long translation/lookup on the actual Spanish edition fixture.
	text("canto I, verses 1-30")
	original := send(t, reader, "reference", "", "3")
	if original != start {
		t.Fatal("unexpected opening")
	}
	send(t, reader, "reference", "", "canto I, verses 1-30")
	full := send(t, reader, "reference", "", "compare")
	page, pending := sms.CarrierPage(full)
	if pending == "" || text("compare") != page {
		t.Fatal("expected a multipart edition comparison")
	}
	if text("help") == page || text("00") != page {
		t.Fatal("help lost the comparison")
	}
	for pending != "" {
		page, pending = sms.CarrierPage(pending)
		if text("0") != page {
			t.Fatal("changed edition mid-comparison")
		}
	}
	if text("resume") != start {
		t.Fatal("reading place lost during comparison")
	}
}
