package sms

import (
	"context"
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

const exampleCallback = "https://reader.example/twilio/inbound"

func TestTwilioPublishedSignature(t *testing.T) {
	// Twilio's twilio-go/client/request_validator_test.go, including fields
	// whose names share a prefix. The signature is independent of our code.
	u := "https://mycompany.com/myapp.php?foo=1&bar=2"
	form := url.Values{
		"Digits": {"1234"}, "CallSid": {"CA1234567890ABCDE"}, "To": {"+18005551212"},
		"Caller": {"+14158675309"}, "From": {"+14158675309"}, "ReasonConferenceEnded": {"test"}, "Reason": {"Participant"},
	}
	if !validTwilioForm("12345", u, u, form, "vOEb5UThFn24KEfnOFLQY2AE5FY=") {
		t.Fatal("rejected Twilio reference signature")
	}
}

func TestTwilioWebhook(t *testing.T) {
	calls := 0
	reply := "Canto I\n<via> & “camino”"
	reader := handlerFunc(func(_ context.Context, in Inbound) ([]Outbound, error) {
		calls++
		if !in.CarrierSMS || in.Body != "hi" || in.From != "+17345550121" || (in.To != "+17345550120" && in.To != "12345") || in.ID != "SM00000000000000000000000000000001" {
			t.Fatalf("misrouted callback: %+v", in)
		}
		return []Outbound{{To: in.From, Body: reply}}, nil
	})
	h, err := TwilioHandler(reader, exampleCallback, "12345")
	if err != nil {
		t.Fatal(err)
	}
	form := url.Values{"Body": {"hi"}, "From": {"+17345550121"}, "To": {"+17345550120"}, "MessageSid": {"SM00000000000000000000000000000001"}, "FutureParameter": {"unknown field"}}
	const signature = "CChCkOMTVXKTuG3JlA4lXcjPwQA="
	call := func(body, sig string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", twilioPath, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("X-Twilio-Signature", sig)
		r.Header.Set("X-Forwarded-Host", "other.example")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	for _, test := range []struct{ body, sig string }{
		{form.Encode(), ""}, {form.Encode(), "bad"}, {form.Encode() + "&Body=0", signature},
		{strings.Replace(form.Encode(), "unknown+field", "changed", 1), signature},
	} {
		if w := call(test.body, test.sig); w.Code != http.StatusForbidden || calls != 0 {
			t.Fatalf("unverified request reached reader: code=%d calls=%d", w.Code, calls)
		}
	}
	w := call(form.Encode(), signature)
	var response struct {
		XMLName xml.Name `xml:"Response"`
		Bodies  []string `xml:"Message"`
	}
	if w.Code != http.StatusOK || xml.Unmarshal(w.Body.Bytes(), &response) != nil || len(response.Bodies) != 1 || response.Bodies[0] != reply || calls != 1 {
		t.Fatalf("bad TwiML reply: %d %s", w.Code, w.Body)
	}
	form.Set("Body", "STOP")
	form.Set("MessageSid", "SM00000000000000000000000000000006")
	form.Set("OptOutType", "STOP")
	w = call(form.Encode(), "oVidL7dZOPT2EebRXEAqHq/aUjg=")
	if w.Code != http.StatusOK || strings.Contains(w.Body.String(), "<Message>") || calls != 1 {
		t.Fatalf("advanced opt-out caused a duplicate reply: %d %s", w.Code, w.Body)
	}
	form.Del("OptOutType")
	for _, keyword := range []struct{ body, sig string }{
		{"STOP", "ZGvEhMg4ZGbJ3XUiMT5yOFspFCg="}, {"START", "r/AIqnJB4ONDOMjdoaDD+qwmOEg="}, {"HELP", "DewnR0YP0njh78tsV28mS6ejlpE="},
	} {
		form.Set("Body", keyword.body)
		w = call(form.Encode(), keyword.sig)
		if w.Code != http.StatusOK || strings.Contains(w.Body.String(), "<Message>") || calls != 1 {
			t.Fatalf("reserved keyword %s reached the reader", keyword.body)
		}
	}
	form.Set("Body", "hi")
	form.Set("MessageSid", "SM00000000000000000000000000000001")
	form.Set("To", "12345")
	w = call(form.Encode(), "qeiOX49gMCcmJ7tvPz7JH4CTaB4=")
	if w.Code != http.StatusOK || calls != 2 {
		t.Fatalf("short code was rejected: %d", w.Code)
	}
}

func TestTwilioConfiguration(t *testing.T) {
	for _, test := range []struct{ url, token string }{
		{exampleCallback, ""}, {"http://reader.example/twilio/inbound", "t"},
		{exampleCallback + "?x=1", "t"}, {"https://reader.example/inbound", "t"},
	} {
		if _, err := TwilioHandler(nil, test.url, test.token); err == nil {
			t.Fatalf("accepted config %q", test.url)
		}
	}
}

func TestIntegrationBearerScheme(t *testing.T) {
	h := HTTPHandler(handlerFunc(func(context.Context, Inbound) ([]Outbound, error) { return nil, nil }), "secret")
	for _, test := range []struct {
		credentials string
		status      int
	}{
		{"secret", http.StatusUnauthorized}, {"Basic secret", http.StatusUnauthorized}, {"Bearer secret", http.StatusOK},
	} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "/inbound", strings.NewReader(`{"from":"test","body":"0"}`))
		r.Header.Set("Authorization", test.credentials)
		h.ServeHTTP(w, r)
		if w.Code != test.status {
			t.Fatalf("scheme %q got %d", test.credentials, w.Code)
		}
	}
}
