// SMS length uses the default GSM alphabet (3GPP TS 23.038) and a six-byte
// concatenation header. A carrier may use a different header or shift table.
package sms

import (
	"strings"
	"unicode"
	"unicode/utf16"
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

const morePrompt = "\n[Text 0 for more.]"

// CarrierPage returns the next printable reply and the exact unread suffix.
// Twilio's SMS maximum is 1600 GSM septets or 700 UTF-16 code units. For an
// oversized reply, put the prompt inside that limit and prefer a line or word
// boundary. The caller sends the suffix only on a subsequent reader request.
func CarrierPage(body string) (display, rest string) {
	width, limit := gsmWidth, 1600
	if !gsmText(body) {
		width, limit = utf16.RuneLen, 700
	}
	available := limit
	for _, r := range morePrompt {
		available -= width(r)
	}
	units, cut, space, line := 0, 0, 0, 0
	for i, r := range body {
		if units <= available {
			cut = i
			if unicode.IsSpace(r) {
				space = i
				if r == '\n' {
					line = i
				}
			}
		}
		units += width(r)
		if units > limit {
			// Avoid a tiny reply if a single long verse line follows a heading.
			switch {
			case line > 0 && line >= cut/2:
				cut = line
			case space > 0 && space >= cut/2:
				cut = space
			}
			return body[:cut] + morePrompt, body[cut:]
		}
	}
	return body, ""
}
