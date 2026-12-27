package sms

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestSMSLength(t *testing.T) {
	for _, tc := range []struct {
		s     string
		count int
	}{
		{"", 0}, {strings.Repeat("A", 160), 1}, {strings.Repeat("A", 161), 2},
		{strings.Repeat("€", 80), 1}, {strings.Repeat("€", 81), 2},
		{strings.Repeat("A", 152) + "€" + strings.Repeat("A", 152), 3},
		{strings.Repeat("A", 151) + "€" + strings.Repeat("A", 153), 2},
		{strings.Repeat("^", 152), 2}, {strings.Repeat("^", 153), 3},
		{strings.Repeat("’", 70), 1}, {strings.Repeat("’", 71), 2},
		{strings.Repeat("📖", 35), 1}, {strings.Repeat("📖", 36), 2},
		{strings.Repeat("’", 66) + "📖" + strings.Repeat("’", 66), 3},
		{strings.Repeat("’", 65) + "📖" + strings.Repeat("’", 67), 2},
		{strings.Repeat("📖", 66), 2}, {strings.Repeat("📖", 67), 3},
		{strings.Repeat("\nñùÉ@", 32), 1}, {strings.Repeat("~", 160), 3},
	} {
		if got := SegmentCount(tc.s); got != tc.count {
			t.Errorf("SegmentCount(%q) = %d, want %d", tc.s, got, tc.count)
		}
	}
}

func TestCarrierPageRetainsEveryByte(t *testing.T) {
	for _, tc := range []struct {
		s     string
		pages int
	}{
		{strings.Repeat("a", 1600), 1}, {strings.Repeat("^", 801), 2},
		{strings.Repeat("^", 800), 1}, {strings.Repeat("é", 1601), 2},
		{strings.Repeat("a", 699) + "’", 1}, {strings.Repeat("a", 699) + "📖", 2},
		{strings.Repeat("📖", 350), 1}, {strings.Repeat("📖", 351), 2},
		{strings.Repeat("selva oscura,\n", 270), 3},
		{strings.Repeat("Qué alegría — una página. ", 100), 4},
	} {
		var restored strings.Builder
		pages := 0
		for body := tc.s; body != ""; {
			page, next := CarrierPage(body)
			if !utf8.ValidString(page) || len(next) >= len(body) {
				t.Fatalf("invalid split: %q", page)
			}
			if _, overflow := CarrierPage(page); overflow != "" {
				t.Fatalf("page with prompt exceeds gateway limit")
			}
			if next != "" && !strings.HasSuffix(page, MorePrompt) {
				t.Fatal("missing continuation instructions")
			}
			restored.WriteString(strings.TrimSuffix(page, MorePrompt))
			pages++
			body = next
		}
		if pages != tc.pages || restored.String() != tc.s {
			t.Errorf("restored=%t, pages=%d, want %d", restored.String() == tc.s, pages, tc.pages)
		}
	}
}

func TestCarrierPageKeepsWholeTercets(t *testing.T) {
	tercet := "Midway upon the journey of our life\nI found myself within a forest dark,\nFor the straightforward pathway had been lost."
	for _, heading := range []string{"Canto 1", "Canto I — Longfellow"} {
		passage := heading + strings.Repeat("\n\n"+tercet, 20)
		for passage != "" {
			page, rest := CarrierPage(passage)
			verse := strings.TrimSuffix(page, MorePrompt)
			if verse+rest != passage || !strings.HasSuffix(verse, tercet) {
				t.Fatalf("split a tercet or changed its line breaks: %q", page)
			}
			passage = rest
		}
	}
}

func TestSingleSegmentIncludesPromptAndPreservesEveryByte(t *testing.T) {
	for _, body := range []string{
		strings.Repeat("é", 160), strings.Repeat("a", 161),
		strings.Repeat("€", 80), strings.Repeat("€", 81),
		strings.Repeat("📖", 35), strings.Repeat("📖", 36),
		strings.Repeat("a", 69) + "—", strings.Repeat("a", 69) + "📖",
		strings.Repeat("a", 155) + "—" + strings.Repeat("[é] 📖", 55),
		strings.Repeat("La playa, el piélago y el mar.\n", 60),
		strings.Repeat("Deep-sea galleons and ox-hides. ", 25),
	} {
		var restored strings.Builder
		for unread := body; unread != ""; {
			page, rest := SingleSegmentPage(unread)
			if !utf8.ValidString(page) || SegmentCount(page) != 1 || len(rest) >= len(unread) {
				t.Fatalf("invalid single segment %q", page)
			}
			part, more := strings.CutSuffix(page, MorePrompt)
			if more != (rest != "") || more && SegmentCount(unread) == 1 {
				t.Fatalf("incorrect continuation for %q", page)
			}
			restored.WriteString(part)
			unread = rest
		}
		if restored.String() != body {
			t.Fatal("single-segment reading lost or repeated bytes")
		}
	}
}

func TestSingleSegmentChoosesEncodingForTheDisplayedPage(t *testing.T) {
	// The ASCII prompt costs two extra septets for the square brackets.
	plain := strings.Repeat("a", 160-len(MorePrompt)-2)
	if page, rest := SingleSegmentPage(plain + "’"); page != plain+MorePrompt || rest != "’" {
		t.Fatalf("later Unicode shrank the first page: %q", page)
	}
	line := "Midway upon the journey of our life"
	if page, rest := SingleSegmentPage(line + "\n" + strings.Repeat("—", 80)); page != line+MorePrompt || !strings.HasPrefix(rest, "\n") {
		t.Fatalf("split across the verse line: %q", page)
	}
}
