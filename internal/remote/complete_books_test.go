package remote

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/isomorphisms/sms-book-reader/internal/sms"
)

type completeReading struct {
	key, id, opening, closing, sha256 string
}

// Exercise the signed callback through the last page, using the real pinned
// editions. SMS_READER_COMPLETE_CACHE may point at the remote-reader cache
// directory containing books/. Bookmarks always go to a fresh temporary dir.
func TestCompleteBooksThroughSMS(t *testing.T) {
	if os.Getenv("SMS_READER_COMPLETE") != "1" {
		t.Skip("set SMS_READER_COMPLETE=1 for complete-edition SMS acceptance")
	}
	catalog := historyCatalog(t)
	cache := os.Getenv("SMS_READER_COMPLETE_CACHE")
	if cache == "" {
		cache = t.TempDir()
	}

	// Reference hashes were derived directly from the pinned publisher files.
	// For Gutenberg, take the running text from the first chapter to the end
	// marker, excluding headings. For Aranda, use the 34 cantos, excluding
	// numbered notes and illustration labels. Fold whitespace to one space.
	// For Longfellow, preserve the XHTML verse lines and stanza breaks, omit
	// linked note numbers, and exclude the preface and canto headings.
	// For Doyle, flatten the 259 <p> elements in document order including
	// letters, remove word joiners and fold whitespace. For Frost, take just
	// the selected article's displayed lines, separated by single newlines.
	for _, book := range []completeReading{
		{"1", "nostromo", "In the time of Spanish rule", "his conquests of treasure and love.", "80c8ceb284a50344e9010bbcfa4a627b43c98e7961c1aad35112860fb95b872c"},
		{"2", "alice", "Alice was beginning to get very tired", "and the happy summer days.", "b63d7c0b6be441fbda636eee36a8f603e8a6af9acea9725e75ffd219f2978980"},
		{"3", "infierno", "A la mitad del viaje de nuestra vida", "volver a ver las estrellas.", "8490f4c2dd2890660deb6077540c8f4989849bde4b8ff9e0c3d4f06adbaf0b7a"},
		{"4", "inferno-longfellow", "Midway upon the journey of our life", "Thence we came forth to rebehold the stars.", "b85ced0ca79c183986707626ef36ed8a36b54553a50dc7a9fda170b2e5e3580b"},
		{"31", "holmes", "To Sherlock Holmes she is always the woman.", "the honourable title of the woman.", "109db3533af263ef32611d4b0cbf75e06864693d4455a7fa4d3b4adaa2944c6d"},
		{"32", "frost", "Mary sat musing on the lamp-flame at the table", "“Dead,” was all he answered.", "2b829e615922954cfa2e78e8a7b7103aee9694031745ad375827876390ee5352"},
	} {
		for _, mode := range []string{"normal", "single"} {
			t.Run(book.id+"/"+mode, func(t *testing.T) {
				reader := &Service{Catalog: catalog, Store: Store{Dir: t.TempDir()}, Texts: &Texts{CacheDir: cache}}
				if os.Getenv("SMS_TEST_JOURNAL") == "1" {
					t.Parallel()
					j, err := OpenJournal(reader.Store.Dir)
					if err != nil {
						t.Fatal(err)
					}
					reader.Journal = j
					defer j.Close()
				}
				book.verify(t, reader, mode == "single")
			})
		}
	}
}

func (book completeReading) verify(t *testing.T, reader *Service, single bool) {
	turn := signedBookReader(t, reader, single)
	if single && !strings.Contains(turn(0, "1 SMS"), "NORMAL") {
		t.Fatal("missing single-segment confirmation")
	}

	var pages []string
	var page strings.Builder
	reply := turn(1, book.key)
	if !strings.HasPrefix(reply, book.opening) || turn(1, book.key) != reply {
		t.Fatalf("wrong opening or changed on retry: %q", reply)
	}
	selected := reader.Catalog.FindNumber(book.key)
	if selected == nil || selected.ID != book.id {
		t.Fatalf("shelf entry %s does not select %s", book.key, book.id)
	}
	end := "End of " + selected.Title + ". You can reread the ending."
	count, segments := 0, 0
	for reply != end {
		count++
		segments += sms.SegmentCount(reply)
		if count > 40000 {
			t.Fatal("reading did not reach the ending")
		}
		part, more := strings.CutSuffix(reply, sms.MorePrompt)
		page.WriteString(part)
		if !more {
			pages = append(pages, page.String())
			page.Reset()
		}
		reply = turn(count+1, "0")
	}
	if len(pages) == 0 || page.Len() != 0 || !strings.HasSuffix(pages[len(pages)-1], book.closing) {
		t.Fatal("reader stopped before the expected closing words")
	}
	text := strings.Join(pages, "\n\n")
	switch book.id {
	case "inferno-longfellow": // Preserve the verse and stanza breaks above.
	case "frost":
		text = strings.ReplaceAll(text, "\n\n", "\n")
	default:
		text = strings.Join(strings.Fields(text), " ")
	}
	if got := fmt.Sprintf("%x", sha256.Sum256([]byte(text))); got != book.sha256 {
		t.Fatalf("full text SHA-256 %s; expected %s", got, book.sha256)
	}
	doc, err := reader.Texts.load(context.Background(), selected)
	if err != nil {
		t.Fatal(err)
	}
	checkEditionLocations(t, selected, doc)
	t.Logf("%d passages, %d text-bearing replies, %d estimated segments", len(pages), count, segments)
}

func signedBookReader(t *testing.T, reader *Service, single bool) func(int, string) string {
	t.Helper()
	const publicURL = "https://reader.example/twilio/inbound"
	const token = "complete-book-fixture"
	h, err := sms.TwilioHandler(sms.Dispatch{Default: reader, Services: map[string]sms.Handler{"book": reader}}, publicURL, token)
	if err != nil {
		t.Fatal(err)
	}
	return func(id int, body string) string {
		t.Helper()
		const from, to = "+12025550123", "+12025550124"
		sid := fmt.Sprintf("SM%032d", id)
		form := url.Values{"Body": {body}, "From": {from}, "MessageSid": {sid}, "To": {to}}
		mac := hmac.New(sha1.New, []byte(token))
		fmt.Fprint(mac, publicURL, "Body", body, "From", from, "MessageSid", sid, "To", to)
		req := httptest.NewRequest(http.MethodPost, publicURL, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("X-Twilio-Signature", base64.StdEncoding.EncodeToString(mac.Sum(nil)))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		var reply struct {
			XMLName  xml.Name `xml:"Response"`
			Messages []string `xml:"Message"`
		}
		if w.Code != http.StatusOK || xml.Unmarshal(w.Body.Bytes(), &reply) != nil || len(reply.Messages) != 1 || reply.Messages[0] == "" {
			t.Fatalf("turn %d, HTTP %d: %s", id, w.Code, w.Body)
		}
		if single && sms.SegmentCount(reply.Messages[0]) != 1 {
			t.Fatalf("oversized reply at turn %d: %q", id, reply.Messages[0])
		}
		return reply.Messages[0]
	}
}
