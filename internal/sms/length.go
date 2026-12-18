// SMS length uses the default GSM alphabet (3GPP TS 23.038) and a six-byte
// concatenation header. A carrier may use a different header or shift table.
package sms

import (
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

const gsmAlphabet = "@£$¥èéùìòÇ\nØø\rÅåΔ_ΦΓΛΩΠΨΣΘΞÆæßÉ !\"#¤%&'()*+,-./0123456789:;<=>?¡ABCDEFGHIJKLMNOPQRSTUVWXYZÄÖÑÜ§¿abcdefghijklmnopqrstuvwxyzäöñüà"
const gsmExtended = "\f^{}\\[~]|€"

func gsmWidth(r rune) int {
	switch {
	case strings.ContainsRune(gsmAlphabet, r):
		return 1
	case strings.ContainsRune(gsmExtended, r):
		return 2
	default:
		return 0
	}
}

func gsmText(body string) bool {
	for _, r := range body {
		if gsmWidth(r) == 0 {
			return false
		}
	}
	return true
}

// SegmentCount estimates the segments for one reassembled SMS. Escape sequences
// and UTF-16 surrogate pairs stay together at concatenation boundaries.
func SegmentCount(body string) int {
	if body == "" {
		return 0
	}
	width, single, multi := gsmWidth, 160, 153
	if !gsmText(body) {
		width, single, multi = utf16.RuneLen, 70, 67
	}
	total, used, segments := 0, 0, 1
	for _, r := range body {
		n := width(r)
		if used+n > multi {
			segments++
			used = 0
		}
		total += n
		used += n
	}
	if total <= single {
		return 1
	}
	return segments
}

// MorePrompt is included in the SMS budget. It is not part of the edition.
const MorePrompt = "\n[Text 0 for more.]"

// SingleSegmentPage keeps the reply and any continuation prompt within one
// standard SMS segment, without rewriting the edition's characters.
func SingleSegmentPage(body string) (display, rest string) {
	return splitPage(body, 160, 70)
}

// CarrierPage returns the next printable reply and the exact unread suffix.
// Twilio's SMS maximum is 1600 GSM septets or 700 UTF-16 code units. For an
// oversized reply, put the prompt inside that limit and prefer a line or word
// boundary. The caller sends the suffix only on a subsequent reader request.
func CarrierPage(body string) (display, rest string) {
	return splitPage(body, 1600, 700)
}

// Track both encodings until the reply ends. A curly quote late in a long
// passage must not shrink the GSM allowance of an earlier, plain-text page.
func splitPage(body string, gsmLimit, unicodeLimit int) (display, rest string) {
	gsmRoom, unicodeRoom := gsmLimit, unicodeLimit
	for _, r := range MorePrompt {
		gsmRoom -= gsmWidth(r)
		unicodeRoom -= utf16.RuneLen(r)
	}
	gsmUnits, unicodeUnits := 0, 0
	cut, space, line, stanza := 0, 0, 0, 0
	for i, r := range body {
		if gsmUnits <= gsmRoom || unicodeUnits <= unicodeRoom {
			cut = i
			if unicode.IsSpace(r) {
				space = i
				if r == '\n' {
					line = i
					if strings.HasPrefix(body[i:], "\n\n") {
						stanza = i
					}
				}
			}
		}
		if width := gsmWidth(r); width == 0 {
			gsmUnits = gsmLimit + 1 // the entire prefix now requires Unicode
		} else {
			gsmUnits += width
		}
		unicodeUnits += utf16.RuneLen(r)
		if gsmUnits > gsmLimit && unicodeUnits > unicodeLimit {
			// Keep a tercet together when possible. A lone heading before
			// a large stanza should not consume its own reply.
			half := utf8.RuneCountInString(body[:cut]) / 2
			for _, boundary := range [...]int{stanza, line, space} {
				if boundary > 0 && utf8.RuneCountInString(body[:boundary]) >= half {
					cut = boundary
					break
				}
			}
			return body[:cut] + MorePrompt, body[cut:]
		}
	}
	return body, ""
}
