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
		{strings.Repeat("’", 70), 1}, {strings.Repeat("’", 71), 2},
		{strings.Repeat("📖", 35), 1}, {strings.Repeat("📖", 36), 2},
		{strings.Repeat("’", 66) + "📖" + strings.Repeat("’", 66), 3},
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
			if next != "" && !strings.HasSuffix(page, morePrompt) {
				t.Fatal("missing continuation instructions")
			}
			restored.WriteString(strings.TrimSuffix(page, morePrompt))
			pages++
			body = next
		}
		if pages != tc.pages || restored.String() != tc.s {
			t.Errorf("restored=%t, pages=%d, want %d", restored.String() == tc.s, pages, tc.pages)
		}
	}
}
