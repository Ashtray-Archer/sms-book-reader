package remote

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/isomorphisms/sms-book-reader/internal/sms"
)

func TestPublicShelfCodes(t *testing.T) {
	data, err := os.ReadFile("../../cmd/remote-reader/books.json")
	if err != nil {
		t.Fatal(err)
	}
	shelf, err := ParseCatalog(data)
	if err != nil {
		t.Fatal(err)
	}
	// These are printed addresses a reader can save or pass to someone else.
	for code, id := range map[string]string{"1": "nostromo", "2": "alice", "3": "infierno", "4": "inferno-longfellow", "inferno": "infierno"} {
		if b := shelf.FindNumber(code); b == nil || b.ID != id {
			t.Fatalf("published address %s no longer opens %s", code, id)
		}
	}
	for _, body := range []string{shelf.List(), help("infierno"), help("inferno-longfellow"), help("alice")} {
		if sms.SegmentCount(body) != 1 {
			t.Errorf("keypad instructions exceed one segment: %q", body)
		}
	}
}

func TestBookCantoAddress(t *testing.T) {
	reader, source, fetches := testService(t)
	defer source.Close()
	say := func(body string) string {
		dispatch := sms.Dispatch{Default: reader, Services: map[string]sms.Handler{"book": reader}}
		out, err := dispatch.Handle(context.Background(), sms.Inbound{From: "reader", Body: body})
		if err != nil || len(out) != 1 {
			t.Fatalf("%q: %v %v", body, out, err)
		}
		return out[0].Body
	}

	second := say("BOOK 4 2")
	if !strings.HasPrefix(second, "Day was departing") || fetches.Load() != 1 {
		t.Fatalf("a single text from a new reader: %q", second)
	}
	if got := say("where"); !strings.Contains(got, "Canto 2, vv. 1-3") {
		t.Fatal(got)
	}
	if got := say("canto I, verses 5-6"); !strings.Contains(got, "Canto 1, vv. 4-6") {
		t.Fatal(got)
	}
	if got := say("4 99"); !strings.Contains(got, "1 to 34") {
		t.Fatal(got)
	}
	if got := say("resume"); got != second {
		t.Fatalf("lookup or invalid address moved the saved place: %q", got)
	}
	first := say("read from canto I")
	if !strings.HasPrefix(first, "Midway upon") || say("B") != second || say("0") != first {
		t.Fatal("explicit selection lost reading history")
	}
	if got := say("1 2"); !strings.Contains(got, "# lists") || fetches.Load() != 1 {
		t.Fatal("invalid address fetched a book or failed to explain how to recover")
	}
	if got := say("edition"); !strings.Contains(got, "Henry Wadsworth Longfellow") {
		t.Fatal(got)
	}
	source.Close()
	reader = &Service{Catalog: reader.Catalog, Texts: &Texts{CacheDir: reader.Store.Dir}, Store: reader.Store}
	if got := say("0"); !strings.HasPrefix(got, "Ah me!") {
		t.Fatal("restart did not continue the newly selected canto", got)
	}
}
