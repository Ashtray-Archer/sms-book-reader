package remote

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/isomorphisms/sms-book-reader/internal/sms"
)

const MaxPassageRunes = 240

var safeBookID = regexp.MustCompile(`^[a-z0-9-]{1,40}$`)
var gitBlobID = regexp.MustCompile(`^[0-9a-f]{40}$`)

type Book struct {
	OpeningLabel string   `json:"opening_label,omitempty"`
	Edition      string   `json:"edition,omitempty"`
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	Author       string   `json:"author"`
	Aliases      []string `json:"aliases"`
	SourceURL    string   `json:"source_url"`
	SourceBlob   string   `json:"source_git_blob_sha1"`
	StartAfter   string   `json:"start_after"`
	SourcePage   string   `json:"source_page"`
	Format       string   `json:"format,omitempty"`
}

type Catalog struct {
	Books []Book
	byID  map[string]*Book
}

func ParseCatalog(raw []byte) (*Catalog, error) {
	var books []Book
	if err := json.Unmarshal(raw, &books); err != nil {
		return nil, err
	}
	if len(books) == 0 || len(books) > 99 {
		return nil, errors.New("expected 1-99 catalog books")
	}
	c := &Catalog{Books: books, byID: make(map[string]*Book)}
	for i := range books {
		b := &c.Books[i]
		if !safeBookID.MatchString(b.ID) || b.Title == "" || b.Author == "" ||
			!gitBlobID.MatchString(b.SourceBlob) || b.StartAfter == "" || c.byID[b.ID] != nil {
			return nil, fmt.Errorf("incomplete/duplicate catalog entry %q", b.ID)
		}
		switch b.Format {
		case "", "aranda-infierno", "se-inferno", "se-poem", "se-story":
		case "course":
			if b.SourceURL != "embed:oberlin/"+b.ID+".txt" {
				return nil, fmt.Errorf("invalid embedded edition for %q", b.ID)
			}
		default:
			return nil, fmt.Errorf("unknown text format for %q", b.ID)
		}
		if b.OpeningLabel != strings.Join(strings.Fields(b.OpeningLabel), " ") {
			return nil, fmt.Errorf("invalid opening label for %q", b.ID)
		}
		u, err := url.Parse(b.SourceURL)
		if b.Format != "course" && (err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" ||
			(u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "127.0.0.1" || u.Hostname() == "localhost")))) {
			return nil, fmt.Errorf("invalid source URL for %q", b.ID)
		}
		c.byID[b.ID] = b
	}
	if sms.SegmentCount(c.List()) > 1 {
		return nil, errors.New("shorten the opening shelf to one SMS")
	}
	return c, nil
}

func (c *Catalog) Find(s string) *Book {
	s = normalized(s)
	for i := range c.Books {
		b := &c.Books[i]
		if s == normalized(b.ID) || s == normalized(b.Title) || (b.OpeningLabel != "" && s == normalized(b.OpeningLabel)) {
			return b
		}
		for _, alias := range b.Aliases {
			if s == normalized(alias) {
				return b
			}
		}
	}
	return nil
}

func (c *Catalog) List() string {
	// A work can be available by number without being recommended on entry.
	// Keep the keypad numbers printed on older reading lists usable.
	if len(c.Books) == 0 {
		return ""
	}
	var rows strings.Builder
	for i, book := range c.Books {
		if book.OpeningLabel != "" {
			fmt.Fprintf(&rows, "%d %s\n", i+1, book.OpeningLabel)
		}
	}
	if rows.Len() == 0 {
		return c.listFrom(1)
	}
	return rows.String() + "0 next 00 repeat 000 back #1 all ? help"
}

// #5 lists the shelf starting at book 5. The address is independent of a
// reader's bookmark, so opening a shelf page never changes what 0 advances.
func (c *Catalog) listFrom(first int) string {
	if first < 1 || first > len(c.Books) {
		return c.List()
	}
	hint := "Send a number. # picks."
	if first == 1 {
		hint = "Send a number or 4 5 for Dante canto 5. 0 next, 00 reread, ? help."
	}
	var rows, page string
	for n := first; n <= len(c.Books); n++ {
		footer := hint
		if n < len(c.Books) {
			footer += fmt.Sprintf(" #%d more.", n+1)
		}
		book := c.Books[n-1]
		title := strings.ReplaceAll(book.Title, "’", "'")
		line := fmt.Sprintf("%d %s\n", n, title)
		if sms.SegmentCount(rows+line+footer) > 1 {
			if page == "" {
				// Even a very long title has a short, selectable ASCII ID.
				return fmt.Sprintf("%d %s\n%s", n, book.ID, footer)
			}
			break
		}
		rows += line
		page = rows + footer
	}
	return page
}

func (c *Catalog) FindNumber(s string) *Book {
	for i := range c.Books {
		if s == fmt.Sprint(i+1) {
			return &c.Books[i]
		}
	}
	return c.Find(s)
}

func normalized(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(s)), " "))
}
