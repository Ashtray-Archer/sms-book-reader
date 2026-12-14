package remote

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/isomorphisms/sms-book-reader/internal/sms"
)

func TestSignedSMSTurnsAcrossRestart(t *testing.T) {
	reader, books, _ := testService(t)
	defer books.Close()
	gateway := func(r *Service) http.Handler {
		h, err := sms.TwilioHandler(sms.Dispatch{Default: r}, "https://reader.example/twilio/inbound", "12345")
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	h := gateway(reader)
	turn := func(id int, body, signature string) string {
		t.Helper()
		form := url.Values{"From": {"+17345550121"}, "To": {"+17345550120"}, "MessageSid": {fmt.Sprintf("SM%032d", id)}, "Body": {body}, "FutureParameter": {"unknown field"}}
		r := httptest.NewRequest("POST", "/twilio/inbound", strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("X-Twilio-Signature", signature)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		var reply struct {
			Text []string `xml:"Message"`
		}
		if w.Code != http.StatusOK || xml.Unmarshal(w.Body.Bytes(), &reply) != nil || len(reply.Text) != 1 {
			t.Fatalf("failed SMS turn %d: %d %s", id, w.Code, w.Body)
		}
		return reply.Text[0]
	}
	// Fixed signatures were generated independently from these exact forms.
	if shelf := turn(1, "hi", "CChCkOMTVXKTuG3JlA4lXcjPwQA="); !strings.Contains(shelf, "Infierno") {
		t.Fatal(shelf)
	}
	if first := turn(2, "read Infierno", "w+mq26zV5ewtCadPbBWfcK8owbw="); !strings.HasPrefix(first, "A la mitad del viaje") {
		t.Fatal(first)
	}
	second := turn(3, "0", "22hRGQ3ZkygHoddjNutcHcSTt4o=")
	if !strings.HasPrefix(second, "¡Ah! Cuán penoso") {
		t.Fatal(second)
	}
	books.Close()
	h = gateway(&Service{Store: reader.Store, Texts: &Texts{CacheDir: reader.Store.Dir}, Catalog: reader.Catalog})
	if retried := turn(3, "0", "22hRGQ3ZkygHoddjNutcHcSTt4o="); retried != second {
		t.Fatal(retried)
	}
	if reread := turn(4, "00", "/Y167e3Rr4OJIlrtcSEIR4xsNu8="); reread != second {
		t.Fatal(reread)
	}
}
