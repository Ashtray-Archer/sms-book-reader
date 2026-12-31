package main

import (
	"bytes"
	"context"
	"crypto/sha1"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/isomorphisms/sms-book-reader/internal/remote"
)

func TestCacheBooksCompletesIndependentBooksAndRetries(t *testing.T) {
	const source = "*** START OF THE PROJECT GUTENBERG EBOOK DEMO ***\nCHAPTER I\nA first page.\n*** END OF THE PROJECT GUTENBERG EBOOK DEMO ***"
	blob := fmt.Sprintf("%x", sha1.Sum([]byte(fmt.Sprintf("blob %d\x00%s", len(source), source))))
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
			return
		}
		fmt.Fprint(w, source)
	}))
	defer server.Close()
	catalog := &remote.Catalog{}
	for _, id := range []string{"first", "second"} {
		catalog.Books = append(catalog.Books, remote.Book{ID: id, StartAfter: "CHAPTER I", SourceURL: server.URL, SourceBlob: blob})
	}
	dir := t.TempDir()
	var out bytes.Buffer
	run := func() error {
		out.Reset()
		return cacheBooks(context.Background(), catalog, &remote.Texts{CacheDir: dir, Client: server.Client()}, &out, false)
	}
	if err := run(); err == nil || !strings.Contains(err.Error(), "first") || out.String() != "cached second "+blob+"\n" {
		t.Fatalf("partial run: %q, %v", out.String(), err)
	}
	want := "cached first " + blob + "\ncached second " + blob + "\n"
	if err := run(); err != nil || calls.Load() != 3 || out.String() != want {
		t.Fatalf("retry: %q, %v (%d downloads)", out.String(), err, calls.Load())
	}
	server.Close()
	if err := run(); err != nil || out.String() != want {
		t.Fatalf("offline: %q, %v", out.String(), err)
	}
	catalog.Books[1].OpeningLabel = "Second"
	out.Reset()
	if err := cacheBooks(context.Background(), catalog, &remote.Texts{CacheDir: dir}, &out, true); err != nil || out.String() != "cached second "+blob+"\n" {
		t.Fatalf("opening shelf: %q, %v", out.String(), err)
	}
	if _, err := os.Stat(filepath.Join(dir, "readers")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("cache command created reader state: %v", err)
	}
}
