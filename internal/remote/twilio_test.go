package remote

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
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
		if w.Code != http.StatusOK || xml.Unmarshal(w.Body.Bytes(), &reply) != nil {
			t.Fatalf("failed SMS turn %d: %d %s", id, w.Code, w.Body)
		}
		if body == "STOP" || body == "START" {
			if len(reply.Text) != 0 {
				t.Fatalf("carrier keyword %q sent a reading reply", body)
			}
			return ""
		}
		if len(reply.Text) != 1 {
			t.Fatalf("expected one reply for %q, got %v", body, reply.Text)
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
	turn(5, "1 SMS", "AlaCMN6TVI0NpnUhlNbmH4OqrTA=")
	previous := turn(6, "B", "cV+Kc6v5kGJOm+HWbrI+sX3scnU=")
	more := turn(7, "0", "LktAn+jQJ56BA40mVUEkPSRJH0s=")
	if !strings.HasSuffix(more, sms.MorePrompt) || !strings.HasPrefix(second, strings.TrimSuffix(more, sms.MorePrompt)) ||
		sms.SegmentCount(previous) != 1 || sms.SegmentCount(more) != 1 {
		t.Fatalf("bad split on signed callback: %q, %q", previous, more)
	}
	before, err := reader.Store.Load("+17345550121")
	if err != nil {
		t.Fatal(err)
	}
	turn(10, "STOP", "R6Tsql3bIBSzeucavAHh68UMDac=")
	turn(11, "START", "db8ee10us4BA8QKTDRrm9aoCoM8=")
	if turn(6, "B", "cV+Kc6v5kGJOm+HWbrI+sX3scnU=") != previous {
		t.Fatal("a delayed retry changed its response")
	}
	after, err := reader.Store.Load("+17345550121")
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatal("provider controls or a duplicate SID mutated the bookmark or receipts", err)
	}
	if turn(8, "00", "NpeXaGDNPDPmzeHue1Me7zE3Px8=") != more {
		t.Fatal("a delayed retry displaced the current SMS")
	}
}
