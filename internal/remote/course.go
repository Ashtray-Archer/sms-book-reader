package remote

import (
	"embed"
	"fmt"
	"strings"

	"github.com/isomorphisms/sms-book-reader/internal/sms"
)

//go:embed oberlin/*.txt
var courseFiles embed.FS

const courseHelp = "33 guide, 34 texts. 33 1-28 lessons, 33 91/92/93 papers. Try 34 1 for Descartes. 0 next 00 repeat 000 back WHERE place 1 SMS short."

// # introduces a numbered section. Each ordinary line is one short prompt.
// > introduces a source paragraph, read with the usual sentence boundaries.
// Both use the reader's normal byte offsets, word index and saved pages.
func parseCourse(source, opening string) (*document, error) {
	doc := &document{}
	var body strings.Builder
	var section string
	seen := make(map[string]bool)
	sectionStart := 0
	for i, line := range strings.Split(source, "\n") {
		if line == "" {
			continue
		}
		if label, ok := strings.CutPrefix(line, "# "); ok {
			key, title, _ := strings.Cut(label, " ")
			if !decimal(key) || title == "" || seen[key] ||
				(section == "" && label != opening) || (section != "" && len(doc.units) == sectionStart) {
				return nil, fmt.Errorf("invalid course section at line %d", i+1)
			}
			seen[key] = true
			section, sectionStart = label, len(doc.units)
			continue
		}
		text, prose := strings.CutPrefix(line, "> ")
		if section == "" || text == "" || text != strings.TrimSpace(text) || (!prose && sms.SegmentCount(text) != 1) {
			return nil, fmt.Errorf("invalid course passage at line %d", i+1)
		}
		if body.Len() != 0 {
			body.WriteString("\n\n")
		}
		start := body.Len()
		body.WriteString(text)
		if !prose {
			doc.units = append(doc.units, unit{span: span{start, body.Len()}, section: section, standalone: true})
			continue
		}
		units := literaryUnits(text, start, false)
		for j := range units {
			units[j].section = section
			// Keep paragraph numbers and dialogue speakers with their words.
			tag := text[units[j].Start-start : units[j].End-start]
			if j+1 < len(units) && strings.HasSuffix(tag, ".") && (decimal(strings.TrimSuffix(tag, ".")) ||
				tag == "HYL." || tag == "PHIL." || tag == "PHILONOUS." || tag == "HYLAS.") {
				units[j].joinsNext = true
			}
		}
		doc.units = append(doc.units, units...)
	}
	if len(doc.units) == sectionStart {
		return nil, fmt.Errorf("empty course or final section")
	}
	doc.body = body.String()
	return doc, nil
}
