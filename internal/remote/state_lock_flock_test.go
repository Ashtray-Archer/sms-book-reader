//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd

package remote

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/isomorphisms/sms-book-reader/internal/sms"
)

func TestConcurrentReaderProcesses(t *testing.T) {
	r, source, _ := testService(t)
	defer source.Close()
	if dir := os.Getenv("SMS_READER_TEST_SHARED_STORE"); dir != "" {
		r.Store.Dir = dir
		r.Texts.CacheDir = dir
		// A different reader can use the shelf while the other reader's
		// selection is still downloading in the parent process.
		send(t, r, "ben", "shelf", "#")
		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		defer cancel()
		_, err := r.Handle(ctx, sms.Inbound{From: "ada", ID: "step", Body: "0"})
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("second process overtook an unfinished selection: %v", err)
		}
		return
	}

	started, release := make(chan struct{}), make(chan struct{})
	delayed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		close(started)
		<-release
		source.Config.Handler.ServeHTTP(w, req)
	}))
	defer delayed.Close()
	r.Catalog.byID["nostromo"].SourceURL = delayed.URL + "/nostromo"
	opened := make(chan error, 1)
	go func() {
		_, err := r.Handle(context.Background(), sms.Inbound{From: "ada", ID: "open", Body: "read nostromo"})
		opened <- err
	}()
	select {
	case <-started:
	case err := <-opened:
		t.Fatalf("opening the first book never reached the source: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestConcurrentReaderProcesses$")
	child.Env = append(os.Environ(), "SMS_READER_TEST_SHARED_STORE="+r.Store.Dir)
	output, err := child.CombinedOutput()
	close(release)
	if err != nil {
		t.Fatalf("concurrent reader process: %v\n%s", err, output)
	}
	if err := <-opened; err != nil {
		t.Fatal(err)
	}
	// The canceled callback can now be retried. Its ID belongs to the
	// second passage and subsequent retries must replay that exact text.
	next := send(t, r, "ada", "step", "0")
	if !strings.HasPrefix(next, "The clumsy deep-sea") || send(t, r, "ada", "step", "0") != next {
		t.Fatalf("retry after concurrent selection: %q", next)
	}
}
