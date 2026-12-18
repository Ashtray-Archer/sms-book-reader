package remote

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestReadLongfellowByText(t *testing.T) {
	r, source, fetches := testService(t)
	defer source.Close()
	say := func(body string) string { return send(t, r, "reader", "", body) }
	spanish := say("3")
	first := say("4")
	const opening = "Midway upon the journey of our life\nI found myself within a forest dark,\nFor the straightforward pathway had been lost."
	if first != opening {
		t.Fatalf("opening stanza %q", first)
	}
	if got := say("where"); !strings.Contains(got, "Canto 1, vv. 1-3 (Henry Wadsworth Longfellow)") {
		t.Fatal(got)
	}
	second := say("0")
	if !strings.HasPrefix(second, "Ah me!") || strings.Count(second, "\n") != 2 {
		t.Fatal(second)
	}
	if say("3") != spanish || say("read longfellow") != second || fetches.Load() != 2 {
		t.Fatal("switching editions lost the bookmarked stanza or refetched a source")
	}
	source.Close()
	r = &Service{Catalog: r.Catalog, Store: r.Store, Texts: &Texts{CacheDir: r.Store.Dir}}
	if got := say("00"); got != second {
		t.Fatalf("offline reread %q", got)
	}
	if got := say("0"); !strings.HasPrefix(got, "Day was departing") || !strings.Contains(say("where"), "Canto 2, vv. 1-3") {
		t.Fatalf("canto boundary %q", got)
	}
}

func TestSEInlineMarkup(t *testing.T) {
	const record = `<html xmlns:epub="http://www.idpf.org/2007/ops"><body><section id="inferno"><section id="inferno-preface"><p><span>Preface only</span></p></section><section id="inferno-canto-1"><header><p>Synopsis only</p></header><p><span>First <i>inline</i><a epub:type="noteref">123</a>, still here.</span><br/><span class="i1">Second.</span><br/><span class="i1">Third.</span><br/><span>Last.</span></p></section></section></body></html>`
	doc, err := parseSEInferno([]byte(record), "inferno")
	if err != nil {
		t.Fatal(err)
	}
	if doc.body != "First inline, still here.\nSecond.\nThird.\n\nLast." || len(doc.units) != 2 || doc.units[1].firstVerse != 4 || doc.units[1].lastVerse != 4 {
		t.Fatalf("%q, %+v", doc.body, doc.units)
	}
}

func TestLiveStandardEbooksInferno(t *testing.T) {
	if os.Getenv("SMS_READER_LIVE") != "1" {
		t.Skip("live network verification is opt-in")
	}
	raw, err := os.ReadFile("../../cmd/remote-reader/books.json")
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := ParseCatalog(raw)
	if err != nil {
		t.Fatal(err)
	}
	book := catalog.Find("longfellow")
	doc, err := (&Texts{CacheDir: t.TempDir()}).load(context.Background(), book)
	if err != nil {
		t.Fatal(err)
	}
	// Independently extracted from the pinned XHTML: each source verse once,
	// one newline between lines, two between tercets or before a final line.
	const digest = "b85ced0ca79c183986707626ef36ed8a36b54553a50dc7a9fda170b2e5e3580b"
	if actual := fmt.Sprintf("%x", sha256.Sum256([]byte(doc.body))); actual != digest {
		t.Fatalf("complete reading text SHA-256 %s", actual)
	}
	checkLongfellowVerses(t, doc)
}

func checkLongfellowVerses(t *testing.T, doc *document) {
	t.Helper()
	linesPerCanto := []int{136, 142, 136, 151, 142, 115, 130, 130, 133, 136, 115, 139, 151, 142, 124, 136, 136, 136, 133, 130, 139, 151, 148, 151, 151, 142, 136, 142, 139, 148, 145, 139, 157, 139}
	at := 0
	for canto, total := range linesPerCanto {
		for first := 1; first <= total; first += 3 {
			if at >= len(doc.units) {
				t.Fatalf("ended before canto %d verse %d", canto+1, first)
			}
			u := doc.units[at]
			if u.section != fmt.Sprintf("Canto %d", canto+1) || u.firstVerse != first || u.lastVerse != min(first+2, total) {
				t.Fatalf("wrong verse coordinates %+v", u)
			}
			at++
		}
	}
	if at != len(doc.units) || !strings.HasSuffix(doc.body, "Thence we came forth to rebehold the stars.") {
		t.Fatalf("unexpected end after %d stanzas", at)
	}
}
