package remote

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/isomorphisms/sms-book-reader/internal/sms"
)

func TestDeliveredRangesExcludeTheUnsentCarrierSuffix(t *testing.T) {
	r, server, _ := testService(t)
	defer server.Close()
	passage := "The gig was at the jetty " + strings.Repeat("beside a boat ", 160) + "with an oleander."
	raw := []byte("*** START OF THE PROJECT GUTENBERG EBOOK TEST ***\nCHAPTER ONE\n\n" + passage + "\n\nAt sunset.\n*** END OF THE PROJECT GUTENBERG EBOOK TEST ***")
	b := r.Catalog.byID["nostromo"]
	b.SourceBlob = gitHash(raw)
	if err := atomicWrite(filepath.Join(r.Texts.CacheDir, "books", b.ID+"-"+b.SourceBlob+".txt"), raw); err != nil {
		t.Fatal(err)
	}
	carrier := func(id, body string) string {
		t.Helper()
		reply, err := r.Handle(context.Background(), sms.Inbound{From: "reader", Body: body, ID: id, CarrierSMS: true})
		if err != nil {
			t.Fatal(err)
		}
		return reply[0].Body
	}
	first, remaining := sms.CarrierPage(passage)
	if remaining == "" || carrier("open", "Nostromo") != first {
		t.Fatal("fixture must span two carrier replies")
	}
	doc, err := r.Texts.load(context.Background(), b)
	if err != nil {
		t.Fatal(err)
	}
	want := []span{{0, len(passage) - len(remaining)}}
	check := func() {
		t.Helper()
		st, err := r.Store.Load("reader")
		if err != nil {
			t.Fatal(err)
		}
		if got := doc.deliveredPassages(st.Bookmarks[b.ID]); !slices.Equal(got, want) {
			t.Fatalf("returned ranges %v, want %v", got, want)
		}
	}
	check()
	carrier("", "where")
	carrier("", "00")
	if got := carrier("", "oleander?"); !strings.Contains(got, "couldn’t find") {
		t.Fatalf("resolved an unread word: %q", got)
	}
	if got := carrier("", "gig?"); !strings.Contains(got, "boat") {
		t.Fatalf("missed the visible gig: %q", got)
	}
	check()
	r = &Service{Catalog: r.Catalog, Texts: &Texts{CacheDir: r.Store.Dir}, Store: r.Store}
	if got := carrier("next", "go on"); got != remaining {
		t.Fatalf("go on after restart returned %q", got)
	}
	want[0].End = len(passage)
	check()
	if state, err := r.Store.Load("reader"); err != nil || state.Topic != nil {
		t.Fatal("carrier advance left the superseded word topic active", err)
	}
	carrier("open", "Nostromo")
	check()
	carrier("", "go on")
	want = append([]span{{len(passage) + 2, len(passage) + 2 + len("At sunset.")}}, want...)
	check()
	carrier("next", "go on")
	check()
}

func TestDeliveredPreviewStopsAtLastReturnedByte(t *testing.T) {
	r, server, _ := testService(t)
	defer server.Close()
	carrierID := func(id, body string) string {
		t.Helper()
		out, err := r.Handle(context.Background(), sms.Inbound{From: "preview", ID: id, Body: body, CarrierSMS: true})
		if err != nil {
			t.Fatal(err)
		}
		return out[0].Body
	}
	carrier := func(body string) string { return carrierID("", body) }
	carrier("Infierno")
	const request = "canto I, verses 1-30"
	send(t, r, "full", "", "Infierno")
	full := send(t, r, "full", "", request)
	first, remaining := sms.CarrierPage(full)
	if remaining == "" || carrier(request) != first {
		t.Fatal("expected a cited preview spanning more than one SMS")
	}
	d, err := r.Texts.load(context.Background(), r.Catalog.byID["infierno"])
	if err != nil {
		t.Fatal(err)
	}
	ranges := func() (bookmark, []span) {
		t.Helper()
		st, err := r.Store.Load("preview")
		if err != nil {
			t.Fatal(err)
		}
		mark := st.Bookmarks["infierno"]
		return mark, d.deliveredPassages(mark)
	}
	mark, pages := ranges()
	if mark.Preview == nil || len(pages) == 0 {
		t.Fatal("missing returned citation")
	}
	end := mark.Preview.End - len(remaining)
	_, text, found := strings.Cut(first, "\n\n")
	if pages[0] != (span{mark.Preview.Start, end}) || !found ||
		d.body[pages[0].Start:pages[0].End] != strings.TrimSuffix(text, "\n[Text 0 for more.]") {
		t.Fatalf("preview includes heading or unread suffix: %v", pages)
	}
	carrier("compare")
	carrier("0") // a parallel version, not a new delivery of the primary edition
	_, after := ranges()
	if !slices.Equal(pages, after) {
		t.Fatalf("comparison changed primary-edition history: %v -> %v", pages, after)
	}
	send(t, r, "reference", "", "Infierno")
	next := send(t, r, "reference", "", "go on")
	third := send(t, r, "reference", "", "go on")
	for _, question := range []string{"obscura?", "words here"} {
		carrier("restart")
		citation := carrierID("citation-"+question, request)
		reply := carrierID("question-"+question, question)
		if carrierID("citation-"+question, request) != citation || carrier("go on") != next {
			t.Fatalf("old citation retry after %q consumed the saved reading place", question)
		}
		if carrierID("question-"+question, question) != reply || carrier("go on") != third {
			t.Fatalf("late retry of %q changed the next reading turn", question)
		}
	}
}

func TestLegacyCarrierAndBoundedDeliveryHistory(t *testing.T) {
	d := &document{body: "one two three", units: []unit{{span: span{0, 13}}}}
	m := bookmark{Source: "old", Page: span{0, 13}, Trail: []span{{4, 7}}, Ahead: []span{{8, 13}}}
	m.Carrier = &carrierPart{Book: "book", Source: "old", Passage: m.Page, Displayed: "one", Remaining: " two three"}
	d.recoverDeliveries(&Book{ID: "book"}, &m)
	if got := d.deliveredPassages(m); !slices.Equal(got, []span{{0, 3}}) {
		t.Fatalf("legacy migration recovered unread bytes: %v", got)
	}
	for i := 0; i <= historyLimit; i++ {
		m.remember(span{i, i + 1})
	}
	if len(m.Delivered) != historyLimit || m.Delivered[0] != (span{historyLimit, historyLimit + 1}) || slices.Contains(m.Delivered, span{0, 1}) {
		t.Fatalf("unbounded or incorrectly ordered delivery history: %v", m.Delivered)
	}
}
