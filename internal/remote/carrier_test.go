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
	if text("", "B") != first || text("", "0") != second {
		t.Fatal("back/forward after restart lost the displayed SMS")
	}
	if where := text("", "where"); !strings.Contains(where, strings.Join(strings.Fields(second)[:5], " ")) {
		t.Fatalf("WHERE described the start of the whole verse: %s", where)
	}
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
	if text("", "B") != current || text("", "0") != ending {
		t.Fatal("back should return to the last visible part of the verse")
	}
	// Reopening a wide saved SMS under a narrower budget must finish that SMS
	// before visiting the next passage on the forward stack.
	text("", "1 SMS")
	var reread strings.Builder
	for part := text("", "B"); ; part = text("", "0") {
		if sms.SegmentCount(part) != 1 || reread.Len() > len(current) {
			t.Fatalf("bad subdivision: %q", part)
		}
		piece, more := strings.CutSuffix(part, sms.MorePrompt)
		reread.WriteString(piece)
		if !more {
			break
		}
	}
	if reread.String() != current || text("", "0") != ending {
		t.Fatalf("resized back/forward skipped reading text: %q", reread.String())
	}
	text("", "normal")
	if text("", "restart") != first || text("", "next") != second {
		t.Fatal("restart did not return to the first part")
	}
}

func carrierTurns(t *testing.T, reader *Service) func(string) string {
	t.Helper()
	return func(cmd string) string {
		t.Helper()
		got, err := reader.Handle(context.Background(), sms.Inbound{From: "reader", Body: cmd, CarrierSMS: true})
		if err != nil || len(got) != 1 {
			t.Fatalf("turn %q: %v %v", cmd, got, err)
		}
		return got[0].Body
	}
}

func TestCarrierReadingSurvivesLongCitedLookup(t *testing.T) {
	reader, server, _ := testService(t)
	defer server.Close()
	text := carrierTurns(t, reader)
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
	text("canto I, verses 1-30")
	text("compare")
	text("1 SMS")
	firstSmall, rest := sms.SingleSegmentPage(full)
	if text("00") != firstSmall {
		t.Fatal("could not reopen an interrupted comparison at the new budget")
	}
	text("normal")
	if next, _ := sms.CarrierPage(rest); text("0") != next {
		t.Fatal("resizing a comparison moved the first unread byte")
	}
	text("playa?")
	if !strings.HasPrefix(text("0"), "¡Ah! Cuán penoso") {
		t.Fatal("a superseded comparison displaced the next reading")
	}
}

func TestCarrierMigratesLegacyReadingAtEarlierSplit(t *testing.T) {
	reader, server, _ := testService(t)
	defer server.Close()
	send(t, reader, "reader", "", "3")
	full := send(t, reader, "reader", "", "read from canto I, verses 1-30")
	state, err := reader.Store.Load("reader")
	if err != nil {
		t.Fatal(err)
	}
	mark := state.Bookmarks["infierno"]
	split := strings.Index(full, " Pero al llegar")
	if split <= 0 {
		t.Fatal(full)
	}
	shown := full[:split] + sms.MorePrompt
	mark.Carrier = &carrierPart{Book: "infierno", Source: mark.Source, Passage: mark.Page, Displayed: shown, Remaining: full[split:]}
	state.Bookmarks["infierno"] = mark
	if err := reader.Store.Save("reader", state); err != nil {
		t.Fatal(err)
	}
	text := carrierTurns(t, reader)
	if text("00") != shown {
		t.Fatal("migration rewrapped the previously displayed text")
	}
	next, _ := sms.CarrierPage(full[split:])
	if text("0") != next {
		t.Fatal("migration changed the first unread word")
	}
	text("canto I, verses 1-3")
	if text("B") != next || text("B") != shown || text("0") != next {
		t.Fatal("returning from a lookup failed to restore the exact saved SMS")
	}
	if st, err := reader.Store.Load("reader"); err != nil || st.Bookmarks["infierno"].Carrier != nil {
		t.Fatal("legacy carrier text was not replaced by offsets", err)
	}
}

func TestCarrierNarrowedHistoryAfterLookupKeepsEveryByte(t *testing.T) {
	reader, server, _ := testService(t)
	defer server.Close()
	text := carrierTurns(t, reader)
	const request = "read from canto I, verses 1-30"
	send(t, reader, "reference", "", "3")
	want := send(t, reader, "reference", "", request)
	text("3")
	wide := text(request)
	if !strings.HasSuffix(wide, sms.MorePrompt) {
		t.Fatal("the original reading needs to span multiple replies")
	}
	text("0")
	text("1 SMS")
	first := text("B")
	if sms.SegmentCount(first) != 1 || !strings.HasSuffix(first, sms.MorePrompt) {
		t.Fatalf("a saved wide page was not subdivided: %q", first)
	}
	text("canto I, verses 1-3")
	text("compare")
	if text("B") != first {
		t.Fatal("lost the resized page after a detour")
	}
	second := text("0")
	if text("B") != first || text("0") != second {
		t.Fatal("lost the resized history")
	}
	var got strings.Builder
	got.WriteString(strings.TrimSuffix(first, sms.MorePrompt))
	for part := second; ; part = text("0") {
		if sms.SegmentCount(part) != 1 || got.Len() > len(want) {
			t.Fatalf("bad single SMS while retracing the passage: %q", part)
		}
		piece, more := strings.CutSuffix(part, sms.MorePrompt)
		got.WriteString(piece)
		if !more {
			break
		}
	}
	if got.String() != want {
		t.Fatalf("lost or duplicated source bytes after mode change: %q", got.String())
	}
	text("NORMAL")
	if text("0") != send(t, reader, "reference", "", "0") {
		t.Fatal("return to normal continued in the wrong place")
	}
}

func TestCarrierFinishesPromisedLinesBeforeRepeatingAJump(t *testing.T) {
	reader, server, _ := testService(t)
	defer server.Close()
	text := carrierTurns(t, reader)
	text("1 SMS")
	text("4")
	first := text("read from canto I, verses 1-6")
	jump := text("4 2")
	if !strings.HasSuffix(first, sms.MorePrompt) || !strings.HasPrefix(jump, "Day was departing") || text("B") != first {
		t.Fatal("expected an interrupted two-tercet selection")
	}
	if next := text("0"); !strings.Contains(next, "Ah me! how hard") {
		t.Fatalf("0 skipped the promised second tercet: %q", next)
	}
	if text("0") != jump {
		t.Fatal("finishing the selection lost the saved jump")
	}
}
