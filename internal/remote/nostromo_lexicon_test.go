package remote

import "testing"

// These keypad forms normalize the reader's recorded vocabulary list. Excerpts
// come from the same GITenberg text as testdata/nostromo-vocabulary.txt.
// "Jetty hairs" occurs in Part Second, chapter four. The brief follow-up page
// in each test is synthetic and moves the excerpt into the reader's history.
func TestNostromoMoreReaderWords(t *testing.T) {
	for _, tc := range []struct{ query, excerpt, gloss, revision string }{
		{"lighterman?", "Company’s body of lightermen, held the jetty", "cargo", "90587623"},
		{"mirador?", "a great cupola, gleams of white miradors", "lookout", "93089728"},
		{"cupola?", "a great cupola, gleams of white miradors", "dome", "95437322"},
		{"jetty?", "the square blunt end of the wooden jetty", "landing place", "95637992"},
		{"jetty?", "A few jetty hairs hung sparsely from his upper lip", "jet-black", "95637992"},
		{"intendencia?", "smashing the windows of the Intendencia", "government offices", "es.wiktionary.org/wiki/Special:PermanentLink/6343248"},
		{"execrated?", "the Dictator was execrated by the populace", "hated", "91125506"},
		{"matrero?", "ladrones and matreros, thieves and murderers", "outlaw", "89764661"},
	} {
		t.Run(tc.query, func(t *testing.T) {
			r := wordUseServiceForBook(t, "nostromo", "Nostromo", tc.excerpt, "They waited.")
			send(t, r, "reader", "", "read Nostromo")
			send(t, r, "reader", "", "go on")
			requireReplyTerms(t, send(t, r, "reader", "", tc.query), tc.gloss, tc.revision)
		})
	}
}
