package remote

import (
	"encoding/xml"
	"os"
	"strings"
	"testing"
)

func TestHiredManVerseLayout(t *testing.T) {
	const article = `<article><h2>Title</h2><p><span>“<em>I</em> can’t think Si ever hurt anyone.”</span></p>
		<p><span>“No, but he hurt my heart the way he lay</span><br/><span>And rolled his old head on that sharp-edged chair-back.</span></p></article>`
	var poem sePoem
	if err := xml.Unmarshal([]byte(article), &poem); err != nil {
		t.Fatal(err)
	}
	text, lines := poem.displayLines()
	if text != "“I can’t think Si ever hurt anyone.”\n\n“No, but he hurt my heart the way he lay\nAnd rolled his old head on that sharp-edged chair-back." ||
		len(lines) != 3 || text[lines[1].Start:lines[1].End] != "“No, but he hurt my heart the way he lay" {
		t.Fatalf("%q at %+v", text, lines)
	}
}

func TestHiredManRejectsChangedArticle(t *testing.T) {
	const id = "the-death-of-the-hired-man"
	article := `<article id="` + id + `"><p>` + strings.Repeat("<span>Changed.</span>", 175) + "</p></article>"
	for body, want := range map[string]string{"": "missing", article: "unexpected text", article + article: "duplicate"} {
		if _, err := parseSEPoem([]byte("<html><body>"+body+"</body></html>"), id); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("wanted %s, got %v", want, err)
		}
	}
}

func TestHiredManExchanges(t *testing.T) {
	if os.Getenv("SMS_READER_COMPLETE") != "1" {
		t.Skip("set SMS_READER_COMPLETE=1 for the full Standard Ebooks poem")
	}
	cache := os.Getenv("SMS_READER_COMPLETE_CACHE")
	if cache == "" {
		cache = t.TempDir()
	}
	reader := &Service{Catalog: historyCatalog(t), Texts: &Texts{CacheDir: cache}, Store: Store{Dir: t.TempDir()}}
	say := func(message string) string { return send(t, reader, "mary", "", message) }
	opening := say("read hired man")
	if !strings.HasSuffix(opening, "“Silas is back.”") || strings.Count(opening, "\n") != 4 {
		t.Fatal(opening)
	}
	second := say("0")
	if say("back") != opening || say("0") != second {
		t.Fatal("changed the first two exchanges on replay")
	}
	// Each of these pairs spans paragraph breaks in the printed edition.
	const home = "“Home is the place where, when you have to go there,\nThey have to take you in.”\n\n“I should have called it\nSomething you somehow haven’t to deserve.”"
	const ending = "“Warren,” she questioned.\n\n“Dead,” was all he answered."
	var sawHome bool
	for i := 0; i < 175; i++ {
		turn := say("0")
		if turn == home {
			sawHome = true
			if where := say("where"); !strings.Contains(where, "122-125") {
				t.Fatal(where)
			}
		}
		if strings.HasSuffix(turn, ending) {
			if !sawHome || !strings.HasPrefix(say("0"), "End of The Death of the Hired Man.") || say("00") != turn {
				t.Fatal("lost a dialogue pair or advanced into the next poem")
			}
			return
		}
	}
	t.Fatal("did not reach the closing question and answer together")
}
