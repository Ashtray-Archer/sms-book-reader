package remote

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/isomorphisms/sms-book-reader/internal/sms"
)

func historyCatalog(t *testing.T) *Catalog {
	t.Helper()
	raw, err := os.ReadFile("../../cmd/remote-reader/books.json")
	if err != nil {
		t.Fatal(err)
	}
	c, err := ParseCatalog(raw)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestHistoryShelf(t *testing.T) {
	c := historyCatalog(t)
	// Published keypad numbers must continue to open the same works.
	ids := strings.Fields("mines paine taras prince northup locke hugo engels federalist stowe dubois equiano douglass alcott manifesto apology germinal yellow-wallpaper herodotus thucydides anabasis hellenica philippic iliad odyssey atreus")
	for i, id := range ids {
		b := c.FindNumber(strconv.Itoa(i + 5))
		if b == nil || b.ID != id || b != c.Find(id) {
			t.Fatalf("book %d should open %s", i+5, id)
		}
	}

	r := &Service{Catalog: c, Texts: &Texts{}, Store: Store{Dir: t.TempDir()}}
	first := send(t, r, "reader", "", "#")
	if !strings.HasSuffix(send(t, r, "reader", "", "#1"), "#5 more.") {
		t.Fatal(first)
	}
	for i := 1; i <= len(c.Books); {
		page := send(t, r, "reader", "", fmt.Sprintf("#%d", i))
		if sms.SegmentCount(page) != 1 {
			t.Fatalf("page at %d exceeds one segment: %s", i, page)
		}
		lines := strings.Split(page, "\n")
		if len(lines) < 2 {
			t.Fatalf("empty shelf at %d", i)
		}
		for _, row := range lines[:len(lines)-1] {
			want := fmt.Sprintf("%d %s", i, strings.ReplaceAll(c.Books[i-1].Title, "’", "'"))
			if row != want {
				t.Fatalf("got %q; want %q", row, want)
			}
			i++
		}
		if i <= len(c.Books) && !strings.HasSuffix(page, fmt.Sprintf("#%d more.", i)) {
			t.Fatalf("missing link to book %d in %s", i, page)
		}
	}
	for _, cmd := range []string{"#0", "#" + strconv.Itoa(len(c.Books)+1), "#-5", "#99999999999999999999999"} {
		if got := send(t, r, "reader", "", cmd); got != first {
			t.Fatalf("%q should return to first page: %q", cmd, got)
		}
	}
}

func TestShelfKeepsBookmark(t *testing.T) {
	r, source, _ := testService(t)
	defer source.Close()
	opening := send(t, r, "reader", "", "read alice")
	if page := send(t, r, "reader", "", "# 2"); !strings.HasPrefix(page, "2 Alice") {
		t.Fatal(page)
	}
	if got := send(t, r, "reader", "", "00"); got != opening {
		t.Fatalf("shelf moved bookmark: %q", got)
	}
}

func TestHistoryReader(t *testing.T) {
	if os.Getenv("SMS_READER_HISTORY") != "1" {
		t.Skip("set SMS_READER_HISTORY=1 to verify the pinned history texts")
	}
	cache := os.Getenv("SMS_READER_COMPLETE_CACHE")
	if cache == "" {
		cache = t.TempDir()
	}
	c := historyCatalog(t)
	r := &Service{Catalog: c, Texts: &Texts{CacheDir: cache}, Store: Store{Dir: t.TempDir()}}
	for i, b := range c.Books[4:30] {
		t.Run(b.ID, func(t *testing.T) {
			read := func(body string) string { return send(t, r, "history", "", body) }
			opening := read("READ " + b.ID)
			if opening == "" || !strings.Contains(read("EDITION"), b.SourcePage) || read("00") != opening {
				t.Fatal("wrong starting passage or edition")
			}
			if read("0") == opening || read("B") != opening || read(strconv.Itoa(i+5)) != opening {
				t.Fatal("failed to advance, return or resume by number")
			}
		})
	}
}
