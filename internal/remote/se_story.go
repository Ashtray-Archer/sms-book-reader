package remote

import (
	"encoding/xml"
	"fmt"
	"strings"
)

type storyChapter struct {
	id         string
	paragraphs []string
}

// Read the standalone story selected in the catalog. Do not assume that every
// XHTML file is organized like this edition.
func parseSEStory(raw []byte, articleID string) (*document, error) {
	var volume struct {
		Stories []struct {
			ID       string         `xml:"id,attr"`
			Chapters []storyChapter `xml:"section"`
		} `xml:"body>article"`
	}
	if err := xml.Unmarshal(raw, &volume); err != nil {
		return nil, err
	}
	if len(volume.Stories) != 1 || volume.Stories[0].ID != articleID || len(volume.Stories[0].Chapters) == 0 {
		return nil, fmt.Errorf("expected one story with chapters for %q", articleID)
	}
	var doc document
	var body strings.Builder
	for i, chapter := range volume.Stories[0].Chapters {
		if chapter.id != fmt.Sprintf("%s-%d", articleID, i+1) || len(chapter.paragraphs) == 0 {
			return nil, fmt.Errorf("unexpected or empty story section %q", chapter.id)
		}
		section := fmt.Sprintf("Chapter %d", i+1)
		for _, paragraph := range chapter.paragraphs {
			if body.Len() != 0 {
				body.WriteString("\n\n")
			}
			for _, sentence := range literaryUnits(paragraph, body.Len(), false) {
				sentence.section = section
				doc.units = append(doc.units, sentence)
			}
			body.WriteString(paragraph)
		}
	}
	doc.body = body.String()
	return &doc, nil
}

// Letters can have paragraphs inside blockquotes and signatures inside
// footers. Visit each paragraph in place, keeping the order of inline text.
func (chapter *storyChapter) UnmarshalXML(decoder *xml.Decoder, start xml.StartElement) error {
	for _, attribute := range start.Attr {
		if attribute.Name.Local == "id" && attribute.Name.Space == "" {
			chapter.id = attribute.Value
		}
	}
	for {
		token, err := decoder.Token()
		if err != nil {
			return err
		}
		switch element := token.(type) {
		case xml.EndElement:
			if element.Name == start.Name {
				return nil
			}
		case xml.StartElement:
			switch element.Name.Local {
			case "section":
				return fmt.Errorf("nested section in %q", chapter.id)
			case "p":
				var paragraph seVerse
				if err := decoder.DecodeElement(&paragraph, &element); err != nil {
					return err
				}
				// EPUB uses word joiners and nonbreaking spaces for typesetting.
				text := strings.Join(strings.Fields(strings.ReplaceAll(paragraph.text, "\u2060", "")), " ")
				if text == "" {
					return fmt.Errorf("empty paragraph in %q", chapter.id)
				}
				chapter.paragraphs = append(chapter.paragraphs, text)
			}
		}
	}
}
