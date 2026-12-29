package remote

// Editorial paraphrases of the linked Wiktionary entries, CC BY-SA 4.0.
// The singular and plural forms refer to the same dated entry.
var lightermanDefinition = readingDefinition{"90587623#English", []cuedSense{
	{"", "Someone who works on a lighter, a boat used to move cargo to or from a ship."},
}}

var miradorDefinition = readingDefinition{"93089728#English", []cuedSense{
	{"", "A lookout tower built to give a wide view of the surroundings."},
}}

var matreroDefinition = readingDefinition{"89764661#Spanish", []cuedSense{
	{"", "As a Spanish noun, a bandit or outlaw."},
}}

var additionalNostromoDefinitions = map[string]readingDefinition{
	"lighterman": lightermanDefinition,
	"lightermen": lightermanDefinition,
	"mirador":    miradorDefinition,
	"miradors":   miradorDefinition,
	"matrero":    matreroDefinition,
	"matreros":   matreroDefinition,
	"cupola": {"95437322#English", []cuedSense{
		{"", "In architecture, a dome rising above the roof of a building."},
	}},
	"jetty": {"95637992#English", []cuedSense{
		{"wooden bay pier harbour harbor ship shore crane boat moored wharf stern gig", "A landing place that extends from shore into the water."},
		{"hairs hair lip beard eyebrows eyelashes", "Jet-black in color. This is an older use of the adjective."},
	}},
	"intendencia": {"https://es.wiktionary.org/wiki/Special:PermanentLink/6343248#Español", []cuedSense{
		{"windows window rooms room upstairs furniture building doors", "Spanish for the government offices where an intendente, a local administrator, works."},
		{"jurisdiction district region territory", "A district governed by an intendente, or local administrator."},
	}},
	"execrated": {"91125506#English", []cuedSense{
		{"", "Bitterly hated or denounced."},
	}},
}
