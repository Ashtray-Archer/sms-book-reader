package remote

import "strings"

// Short editorial glosses checked against the linked Wiktionary revisions.
// Sources: Wiktionary contributors, CC BY-SA 4.0
// (https://creativecommons.org/licenses/by-sa/4.0/). The glosses are
// paraphrases. Cue words are local editorial choices, not corpus statistics.
type readingDefinition struct {
	revision string
	senses   []cuedSense
}

type cuedSense struct {
	cues  string
	gloss string
}

var readingDefinitions = map[string]readingDefinition{
	"gig": {"92137987#English", []cuedSense{
		{"boat boats ship ships steamer steamers jetty stern oars oarsmen rowed port harbour harbor ashore", "A small boat used to carry people between a ship and the shore."},
		{"horse pony carriage harness reins wheels drove", "A light two-wheeled carriage for one horse."},
		{"band guitarist musicians concert venue stage played", "An engagement for a musician or other performer."},
	}},
	"vecchio":    {"93336018#Italian", []cuedSense{{"", "Italian for old. As a noun or form of address, it means old man."}}},
	"oleander":   {"96019387#English", []cuedSense{{"", "A flowering evergreen shrub with long, narrow leaves."}}},
	"sepulchral": {"93594836#English", []cuedSense{{"", "Suggesting a tomb. A sepulchral voice sounds hollow or solemn."}}},
	"capataz":    {"93738184#Spanish", []cuedSense{{"", "Spanish for a foreman, the person supervising a crew."}}},
	"note": {"95800395#English", []cuedSense{
		{"voice vibrating sounded sang sepulchral tone", "A sound or tone, here a quality of the voice."},
		{"paper wrote written desk scribbled envelope", "A short written message."},
	}},
	"spring": {"95937435#English", []cuedSense{
		{"water fresh drink drank stream", "A place where water flows naturally out of the ground."},
		{"winter summer flowers season march april", "The season between winter and summer."},
	}},
}

// A unique supported sense can answer. Abstain on missing cues or ties.
// Match whole words so “ownership” cannot supply the nautical cue “ship”.
func readingSense(word, context string) (definition, source string) {
	key := strings.ToLower(word)
	entry, ok := readingDefinitions[key]
	if !ok {
		entry, ok = additionalNostromoDefinitions[key]
		if !ok {
			return "", ""
		}
	}
	words := searchable(context)
	bestScore := 0
	for _, sense := range entry.senses {
		if sense.cues == "" {
			definition = sense.gloss
			break
		}
		score := 0
		for _, cue := range strings.Fields(sense.cues) {
			if strings.Contains(words, searchable(cue)) {
				score++
			}
		}
		if score == bestScore {
			definition = ""
		} else if score > bestScore {
			definition, bestScore = sense.gloss, score
		}
	}
	if definition == "" {
		return "", ""
	}
	url := entry.revision
	if !strings.HasPrefix(url, "https://") {
		url = "https://en.wiktionary.org/wiki/Special:PermanentLink/" + url
	}
	return definition, "Wiktionary contributors: " + url
}
