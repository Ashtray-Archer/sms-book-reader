package remote

import (
	"encoding/xml"
	"fmt"
	"slices"
	"strings"
)

type seVerse struct {
	text     string
	indented bool
}

// A line may contain italicized words or an endnote marker, including a marker
// between a word and its punctuation. Keep inline text in document order.
func (line *seVerse) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	for _, a := range start.Attr {
		if a.Name.Local == "class" {
			line.indented = slices.Contains(strings.Fields(a.Value), "i1")
		}
	}
	var text strings.Builder
	depth := 1
	for {
		t, err := d.Token()
		if err != nil {
			return err
		}
		switch v := t.(type) {
		case xml.StartElement:
			if isEndnoteMarker(v) {
				if err := d.Skip(); err != nil {
					return err
				}
			} else {
				depth++
			}
		case xml.CharData:
			text.Write(v)
		case xml.EndElement:
			depth--
			if depth == 0 {
				line.text = text.String()
				return nil
			}
		}
	}
}

func isEndnoteMarker(element xml.StartElement) bool {
	if element.Name.Local == "a" {
		for _, a := range element.Attr {
			if a.Name.Space == "http://www.idpf.org/2007/ops" && a.Name.Local == "type" {
				return slices.Contains(strings.Fields(a.Value), "noteref")
			}
		}
	}
	return false
}

func parseSEInferno(raw []byte, volumeID string) (*document, error) {
	var volume struct {
		Body struct {
			ID       string `xml:"id,attr"`
			Sections []struct {
				ID    string    `xml:"id,attr"`
				Lines []seVerse `xml:"p>span"`
			} `xml:"section"`
		} `xml:"body>section"`
	}
	if err := xml.Unmarshal(raw, &volume); err != nil {
		return nil, err
	}
	if volume.Body.ID != volumeID {
		return nil, fmt.Errorf("expected volume %q", volumeID)
	}

	var doc document
	var body strings.Builder
	canto := 0
	for _, section := range volume.Body.Sections {
		if !strings.HasPrefix(section.ID, volumeID+"-canto-") {
			continue
		}
		canto++
		if section.ID != fmt.Sprintf("%s-canto-%d", volumeID, canto) || len(section.Lines) == 0 || section.Lines[0].indented {
			return nil, fmt.Errorf("missing canto or opening verse at %q", section.ID)
		}
		name := fmt.Sprintf("Canto %d", canto)
		for i, line := range section.Lines {
			if strings.TrimSpace(line.text) == "" {
				return nil, fmt.Errorf("%s has empty verse %d", name, i+1)
			}
			// Longfellow's tercets begin flush left. The last line of each
			// canto stands on its own and carries its own verse number.
			if !line.indented {
				if body.Len() > 0 {
					body.WriteString("\n\n")
				}
				doc.units = append(doc.units, unit{span: span{Start: body.Len()}, section: name, firstVerse: i + 1, standalone: true})
			} else {
				body.WriteByte('\n')
			}
			body.WriteString(line.text)
			u := &doc.units[len(doc.units)-1]
			u.End, u.lastVerse = body.Len(), i+1
		}
	}
	if canto == 0 {
		return nil, fmt.Errorf("%s has no cantos", volumeID)
	}
	doc.body = body.String()
	return &doc, nil
}
