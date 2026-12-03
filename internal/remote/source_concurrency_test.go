package remote

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type sourceTransport func(*http.Request) (*http.Response, error)

func (f sourceTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// Signal when the reader starts selecting between the shared download and
// cancellation, so neither test case depends on goroutine scheduling.
type waitingContext struct {
	context.Context
	waiting chan struct{}
	once    sync.Once
}

func (c *waitingContext) Done() <-chan struct{} {
	c.once.Do(func() { close(c.waiting) })
	return c.Context.Done()
}

func TestIndependentEditionLoadsAndCancellation(t *testing.T) {
	for _, cancelFirst := range []bool{false, true} {
		name := "coalesced"
		if cancelFirst {
			name = "first-reader-leaves"
		}
		t.Run(name, func(t *testing.T) {
			r, server, _ := testService(t)
			defer server.Close()
			ctx, stop := context.WithTimeout(context.Background(), 5*time.Second)
			defer stop()

			// Warm a different edition before the slow fetch.
			alice := r.Catalog.byID["alice"]
			warm, err := r.Texts.load(ctx, alice)
			if err != nil {
				t.Fatal(err)
			}

			started, release := make(chan struct{}), make(chan struct{})
			var requests atomic.Int32
			base := server.Client().Transport
			r.Texts.Client = &http.Client{Transport: sourceTransport(func(req *http.Request) (*http.Response, error) {
				if requests.Add(1) == 1 {
					close(started)
					select {
					case <-release:
					case <-req.Context().Done():
						return nil, req.Context().Err()
					}
				}
				return base.RoundTrip(req)
			})}

			load := func(ctx context.Context) <-chan error {
				ch := make(chan error, 1)
				go func() {
					_, err := r.Texts.load(ctx, r.Catalog.byID["nostromo"])
					ch <- err
				}()
				return ch
			}
			firstCtx, cancel := context.WithCancel(ctx)
			defer cancel()
			first := load(firstCtx)
			select {
			case <-started:
			case <-ctx.Done():
				t.Fatal("first fetch never started")
			}

			if got, err := r.Texts.load(ctx, alice); err != nil || got != warm {
				t.Fatalf("another edition blocked a cached edition: %v", err)
			}

			// A second caller can abandon the still-active first fetch.
			leavingCtx, leave := context.WithCancel(ctx)
			defer leave()
			waitForFetch := func(c context.Context) <-chan error {
				w := &waitingContext{Context: c, waiting: make(chan struct{})}
				ch := load(w)
				select {
				case <-w.waiting:
				case <-ctx.Done():
					t.Fatal("reader never joined existing fetch")
				}
				return ch
			}
			left := waitForFetch(leavingCtx)
			leave()
			if err := <-left; !errors.Is(err, context.Canceled) {
				t.Fatalf("cancelled waiter: %v", err)
			}

			other := waitForFetch(ctx)
			wantRequests := int32(1)
			if cancelFirst {
				cancel()
				if err := <-first; !errors.Is(err, context.Canceled) {
					t.Fatalf("cancelled first reader: %v", err)
				}
				wantRequests++
			} else {
				close(release)
				if err := <-first; err != nil {
					t.Fatal(err)
				}
			}
			if err := <-other; err != nil || requests.Load() != wantRequests {
				t.Fatalf("remaining reader: requests=%d, error=%v", requests.Load(), err)
			}
		})
	}
}
