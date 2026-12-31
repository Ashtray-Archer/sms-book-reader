package remote

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/isomorphisms/sms-book-reader/internal/sms"
)

const (
	shoreOpening = "Elías vio la playa."
	shoreFirst   = "Había una PLAYA al norte."
	shoreBridge  = "Tras el puente había una playa, y junto al faro, otra playa, con una tercera playa al sur."
	shoreNext    = "Las barcas volvieron al puerto."
	accentedYes  = "En el puerto dieron el SÍ."
	shoreLast    = "Se oía la lluvia sobre otra playa."
)

// Each paragraph is a single turn, so the expected SMS replies can be checked
// against the text independently of the search and pagination implementations.
func shoreService(t *testing.T) *Service {
	t.Helper()
	text := strings.Join([]string{
		"*** START OF THIS PROJECT GUTENBERG EBOOK SHORE ***", "CHAPTER ONE",
		shoreOpening, "Fue un viaje por el playazo.", shoreFirst, shoreBridge, shoreNext,
		"Volverán si llueve.", accentedYes, "Pasaron otra playa por la mañana.",
		"Enfrente brillaba una playa de arena roja.", "Solo la última playa estaba vacía.", shoreLast,
		"El barco zarpó al anochecer.",
		"*** END OF THIS PROJECT GUTENBERG EBOOK SHORE ***",
	}, "\n\n")
	book := Book{ID: "shore", Title: "Shore", SourceBlob: gitHash([]byte(text)), StartAfter: "CHAPTER ONE"}
	dir := t.TempDir()
	path := filepath.Join(dir, "books", book.ID+"-"+book.SourceBlob+".txt")
	if err := atomicWrite(path, []byte(text)); err != nil {
		t.Fatal(err)
	}
	return &Service{Catalog: &Catalog{Books: []Book{book}, byID: map[string]*Book{book.ID: &book}}, Texts: &Texts{CacheDir: dir}, Store: Store{Dir: dir}}
}

func TestContextSearchCannotRelocateIntoAChangedEdition(t *testing.T) {
	r := shoreService(t)
	send(t, r, "ada", "", "read Shore")
	send(t, r, "ada", "", "does playa occur again?")
	before, err := r.Store.Load("ada")
	if err != nil {
		t.Fatal(err)
	}
	book := r.Catalog.byID["shore"]
	cachePath := func(blob string) string { return filepath.Join(r.Store.Dir, "books", "shore-"+blob+".txt") }
	raw, err := os.ReadFile(cachePath(book.SourceBlob))
	if err != nil {
		t.Fatal(err)
	}
	// The replacement is exactly as long as the first match. Checking that
	// the old byte offsets still fall inside a sentence cannot detect this.
	newText := []byte(strings.Replace(string(raw), "PLAYA", "BARCA", 1))
	book.SourceBlob = gitHash(newText)
	if err := atomicWrite(cachePath(book.SourceBlob), newText); err != nil {
		t.Fatal(err)
	}
	out, err := r.Handle(context.Background(), sms.Inbound{From: "ada", Body: "read from 1"})
	if err == nil && len(out) == 1 && strings.Contains(out[0].Body, "BARCA al norte") {
		t.Fatalf("issued result relocated into a different edition: %v", out)
	}
	after, err := r.Store.Load("ada")
	if err != nil {
		t.Fatal(err)
	}
	if before.Bookmarks["shore"].Page != after.Bookmarks["shore"].Page || before.Bookmarks["shore"].Source != after.Bookmarks["shore"].Source {
		t.Fatalf("choosing an expired edition changed the saved place")
	}
}

func TestContextSearchConversation(t *testing.T) {
	r := shoreService(t)
	say := func(id, body string) string { return send(t, r, "reader", id, body) }
	if got := say("", "read Shore"); got != shoreOpening {
		t.Fatal(got)
	}
	say("", "playa?")
	place := say("", "where")
	const query = "Does he use it again?"
	results := say("find", query)
	lower := strings.ToLower(results)
	if !strings.Contains(lower, "playa") || !strings.Contains(results, "1.") || !strings.Contains(results, "2.") || !strings.Contains(results, "3.") || strings.Contains(results, "4.") {
		t.Fatalf("expected three numbered occurrences, got %q", results)
	}
	for _, quote := range []string{"«PLAYA»", "una «playa», y junto", "faro, otra «playa»"} {
		if !strings.Contains(results, quote) {
			t.Fatalf("missing exact occurrence %q in %q", quote, results)
		}
	}
	if got := say("", "read from 9"); !strings.Contains(got, "3") || say("", "where") != place {
		t.Fatalf("out-of-range answer %q, bookmark %q", got, say("", "where"))
	}
	// Re-open from disk without a source server. The gateway retries the
	// query before the sender chooses one of its original numbered results.
	r = &Service{Catalog: r.Catalog, Texts: &Texts{CacheDir: r.Store.Dir}, Store: r.Store}
	if got := say("find", query); got != results {
		t.Fatal(got)
	}
	const choose = "read from the second one"
	if got := say("jump", choose); got != shoreBridge {
		t.Fatalf("selected %q, want %q", got, shoreBridge)
	}
	if got := say("", "next?"); got != shoreNext {
		t.Fatalf("next after selected passage = %q", got)
	}
	if got := say("jump", choose); got != shoreBridge || say("", "00") != shoreNext {
		t.Fatalf("retry moved the bookmark: %q", got)
	}
	if got := say("", "back"); got != shoreBridge {
		t.Fatal(got)
	}
	if got := say("", "back"); got != shoreOpening {
		t.Fatalf("undo of relocation = %q", got)
	}
	// Occurrences in one sentence have distinct numbers and lead to the
	// same complete sentence. The similar word “playazo” consumes none.
	say("", "does playa occur again?")
	if got := say("", "read from 3"); got != shoreBridge {
		t.Fatalf("third occurrence = %q", got)
	}
	say("", "back")
	say("", "does playa occur again?")
	if got := say("", "read from 1"); got != shoreFirst {
		t.Fatalf("first occurrence = %q", got)
	}
}

func TestContextSearchKeepsAccentsAndReplacesChoices(t *testing.T) {
	r := shoreService(t)
	say := func(body string) string { return send(t, r, "reader", "", body) }
	say("read Shore")
	say("does playa occur again?")
	say("does sí occur again?")
	if got := say("read from 1"); got != accentedYes {
		t.Fatalf("sí matched the wrong passage: %q", got)
	}
	say("back")
	say("does playa occur again?")
	say("does indigo occur again?")
	say("read from 1")
	if got := say("00"); got != shoreOpening {
		t.Fatalf("empty search reused old results: %q", got)
	}
}

func TestContextSearchPagesPastAMatchInTheSameSentence(t *testing.T) {
	r := shoreService(t)
	say := func(id, body string) string { return send(t, r, "reader", id, body) }
	say("", "read Shore")
	place := say("", "where")
	const query = "does playa occur again?"
	first := say("search", query)
	if !strings.Contains(first, "«PLAYA» al norte") || !strings.Contains(first, "faro, otra «playa»") {
		t.Fatal(first)
	}
	r = &Service{Catalog: r.Catalog, Texts: &Texts{CacheDir: r.Store.Dir}, Store: r.Store}
	second := say("batch2", "more matches")
	if !strings.Contains(second, "tercera «playa» al sur") || !strings.Contains(second, "«playa» por la mañana") || !strings.Contains(second, "«playa» de arena roja") {
		t.Fatalf("second batch skipped or repeated an occurrence at a sentence boundary: %q", second)
	}
	if replay := say("batch2", "more matches"); replay != second {
		t.Fatalf("replayed delivery skipped a batch: %q", replay)
	}
	last := say("", "más resultados")
	if !strings.Contains(last, "última «playa»") || !strings.Contains(last, "otra «playa»") || strings.Contains(last, "3.") {
		t.Fatalf("last batch = %q", last)
	}
	r = &Service{Catalog: r.Catalog, Texts: &Texts{CacheDir: r.Store.Dir}, Store: r.Store}
	exhausted := say("", "more matches")
	if exhausted == last || strings.Contains(exhausted, "1.") || say("", "where") != place {
		t.Fatalf("paging past the end should keep the reading place and report exhaustion: %q", exhausted)
	}
	if old := say("search", query); old != first {
		t.Fatalf("expected original receipt: %q", old)
	}
	if got := say("", "read from 2"); got != shoreLast {
		t.Fatalf("selection restored an older batch or lost the final choices: %q", got)
	}
	if got := say("", "more"); got != "El barco zarpó al anochecer." {
		t.Fatalf("bare ‘more’ failed to continue after the selected result: %q", got)
	}
}

func TestContextSearchStartsAfterDisplayedDanteVerses(t *testing.T) {
	r, src, _ := testService(t)
	defer src.Close()
	say := func(body string) string { return send(t, r, "ada", "", body) }
	opening := say("read Infierno")
	before, err := r.Store.Load("ada")
	if err != nil {
		t.Fatal(err)
	}
	look := say("canto I, vv. 22–27")
	if !strings.Contains(look, "al llegar a la playa") || strings.Contains(look, "solitaria playa") {
		t.Fatal(look)
	}
	say("playa?")
	results := say("does he use it again?")
	if !strings.Contains(results, "1.") || strings.Contains(results, "2.") {
		t.Fatalf("expected the one later occurrence: %q", results)
	}
	after, err := r.Store.Load("ada")
	if err != nil {
		t.Fatal(err)
	}
	old, current := before.Bookmarks["infierno"], after.Bookmarks["infierno"]
	if current.Page != old.Page || !reflect.DeepEqual(current.Trail, old.Trail) || !reflect.DeepEqual(current.Ahead, old.Ahead) || say("00") != strings.SplitN(look, "\n\n", 2)[1] {
		t.Fatal("word question or search changed the bookmark, navigation history or cited passage")
	}
	chosen := say("read from 1")
	if !strings.Contains(chosen, "solitaria playa") || say("back") != opening {
		t.Fatalf("selection from the preview or undo lost the book position: %q", chosen)
	}
	// Backtracking to an early citation can produce search results *before*
	// the bookmark. Undo must restore the later reading position exactly.
	if got := say("next"); got != chosen {
		t.Fatalf("replaying the jump = %q", got)
	}
	later := say("next")
	say("canto I, vv. 1–3")
	say("does playa occur again?")
	if got := say("read from 1"); !strings.Contains(got, "al llegar a la playa") || say("back") != later {
		t.Fatalf("undo after jumping backwards lost %q: %q", later, got)
	}
}

func TestContextSearchChoiceExpiresAcrossReadersAndTurns(t *testing.T) {
	r, src, _ := testService(t)
	defer src.Close()
	say := func(from, body string) string { return send(t, r, from, "", body) }
	opening := say("ada", "read Infierno")
	const query = "does playa occur again?"
	results := send(t, r, "ada", "lookup", query)
	say("ben", "read Infierno")
	say("ben", "read from 2")
	if got := say("ben", "00"); got != opening {
		t.Fatalf("another sender selected Ada's result: %q", got)
	}
	second := say("ada", "next")
	say("ada", "read from 2")
	if got := say("ada", "00"); got != second {
		t.Fatalf("next left an active ordinal: %q", got)
	}
	say("ada", "does playa occur again?")
	say("ada", "read Nostromo")
	say("ada", "read Infierno")
	if retry := send(t, r, "ada", "lookup", query); retry != results {
		t.Fatalf("retried query = %q, original = %q", retry, results)
	}
	say("ada", "read from 2")
	if got := say("ada", "00"); got != second {
		t.Fatalf("book switch reactivated an old ordinal: %q", got)
	}
}
