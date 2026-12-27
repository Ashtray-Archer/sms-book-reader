package remote

import (
	"os"
	"strings"
	"testing"

	"github.com/isomorphisms/sms-book-reader/internal/sms"
)

func TestOpeningShelfAndFullCatalog(t *testing.T) {
	catalog := historyCatalog(t)
	reader := &Service{Catalog: catalog, Store: Store{Dir: t.TempDir()}, Texts: &Texts{}}
	say := func(body string) string { return send(t, reader, "first", "", body) }
	picks := say("hi")
	want := []string{"1 Nostromo", "3 Infierno (Spanish)", "4 Inferno (English)", "31 Sherlock Holmes", "32 Frost, The Death of the Hired Man", "33 Oberlin"}
	if picks != say("#") || !strings.HasPrefix(picks, strings.Join(want, "\n")+"\n") ||
		strings.Count(picks, "\n") != len(want) || sms.SegmentCount(picks) != 1 {
		t.Fatalf("unexpected opening shelf %q", picks)
	}
	if !strings.Contains(picks, "#1") || !strings.Contains(say("#1"), "2 Alice") ||
		!strings.Contains(say("#5"), "5 King Solomon") || !strings.Contains(say("?"), "1 SMS") {
		t.Fatal("lost the full catalog or first-time help")
	}
	for _, body := range []string{say("?"), help("nostromo"), help("holmes"), help("frost")} {
		if sms.SegmentCount(body) != 1 {
			t.Fatal(body)
		}
	}
	for _, row := range want {
		number, label, _ := strings.Cut(row, " ")
		if catalog.Find(bookQuery("read "+label)) != catalog.FindNumber(number) {
			t.Fatalf("cannot read the label printed on the phone: %q", row)
		}
	}
	for alias, key := range map[string]string{"mi Dante": "3", "mi-Dante": "3", "Sherlock Holmes": "31", "death of a hired man": "32"} {
		if found := catalog.Find(alias); found == nil || found != catalog.FindNumber(key) {
			t.Errorf("%q does not open %s", alias, key)
		}
	}
}

func TestStoryKeepsLetterAndSignatureInOrder(t *testing.T) {
	const article = `<article id="story"><h2>Heading</h2><section id="story-1"><h3>I</h3>
	<p>He read <em>the</em> note.</p>
	<blockquote><p>Come &amp; see.</p><footer><p>Jane <i>Smith</i>.</p></footer></blockquote>
	<p>He left.</p></section><section id="story-2"><p>The next day.</p></section></article>`
	parse := func(body string) (*document, error) {
		return parseSEStory([]byte("<html><body>"+body+"</body></html>"), "story")
	}
	doc, err := parse(article)
	if err != nil {
		t.Fatal(err)
	}
	if doc.body != "He read the note.\n\nCome & see.\n\nJane Smith.\n\nHe left.\n\nThe next day." ||
		len(doc.units) != 5 || doc.units[4].section != "Chapter 2" {
		t.Fatal(doc.body)
	}
	for _, bad := range []string{article + article, strings.Replace(article, "story-2", "story-3", 1), strings.Replace(article, "<p>The next day.</p>", "", 1)} {
		if _, err := parse(bad); err == nil {
			t.Fatal("accepted duplicate, missing or empty chapter")
		}
	}
}

func TestNostromoAndDanteByKeypad(t *testing.T) {
	if os.Getenv("SMS_READER_COMPLETE") != "1" {
		t.Skip("set SMS_READER_COMPLETE=1 for signed chapter and canto jumps")
	}
	cache := os.Getenv("SMS_READER_COMPLETE_CACHE")
	if cache == "" {
		cache = t.TempDir()
	}
	reader := &Service{Catalog: historyCatalog(t), Texts: &Texts{CacheDir: cache}, Store: Store{Dir: t.TempDir()}}
	turn := signedBookReader(t, reader, false)
	first := turn(1, "1")
	second := turn(2, "BOOK 1 2 1")
	third := turn(3, "1 3 1")
	if !strings.HasPrefix(first, "In the time of Spanish rule") || !strings.HasPrefix(second, "Through good and evil report") ||
		!strings.HasPrefix(third, "Directly the cargo boat") || !strings.Contains(turn(4, "where"), "PART THIRD / CHAPTER ONE") {
		t.Fatal("confused the three Chapter Ones")
	}
	if !strings.Contains(turn(5, "1 2 9"), "No such chapter") || turn(6, "00") != third ||
		turn(7, "000") != second || turn(8, "0") != third {
		t.Fatal("an invalid jump or Back changed the saved place")
	}
	spanish := turn(9, "mi Dante")
	english := turn(10, "read 4 5")
	if !strings.HasPrefix(spanish, "A la mitad del viaje") || !strings.HasPrefix(english, "Thus I descended") {
		t.Fatal("incorrect Dante edition")
	}
	reader.Texts = &Texts{CacheDir: cache}
	turn = signedBookReader(t, reader, false)
	if turn(11, "1") != third || turn(12, "3") != spanish || turn(13, "4") != english {
		t.Fatal("switching editions after restart changed a saved place")
	}
}
