package remote

import (
	_ "embed"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// English wordfreq centibel buckets for forms in the catalog's Nostromo.
// Unlisted forms (-1) have no measured frequency. Other absent spellings
// are outside the projection entirely. See examples/vocabulary-ranking.
//
//go:embed nostromo_frequency.tsv
var nostromoFrequency string

var frequencyByForm = sync.OnceValue(func() map[string]int {
	forms := make(map[string]int)
	for _, line := range strings.Split(strings.TrimSpace(nostromoFrequency), "\n") {
		bucket, terms, ok := strings.Cut(line, "\t")
		value, err := strconv.Atoi(bucket)
		if !ok || err != nil {
			panic("invalid embedded Nostromo frequency table")
		}
		for _, term := range strings.Fields(terms) {
			forms[term] = value
		}
	}
	return forms
})

type rankedForm struct {
	word   string
	bucket int
}

// Stable ties follow first appearance. Unknown counts do not acquire an
// arbitrarily large rarity score. Keep at most one unlisted form separately.
func (d *document) uncommonWords(p span) ([]rankedForm, string) {
	counts := frequencyByForm()
	seen := make(map[string]bool)
	var known []rankedForm
	var unlisted string
	for hit := range d.sourceWords(p) {
		word := d.body[hit.Start:hit.End]
		key := strings.ToLower(canonicalApostrophe(word))
		freq, covered := counts[key]
		if !covered || seen[key] {
			continue
		}
		seen[key] = true
		if freq >= 0 {
			known = append(known, rankedForm{word, freq})
		} else if unlisted == "" {
			unlisted = word
		}
	}
	sort.SliceStable(known, func(i, j int) bool { return known[i].bucket > known[j].bucket })
	return known, unlisted
}

func (d *document) openingFour() (span, bool) {
	sections := []string{"CHAPTER ONE", "CHAPTER TWO", "CHAPTER THREE", "CHAPTER FOUR"}
	i := -1
	var window span
	for _, u := range d.units {
		if i < 0 || u.section != sections[i] {
			if i == len(sections)-1 {
				break
			}
			i++
			if u.section != sections[i] {
				return span{}, false
			}
			if i == 0 {
				window.Start = u.Start
			}
		}
		window.End = u.End
	}
	return window, i == len(sections)-1
}

func (d *document) vocabularySuggestions(b *Book, focus span, openingFour bool) string {
	if b.ID != "nostromo" {
		return "The English frequency list covers Nostromo. You can ask about a word in this edition with word?."
	}
	scope := "here"
	if openingFour {
		var ok bool
		focus, ok = d.openingFour()
		if !ok {
			return "This copy does not contain all four opening chapters."
		}
		scope = "in chapters 1–4"
	}
	if !d.valid(focus) {
		return "Read a passage first, or ask for words in chapters 1–4."
	}
	known, unlisted := d.uncommonWords(focus)
	if len(known) == 0 && unlisted == "" {
		return "No frequency data for these spellings."
	}
	var words []string
	for _, f := range known[:min(len(known), 3)] {
		words = append(words, f.word)
	}
	out := "Words " + scope + " (wordfreq)"
	if len(words) > 0 {
		out += ": " + strings.Join(words, ", ")
	}
	if unlisted != "" {
		out += "\nUnlisted: " + unlisted
	}
	return out
}
