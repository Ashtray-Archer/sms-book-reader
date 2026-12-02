package remote

import (
	"context"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

// Opt-in verification of entire HTTPS sources, not an always-on network test.
// SMS_READER_LIVE=1 go test -run TestLivePinnedBooks -v ./internal/remote
func TestLivePinnedBooks(t *testing.T) {
	if os.Getenv("SMS_READER_LIVE") != "1" {
		t.Skip("live network verification is opt-in")
	}
	raw, err := os.ReadFile("../../cmd/remote-reader/books.json")
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := ParseCatalog(raw)
	if err != nil {
		t.Fatal(err)
	}
	texts := &Texts{CacheDir: t.TempDir(), Client: &http.Client{Timeout: 30 * time.Second}}
	for _, tc := range []struct{ id, beginning string }{
		{"nostromo", "In the time of Spanish rule"},
		{"alice", "Alice was beginning to get very tired"},
		{"infierno", "A la mitad del viaje de nuestra vida"},
	} {
		b := catalog.byID[tc.id]
		doc, err := texts.load(context.Background(), b)
		if err != nil {
			t.Fatalf("live %s: %v", tc.id, err)
		}
		first, ok := doc.next(0, usual)
		if !ok || len(doc.units) < 100 || !strings.Contains(doc.body[first.Start:first.End], tc.beginning) {
			t.Fatalf("live %s wrong opening", tc.id)
		}
		if tc.id == "infierno" && doc.units[len(doc.units)-1].section != "Canto 34" {
			t.Fatal("missing final canto")
		}
	}
}

func TestLiveDanteAlignment(t *testing.T) {
	if os.Getenv("SMS_READER_LIVE") != "1" {
		t.Skip("live network verification is opt-in")
	}
	const source = "https://raw.githubusercontent.com/walnut-burgundy/mi-Dante/40a1a17e9ad358d44300c0f4ebdb8e43444017e4/"
	client := &http.Client{Timeout: 30 * time.Second}
	fetch := func(path, blob string) string {
		t.Helper()
		resp, err := client.Get(source + path)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		raw, err := io.ReadAll(io.LimitReader(resp.Body, maxSourceBytes+1))
		if err != nil || resp.StatusCode != http.StatusOK || !verifyBlob(raw, blob) {
			t.Fatalf("unverified Dante source %s: HTTP %d, %v", path, resp.StatusCode, err)
		}
		return string(raw)
	}
	original := fetch("original/Inferno.txt", "659616b05a4d78d7362ca980e7c86b9d85949e3f")
	_, firstCanto, ok := strings.Cut(strings.ReplaceAll(original, "\r\n", "\n"), "\n\n\n")
	if !ok {
		t.Fatal("missing Italian opening")
	}
	rows := strings.Split(firstCanto, "\n")
	for i, row := range rows {
		rows[i] = strings.TrimSpace(row)
	}
	var italian, working []string
	for _, c := range infiernoOpening {
		italian = append(italian, c.italian)
		if c.working != "" {
			working = append(working, c.working)
		}
	}
	if !strings.HasPrefix(strings.Join(rows, "\n"), strings.Join(italian, "\n\n")+"\n\n") {
		t.Fatal("aligned wording or verse breaks differ from pinned Italian original")
	}
	bilingue := fetch("bilingue/Infierno/01.013-030.md", "7815c671d2e5e84595b33559d1c96ce7bc83560f")
	_, quote, ok := strings.Cut(bilingue, "## Traducción de trabajo\n\n> ")
	if !ok || strings.TrimSpace(quote) != strings.Join(working, " ") {
		t.Fatal("working translation differs from the pinned reading document")
	}
}
