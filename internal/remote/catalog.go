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
	Edition    string   `json:"edition,omitempty"`
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	Author     string   `json:"author"`
	Aliases    []string `json:"aliases"`
	SourceURL  string   `json:"source_url"`
	SourceBlob string   `json:"source_git_blob_sha1"`
	StartAfter string   `json:"start_after"`
	SourcePage string   `json:"source_page"`
	Format     string   `json:"format,omitempty"`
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
	if len(books) == 0 || len(books) > 30 {
		return nil, errors.New("expected 1-30 catalog books")
	}
	c := &Catalog{Books: books, byID: make(map[string]*Book)}
	for i := range books {
		b := &c.Books[i]
		if !safeBookID.MatchString(b.ID) || b.Title == "" || b.Author == "" ||
			!gitBlobID.MatchString(b.SourceBlob) || b.StartAfter == "" || c.byID[b.ID] != nil {
			return nil, fmt.Errorf("incomplete/duplicate catalog entry %q", b.ID)
		}
		if b.Format != "" && b.Format != "aranda-infierno" && b.Format != "se-inferno" {
			return nil, fmt.Errorf("unknown text format for %q", b.ID)
		}
		u, err := url.Parse(b.SourceURL)
		if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" ||
			(u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "127.0.0.1" || u.Hostname() == "localhost"))) {
			return nil, fmt.Errorf("invalid source URL for %q", b.ID)
		}
		c.byID[b.ID] = b
	}
	return c, nil
}

func (c *Catalog) Find(s string) *Book {
	s = normalized(s)
	for i := range c.Books {
		b := &c.Books[i]
		if s == normalized(b.ID) || s == normalized(b.Title) {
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
	return c.listFrom(1)
}

// #5 lists the shelf starting at book 5. The address is independent of a
// reader's bookmark, so opening a shelf page never changes what 0 advances.
func (c *Catalog) listFrom(first int) string {
	if first < 1 || first > len(c.Books) {
		first = 1
	}
	hint := "Send a number. # first page."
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
