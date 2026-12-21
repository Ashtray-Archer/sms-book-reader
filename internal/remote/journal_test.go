//go:build linux

package remote

import (
	"context"
	"fmt"
	"github.com/isomorphisms/sms-book-reader/internal/sms"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func openTestJournal(t *testing.T, dir string) *Journal {
	t.Helper()
	j, e := OpenJournal(dir)
	if e != nil {
		t.Fatal(e)
	}
	return j
}
func TestJournalRecovery(t *testing.T) {
	r, s, _ := testService(t)
	defer s.Close()
	dir := t.TempDir()
	r.Journal = openTestJournal(t, dir)
	if j, e := OpenJournal(dir); e == nil {
		j.Close()
		t.Fatal("second writer")
	}
	var replies []string
	for i := 0; i < 80; i++ {
		cmd := []string{"1", "0", "B", "1 SMS", "0", "2", "00", "NORMAL"}[i%8]
		replies = append(replies, send(t, r, "x", fmt.Sprint(i), cmd))
	}
	p := filepath.Join(dir, "turns.v1")
	before, _ := os.Stat(p)
	if e := r.Journal.Compact(); e != nil {
		t.Fatal(e)
	}
	after, _ := os.Stat(p)
	if after.Size() >= before.Size() {
		t.Fatal("didn't shrink")
	}
	send(t, r, "y", "1", "1")
	r.Journal.Close()
	f, e := os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0)
	if e != nil {
		t.Fatal(e)
	}
	f.Write([]byte{0, 1, 2})
	f.Close()
	r.Journal = openTestJournal(t, dir)
	for i := 48; i < 80; i++ {
		cmd := []string{"1", "0", "B", "1 SMS", "0", "2", "00", "NORMAL"}[i%8]
		if send(t, r, "x", fmt.Sprint(i), cmd) != replies[i] {
			t.Fatal(i)
		}
	}
	if _, e := r.Handle(context.Background(), sms.Inbound{From: "x", ID: "79", Body: "0"}); e == nil {
		t.Fatal("conflicting SID")
	}
	v, _ := r.Journal.load("x")
	if len(v.Recent) != 32 || v.Recent[0].ID != "48" {
		t.Fatal("receipt window")
	}
	r.Journal.Close()
	b, _ := os.ReadFile(p)
	b[len(b)-1] ^= 1
	os.WriteFile(p, b, 0600)
	if j, e := OpenJournal(dir); e == nil {
		j.Close()
		t.Fatal("accepted corrupt frame")
	}
}
func TestConcurrentCheckpoint(t *testing.T) {
	r, s, _ := testService(t)
	defer s.Close()
	dir := t.TempDir()
	r.Journal = openTestJournal(t, dir)
	var wg sync.WaitGroup
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for k := 0; k < 40; k++ {
				_, e := r.Handle(context.Background(), sms.Inbound{From: fmt.Sprint(i), ID: fmt.Sprint(k), Body: "1"})
				if e != nil {
					t.Error(e)
					return
				}
			}
		}(i)
	}
	for i := 0; i < 15; i++ {
		if e := r.Journal.Compact(); e != nil {
			t.Fatal(e)
		}
	}
	wg.Wait()
	r.Journal.Close()
	j := openTestJournal(t, dir)
	defer j.Close()
	for i := 0; i < 64; i++ {
		v, e := j.load(fmt.Sprint(i))
		if e != nil || len(v.Recent) != 32 || v.Recent[31].ID != "39" || v.Recent[0].ID != "8" {
			t.Fatal(i, e)
		}
	}
}
