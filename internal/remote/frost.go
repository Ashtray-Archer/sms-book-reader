package remote

import (
	"crypto/sha256"
	"encoding/xml"
	"fmt"
	"strings"
)

// Each span is a displayed line. A verse shared by two speakers can occupy
// two lines in this edition. Keep the paragraph breaks between speeches.
type sePoem struct {
	ID         string `xml:"id,attr"`
	Paragraphs []struct {
		Lines []seVerse `xml:"span"`
	} `xml:"p"`
}

func parseSEPoem(raw []byte, articleID string) (*document, error) {
	var collection struct {
		Articles []sePoem `xml:"body>article"`
	}
	if err := xml.Unmarshal(raw, &collection); err != nil {
		return nil, err
	}
	var selected *sePoem
	for i := range collection.Articles {
		if collection.Articles[i].ID == articleID {
			if selected != nil {
				return nil, fmt.Errorf("duplicate poem %q", articleID)
			}
			selected = &collection.Articles[i]
		}
	}
	if selected == nil || articleID != "the-death-of-the-hired-man" {
		return nil, fmt.Errorf("missing or unsupported poem %q", articleID)
	}
	return selected.hiredManPassages()
}

func (poem *sePoem) hiredManPassages() (*document, error) {
	text, lines := poem.displayLines()

	// These stops are editorial. Break long speeches at completed thoughts,
	// keeping both definitions of home (122–125) and the final exchange together.
	// A changed transcription needs a fresh reading before reusing the stops.
	ends := [...]int{
		5, 10, 14, 18, 21, 24, 30, 32, 39, 44, 50, 56, 60, 64, 67, 73,
		76, 80, 84, 87, 90, 95, 98, 101, 105, 107, 113, 115, 121, 125,
		128, 132, 136, 140, 144, 149, 152, 156, 160, 162, 166, 171, 175,
	}
	const textSHA256 = "ee2406795ea77927d8ae9f40fc0c2a4778c31c603e44ac195c824eb883797edc"
	if len(lines) != ends[len(ends)-1] || fmt.Sprintf("%x", sha256.Sum256([]byte(text))) != textSHA256 {
		return nil, fmt.Errorf("unexpected text or line breaks in %q", poem.ID)
	}
	doc := &document{body: text}
	first := 1
	for _, last := range ends {
		doc.units = append(doc.units, unit{
			span:       span{lines[first-1].Start, lines[last-1].End},
			firstVerse: first,
			lastVerse:  last,
			section:    "Robert Frost",
			standalone: true,
		})
		first = last + 1
	}
	return doc, nil
}

func (poem *sePoem) displayLines() (string, []span) {
	var body strings.Builder
	var lines []span
	for i, paragraph := range poem.Paragraphs {
		if i != 0 {
			body.WriteString("\n\n")
		}
		for j, line := range paragraph.Lines {
			if j != 0 {
				body.WriteByte('\n')
			}
			start := body.Len()
			body.WriteString(line.text)
			lines = append(lines, span{start, body.Len()})
		}
	}

	return body.String(), lines
}
