package main

import (
	"strings"
	"testing"
)

func TestIndependentBookmarksAndUndo(t *testing.T) {
	l, err := loadLibrary(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	send := func(user, cmd string) string {
		t.Helper()
		out, err := l.jog(user, cmd)
		if err != nil {
			t.Fatalf("%s %s: %v", user, cmd, err)
		}
		return out
	}
	send("ada", "select inferno")
	first := send("ada", "next")
	if !strings.Contains(first, "dark wood") || !strings.Contains(first, "\n[Mock verse:") {
		t.Fatalf("verse break lost: %q", first)
	}
	send("ada", "continue")
	send("ben", "select inferno")
	other := send("ben", "n")
	if other != first {
		t.Fatal("readers did not begin independently")
	}
	if again := send("ada", "again"); strings.Contains(again, "dark wood") {
		t.Fatal("ada position overwritten")
	}
	back := send("ada", "back")
	if !strings.Contains(back, "dark wood") {
		t.Fatal("back did not return to first passage")
	}
	if got := send("ada", "undo"); strings.Contains(got, "dark wood") {
		t.Fatal("undo failed")
	}
	if got := send("ada", "restart"); !strings.Contains(got, "dark wood") {
		t.Fatal("restart failed")
	}
	send("ada", "select nostromo")
	send("ada", "continue")
	send("ada", "select inferno")
	if got := send("ada", "again"); !strings.Contains(got, "dark wood") {
		t.Fatal("selection lost book bookmark")
	}
	// A second instance can read the persisted filesystem data.
	l2, err := loadLibrary(l.Dir)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := l2.jog("ada", "again"); err != nil || !strings.Contains(got, "dark wood") {
		t.Fatalf("persistence: %q %v", got, err)
	}
}
func TestHalfBackAndSeed(t *testing.T) {
	l, err := loadLibrary(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err = l.seed(); err != nil {
		t.Fatal(err)
	}
	r, err := l.read("ben")
	if err != nil || r.Bookmarks["nostromo"].Index != 1 {
		t.Fatalf("seed: %+v %v", r, err)
	}
	l.jog("ada", "select nostromo")
	l.jog("ada", "continue")
	l.jog("ada", "continue")
	response, err := l.jog("ada", "half back")
	if err != nil || !strings.Contains(response, "chapter-1-p1") || strings.Contains(response, "the harbor") {
		t.Fatalf("half back: %q %v", response, err)
	}
	r, err = l.read("ada")
	if err != nil || r.Bookmarks["nostromo"].Index != 0 || r.Bookmarks["nostromo"].Offset == 0 {
		t.Fatalf("half back position: %+v %v", r, err)
	}
}
func TestNoUnknownCommandsOrBadReader(t *testing.T) {
	l, _ := loadLibrary(t.TempDir())
	if _, err := l.jog("../bad", "books"); err == nil {
		t.Fatal("unsafe reader ID accepted")
	}
	if _, err := l.jog("ada", "continue"); err == nil {
		t.Fatal("missing selection accepted")
	}
	if _, err := l.jog("ada", "select 9999"); err == nil {
		t.Fatal("unknown book accepted")
	}
}

func TestReopenAfterEveryTurn(t *testing.T) {
	dir := t.TempDir()
	const selectN = "Nostromo selected. Reply CONTINUE."
	const firstN = "Nostromo / chapter-1-p1 (paragraph)\n[Mock paragraph: the harbor is quiet and the mountains stand beyond it.]"
	const halfN = "Nostromo / chapter-1-p1 (paragraph)\nand the mountains stand beyond it.]"
	const nextN = "Nostromo / chapter-1-p2 (paragraph)\n[Mock paragraph: news arrives by sea, and everyone has a different reason to listen.]"
	const selectI = "Inferno (user translation) selected. Reply CONTINUE."
	const firstI = "Inferno (user translation) / canto-1-a (verse-group)\n[Mock verse: a traveler loses the path.]\n[Mock verse: the dark wood surrounds him.]"
	const nextI = "Inferno (user translation) / canto-1-b (verse-group)\n[Mock passage: a possible way forward appears, but the way is not straightforward.]"
	steps := []struct {
		who, cmd, reply, book string
		index, offset         int
	}{
		{"ada", "select nostromo", selectN, "nostromo", -1, 0},
		{"ada", "next", firstN, "nostromo", 0, 0},
		{"ben", "select nostromo", selectN, "nostromo", -1, 0},
		{"ben", "next", firstN, "nostromo", 0, 0},
		{"ada", "next", nextN, "nostromo", 1, 0},
		{"ada", "half back", halfN, "nostromo", 0, 6},
		{"ben", "select inferno", selectI, "inferno", -1, 0},
		{"ben", "next", firstI, "inferno", 0, 0},
		{"ada", "select inferno", selectI, "inferno", -1, 0},
		{"ada", "next", firstI, "inferno", 0, 0},
		{"ben", "next", nextI, "inferno", 1, 0},
		{"ada", "select nostromo", halfN, "nostromo", 0, 6},
		{"ada", "undo", nextN, "nostromo", 1, 0},
		{"ben", "restart", firstI, "inferno", 0, 0},
		{"ben", "undo", nextI, "inferno", 1, 0},
		{"ada", "select inferno", firstI, "inferno", 0, 0},
		{"ben", "select nostromo", firstN, "nostromo", 0, 0},
	}
	positions := map[string]map[string]Position{"ada": {}, "ben": {}}
	current := map[string]string{}
	for i, s := range steps {
		l, err := loadLibrary(dir)
		if err != nil {
			t.Fatal(err)
		}
		if reply, err := l.jog(s.who, s.cmd); err != nil || reply != s.reply {
			t.Fatalf("turn %d %q: %q, %v", i, s.cmd, reply, err)
		}
		positions[s.who][s.book] = Position{s.index, s.offset}
		current[s.who] = s.book
		for who, books := range positions {
			r, err := l.read(who)
			if err != nil || r.Current != current[who] || len(r.Bookmarks) != len(books) {
				t.Fatalf("turn %d reader %s: %+v %v", i, who, r, err)
			}
			for book, pos := range books {
				if r.Bookmarks[book] == nil || r.Bookmarks[book].Position != pos {
					t.Fatalf("turn %d changed %s/%s, want %+v", i, who, book, pos)
				}
			}
		}
	}
}
