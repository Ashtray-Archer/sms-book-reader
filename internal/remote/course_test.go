package remote

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/isomorphisms/sms-book-reader/internal/sms"
)

func TestOberlinBookmarks(t *testing.T) {
	r := &Service{Catalog: historyCatalog(t), Texts: &Texts{}, Store: Store{Dir: t.TempDir()}}
	turn := signedBookReader(t, r, true)
	turn(1, "1 SMS")
	opening := turn(2, "33")
	if !strings.Contains(opening, "I'm outside.") || turn(3, "Oberlin") != opening {
		t.Fatal("missing opening question")
	}
	lesson := turn(4, "33 2")
	if !strings.Contains(lesson, "Feb 11") || turn(5, "000") != opening || turn(6, "0") != lesson {
		t.Fatal("lesson jump lost its return path")
	}
	if !strings.HasPrefix(turn(7, "34 1"), "34 1 / Descartes") || !strings.Contains(turn(8, "0"), "We May Doubt") {
		t.Fatal("missing Meditation I")
	}
	start := turn(9, "0")
	if !strings.HasSuffix(start, sms.MorePrompt) || turn(9, "0") != start || !strings.Contains(turn(10, "where"), "Meditation I") {
		t.Fatal("split passage, retry or location failed")
	}
	if turn(11, "33 29") != courseHelp || turn(12, "00") != start || turn(13, "33") != lesson {
		t.Fatal("invalid address changed the active text or guide")
	}
	r = &Service{Catalog: historyCatalog(t), Texts: &Texts{}, Store: r.Store}
	turn = signedBookReader(t, r, true)
	if turn(14, "34") != start || turn(15, "0") == start || turn(16, "000") != start || turn(17, "33") != lesson {
		t.Fatal("lost independent bookmarks across restart")
	}
	if send(t, r, "other-reader", "", "33") != opening {
		t.Fatal("shared guide position between readers")
	}
	for i, n := range []int{5, 5, 4} {
		id := 30 + 10*i
		roman := strings.Repeat("I", i+1)
		if !strings.HasPrefix(turn(id, fmt.Sprintf("33 9%d", i+1)), "Paper "+roman+" /") {
			t.Fatal("missing paper choices")
		}
		for j := 1; j <= n; j++ {
			if !strings.HasPrefix(turn(id+j, "0"), fmt.Sprintf("Wallace %s.%d (paraphrase)", roman, j)) {
				t.Fatalf("missing choice %s.%d", roman, j)
			}
		}
	}
}

func TestCourseBoundaries(t *testing.T) {
	for _, source := range []string{"", "orphan", "# 1 A\n", "# 2 B\npage", "# 1 A\n# 2 B\npage",
		"# 1 A\npage\n# 1 B\nother", "# 1 A\n> ", "# 1 A\n" + strings.Repeat("[", 81)} {
		if _, err := parseCourse(source, "1 A"); err == nil {
			t.Errorf("accepted malformed source %q", source)
		}
	}
	b := *historyCatalog(t).FindNumber("33")
	b.SourceBlob = strings.Repeat("0", 40)
	if err := (&Texts{}).CacheBook(context.Background(), &b); err == nil {
		t.Fatal("unverified embedded edition")
	}
}

// Compare the real signed callback stream with an independent offline count
// and transcript digest. A record separator follows each UTF-8 reply,
// including any continuation prompt. No network or gateway account is used.
func TestOberlinThroughSMS(t *testing.T) {
	counts, err := os.ReadFile("oberlin/messages.tsv")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		key    string
		single bool
		digest string
	}{
		{"33", false, "3a973154021ee921a05f523ef2750c3979f7e704eae1bd7279da1d4cd31a640a"},
		{"33", true, "3a973154021ee921a05f523ef2750c3979f7e704eae1bd7279da1d4cd31a640a"},
		{"34", false, "0985830291411046b730f6c492c60866f46ce5dd8820403303ac3824e7ae0217"},
		{"34", true, "8eade572f508bc8cac37c391aa94ac03a55b629dc1c9ad25f9a9c2b6038abf56"},
	} {
		t.Run(fmt.Sprintf("%s/single=%t", tc.key, tc.single), func(t *testing.T) {
			r := &Service{Catalog: historyCatalog(t), Texts: &Texts{}, Store: Store{Dir: t.TempDir()}}
			turn := signedBookReader(t, r, tc.single)
			if tc.single {
				turn(0, "1 SMS")
			}
			h := sha256.New()
			var delivered strings.Builder
			reply := turn(1, tc.key)
			total, segments := 0, 0
			for _, line := range strings.Split(strings.TrimSpace(string(counts)), "\n")[1:] {
				row := strings.Split(line, "\t")
				if len(row) != 6 {
					t.Fatal(line)
				}
				if row[0] != tc.key {
					continue
				}
				replies, expected := row[2], row[3]
				if tc.single {
					replies, expected = row[4], row[4]
				}
				n, err := strconv.Atoi(replies)
				if err != nil || n < 1 || n > 1000 {
					t.Fatal(line)
				}
				start := row[1] + " /"
				if tc.key == "34" {
					start = "34 " + start
				} else if row[1] == "0" {
					start = "* Your phone"
				} else if strings.HasPrefix(row[5], "Paper ") {
					start = row[5] + " /"
				}
				if !strings.HasPrefix(reply, start) {
					t.Fatalf("after %d replies expected %s, got %q", total, start, reply)
				}
				used := 0
				for j := 0; j < n; j++ {
					fmt.Fprint(h, reply, "\x1e")
					part, more := strings.CutSuffix(reply, sms.MorePrompt)
					delivered.WriteString(part)
					if !more {
						delivered.WriteByte(' ')
					}
					used += sms.SegmentCount(reply)
					total++
					reply = turn(total+1, "0")
				}
				if strconv.Itoa(used) != expected {
					t.Errorf("%s used %d segments, expected %s", row[5], used, expected)
				}
				segments += used
			}
			book := r.Catalog.FindNumber(tc.key)
			if !strings.HasPrefix(reply, "End of "+book.Title+".") {
				t.Fatalf("unexpected ending %q", reply)
			}
			if got := fmt.Sprintf("%x", h.Sum(nil)); got != tc.digest {
				t.Errorf("callback transcript digest %s, want %s", got, tc.digest)
			}
			raw, err := courseFiles.ReadFile("oberlin/" + book.ID + ".txt")
			if err != nil {
				t.Fatal(err)
			}
			var want []string
			for _, line := range strings.Split(string(raw), "\n") {
				if !strings.HasPrefix(line, "# ") {
					want = append(want, strings.Fields(strings.TrimPrefix(line, "> "))...)
				}
			}
			if strings.Join(strings.Fields(delivered.String()), " ") != strings.Join(want, " ") {
				t.Fatal("source text changed in delivery")
			}
			t.Logf("%d replies, %d estimated segments", total, segments)
		})
	}
}
