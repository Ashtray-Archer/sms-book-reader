package remote

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func nostromoQuestionService(t *testing.T) *Service {
	t.Helper()
	raw, err := os.ReadFile("../../testdata/nostromo-vocabulary.txt")
	if err != nil {
		t.Fatal(err)
	}
	book := Book{ID: "nostromo", Title: "Nostromo", Author: "Joseph Conrad", Edition: "GITenberg excerpts", StartAfter: "CHAPTER ONE", SourceBlob: gitHash(raw)}
	dir := t.TempDir()
	if err := atomicWrite(filepath.Join(dir, "books", book.ID+"-"+book.SourceBlob+".txt"), raw); err != nil {
		t.Fatal(err)
	}
	return &Service{Catalog: &Catalog{Books: []Book{book}, byID: map[string]*Book{book.ID: &book}}, Texts: &Texts{CacheDir: dir}, Store: Store{Dir: dir}}
}

// Compare terms case-insensitively so typography and capitalization in the
// reply can change without weakening checks on meaning, source, or citation.
func requireReplyTerms(t *testing.T, got string, terms ...string) {
	t.Helper()
	for _, term := range terms {
		if !strings.Contains(strings.ToLower(got), strings.ToLower(term)) {
			t.Fatalf("missing %q in %q", term, got)
		}
	}
}

func TestNostromoDeliveredQuestions(t *testing.T) {
	r := nostromoQuestionService(t)
	say := func(question string) string { return send(t, r, "reader", "", question) }
	requireReplyTerms(t, say("read Nostromo"), "spring of fresh water")
	requireReplyTerms(t, say("spring?"), "ground", "Wiktionary")
	// An entry in a dictionary and a word in the book are insufficient:
	// this sender hasn't received the oleander passage.
	requireReplyTerms(t, say("oleander?"), "oleander", "recent passages")
	requireReplyTerms(t, say("go on"), "own gig", "steamers")
	requireReplyTerms(t, say("go on"), "lightermen", "Capataz")
	requireReplyTerms(t, say("go on"), "because of his aloofness")
	place := say("where")
	r = &Service{Catalog: r.Catalog, Texts: &Texts{CacheDir: r.Store.Dir}, Store: r.Store}

	// These word? forms and the grog question are recorded in reader issue #5.
	// Two intervening passages and a server restart separate "gig?" from its boat.
	boat := send(t, r, "reader", "late-gig", "gig?")
	requireReplyTerms(t, boat, "gig", "boat", "Wiktionary")
	requireReplyTerms(t, say("capataz?"), "foreman", "Wiktionary")
	reply := say("Does his aloofness mean he won’t drink grog with the men?")
	requireReplyTerms(t, reply, "grog", "chapter two")
	if strings.Contains(reply, "Wiktionary") {
		t.Fatalf("inference became a dictionary entry: %q", reply)
	}
	if got := send(t, r, "reader", "late-gig", "gig?"); got != boat {
		t.Fatalf("delivery retry changed the original lookup: %q", got)
	}
	if got := say("where"); got != place {
		t.Fatalf("aside changed reading place from %q to %q", place, got)
	}
	requireReplyTerms(t, say("go on"), "jocular remarks")
	requireReplyTerms(t, say("go on"), "rich contralto")
	requireReplyTerms(t, say("contralto?"), "contralto", "no sourced gloss")
	requireReplyTerms(t, say("go on"), "sepulchral note")
	requireReplyTerms(t, say("note?"), "voice", "Wiktionary")
	requireReplyTerms(t, say("go on"), "gentle shudder")
	// Normalized from the reader’s question about Luis’s reaction, rather
	// than a verbatim transcription of the December discussion.
	reaction := say("Why does Luis shudder when he hears that sepulchral note?")
	requireReplyTerms(t, reaction, "chapter three", "shudder")
	if strings.Contains(reaction, "Wiktionary") {
		t.Fatalf("the question about Luis received a dictionary entry: %q", reaction)
	}
	requireReplyTerms(t, say("go on"), "eyes would remain closed")
	requireReplyTerms(t, say("sepulchral?"), "tomb", "Wiktionary")
	requireReplyTerms(t, say("go on"), "Vecchio")
	requireReplyTerms(t, say("vecchio?"), "old man", "Wiktionary")
	requireReplyTerms(t, say("go on"), "oleander hedges")
	requireReplyTerms(t, say("oleander?"), "shrub", "Wiktionary")
	for _, question := range []string{"what does it look like?", "picture of an oleander?"} {
		reply := say(question)
		requireReplyTerms(t, reply, "oleander", "http")
		if strings.Contains(reply, "Wiktionary") {
			t.Fatalf("visual request %q became a dictionary entry: %q", question, reply)
		}
	}
	requireReplyTerms(t, say("go on"), "his arms were not folded")
}

func TestNostromoSuggestionScope(t *testing.T) {
	r := nostromoQuestionService(t)
	say := func(body string) string { return send(t, r, "reader", "", body) }
	opening := say("read Nostromo")
	place := say("where")
	here := say("words here")
	requireReplyTerms(t, here, "wordfreq")
	for _, outside := range []string{"oleander", "capataz", "sepulchral", "vecchio", "gig"} {
		if strings.Contains(strings.ToLower(here), outside) {
			t.Fatalf("suggested %q from outside the delivered passage: %q", outside, here)
		}
	}
	broader := say("words chapters 1-4")
	requireReplyTerms(t, broader, "chapter", "wordfreq")
	summary, _, _ := strings.Cut(broader, "\n")
	_, list, found := strings.Cut(summary, ": ")
	beyondOpening := false
	if found {
		for _, word := range strings.Split(list, ", ") {
			if word != "" && !strings.Contains(searchable(opening), searchable(word)) {
				beyondOpening = true
			}
		}
	}
	if !beyondOpening {
		t.Fatalf("chapter suggestions offered nothing beyond the opening page: %q", broader)
	}
	requireReplyTerms(t, say("vecchio?"), "vecchio", "recent passages")
	if got := say("where"); got != place {
		t.Fatalf("suggestions changed the bookmark: %q", got)
	}
	requireReplyTerms(t, say("go on"), "own gig")
}
