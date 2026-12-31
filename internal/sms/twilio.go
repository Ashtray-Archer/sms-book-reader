package sms

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
)

const twilioPath = "/twilio/inbound"

var twilioMessageID = regexp.MustCompile("^(SM|MM)[0-9a-fA-F]{32}$")
var shortCode = regexp.MustCompile(`^[0-9]{5,6}$`)
var phoneNumber = regexp.MustCompile(`^\+[1-9][0-9]{1,14}$`)

// TwilioHandler accepts SMS callbacks signed with the account auth token.
// The public URL is configuration, since a TLS proxy may forward to localhost.
func TwilioHandler(reader Handler, publicURL, token string) (http.Handler, error) {
	u, err := url.Parse(publicURL)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil ||
		u.EscapedPath() != twilioPath || u.Fragment != "" || u.RawQuery != "" || u.ForceQuery {
		return nil, errors.New("SMS_BOOK_TWILIO_URL must be the exact public HTTPS URL ending in /twilio/inbound, without a query or fragment")
	}
	if token == "" {
		return nil, errors.New("TWILIO_AUTH_TOKEN is required")
	}
	// Twilio documents signatures both with and without the explicit port.
	alternate := *u
	if u.Port() == "" {
		alternate.Host = net.JoinHostPort(u.Hostname(), "443")
	} else {
		alternate.Host = strings.TrimSuffix(u.Host, ":"+u.Port())
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST "+twilioPath, func(w http.ResponseWriter, r *http.Request) {
		kind, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || kind != "application/x-www-form-urlencoded" {
			http.Error(w, "expected form data", http.StatusUnsupportedMediaType)
			return
		}
		if r.URL.RequestURI() != twilioPath {
			http.Error(w, "unexpected callback URL", http.StatusBadRequest)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form", http.StatusBadRequest)
			return
		}
		sigs := r.Header.Values("X-Twilio-Signature")
		if len(sigs) != 1 || len(r.Header.Values("X-Twilio-Webhooks-Signature-Settings")) != 0 ||
			!validTwilioForm(token, publicURL, alternate.String(), r.PostForm, sigs[0]) {
			http.Error(w, "invalid callback signature", http.StatusForbidden)
			return
		}
		form := r.PostForm
		in := Inbound{ID: form.Get("MessageSid"), From: form.Get("From"), To: form.Get("To"), Body: form.Get("Body"), CarrierSMS: true}
		if !twilioMessageID.MatchString(in.ID) || !phoneNumber.MatchString(in.From) || !(phoneNumber.MatchString(in.To) || shortCode.MatchString(in.To)) {
			http.Error(w, "invalid SMS envelope", http.StatusBadRequest)
			return
		}
		// Provider control messages and media-only messages carry no reading command.
		var response struct {
			XMLName xml.Name `xml:"Response"`
			Message string   `xml:"Message,omitempty"`
		}
		if form.Get("OptOutType") == "" && !twilioControl(in.Body) {
			out, err := reader.Handle(r.Context(), in)
			if err != nil {
				http.Error(w, "reader unavailable", http.StatusServiceUnavailable)
				return
			}
			if len(out) != 1 || out[0].To != in.From || out[0].Body == "" {
				http.Error(w, "invalid reply", http.StatusInternalServerError)
				return
			}
			if _, rest := CarrierPage(out[0].Body); rest != "" {
				http.Error(w, "reply exceeds SMS page limit", http.StatusInternalServerError)
				return
			}
			response.Message = out[0].Body
		}
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		_ = xml.NewEncoder(w).Encode(response)
	})
	return mux, nil
}

// The standard English network keywords can arrive without OptOutType. Keep
// them out of the book grammar, especially START and YES, which normally read.
func twilioControl(body string) bool {
	switch strings.ToUpper(strings.TrimSpace(body)) {
	case "", "STOP", "STOPALL", "UNSUBSCRIBE", "CANCEL", "END", "QUIT", "REVOKE", "OPTOUT",
		"START", "UNSTOP", "YES", "HELP", "INFO":
		return true
	}
	return false
}

// Twilio's auth-token form protocol signs the public URL followed by every
// decoded field name and value, sorted by field name. Reject duplicate keys
// rather than interpreting a different value from the one authenticated.
func validTwilioForm(token, publicURL, alternateURL string, form url.Values, signature string) bool {
	expected, err := base64.StdEncoding.DecodeString(signature)
	if err != nil || len(expected) != sha1.Size {
		return false
	}
	keys := make([]string, 0, len(form))
	for key, values := range form {
		if len(values) != 1 {
			return false
		}
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, candidate := range []string{publicURL, alternateURL} {
		mac := hmac.New(sha1.New, []byte(token))
		io.WriteString(mac, candidate)
		for _, key := range keys {
			io.WriteString(mac, key)
			io.WriteString(mac, form.Get(key))
		}
		if hmac.Equal(mac.Sum(nil), expected) {
			return true
		}
	}
	return false
}
