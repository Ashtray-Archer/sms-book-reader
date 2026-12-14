package remote

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

var grammarExamples = []struct{ body, want string }{
	{"Does he use it again?", "search-again"}, {"does it occur again", "search-again"},
	{"Does he use playa again?", "search\tplaya"}, {"¿Aparece PIÉLAGO de nuevo?", "search\tpiélago"},
	{"the second one in Italian?", "parallel\t2"}, {"Lee desde la segunda", "choose\t2"},
	{"read from the second one", "choose\t2"}, {"read from 0003", "choose\t3"},
	{"read from 0", "other"}, {"read from 10000", "other"}, {"read from +2", "other"},
	{"what does l’ACQUA mean", "word\tl'acqua"}, {"¿qué significa daisy-chain?", "word\tdaisy-chain"},
	{"Straße?", "word\tstraße"}, {"¿playa?", "word\tplaya"}, {"playa", "other"},
	{"who is talking about playa?", "other"}, {"playa-mar-?", "other"}, {"playa--mar?", "other"},
	{"Does the tide go out?", "other"}, {"what\u00a0does\u00a0playa\u00a0mean?", "word\tplaya"},
	{"what\u2009does\u2009playa\u2009mean?", "other"}, {"K?", "other"}, {"\t ¡Ÿ? \r\n", "word\tÿ"},
}

func resultRow(intent contextIntent) string {
	switch intent.Kind {
	case "choose", "parallel":
		return fmt.Sprintf("%s\t%d", intent.Kind, intent.Ordinal)
	case "word", "search":
		return intent.Kind + "\t" + intent.Word
	default:
		return intent.Kind
	}
}

func TestContextGrammar(t *testing.T) {
	for _, tc := range grammarExamples {
		if got := resultRow(parseContextIntent(tc.body)); got != tc.want {
			t.Errorf("%q: got %q, want %q", tc.body, got, tc.want)
		}
	}
}

// Opt in with the built Idriç executable when regenerating the grammar.
func TestContextGrammarMatchesIdric(t *testing.T) {
	binary := os.Getenv("SMS_READER_IDRIC")
	if binary == "" {
		t.Skip("set SMS_READER_IDRIC to the forward-reading executable")
	}
	run := func(args ...string) string {
		t.Helper()
		out, err := exec.Command(binary, args...).CombinedOutput()
		if err != nil {
			t.Fatalf("Idriç %q: %v: %s", args, err, out)
		}
		return string(out)
	}
	if run("grammar") != grammarText || run("ordinals") != ordinalText || run("references") != referenceText {
		t.Fatal("embedded reader grammar differs from compiled Idriç output")
	}
	check := func(body string) {
		t.Helper()
		if got, want := resultRow(parseContextIntent(body))+"\n", run("parse", body); got != want {
			t.Errorf("%q: Go %q, Idriç %q", body, got, want)
		}
	}
	for _, tc := range grammarExamples {
		check(tc.body)
	}
	for _, rule := range phraseRules {
		phrase := strings.NewReplacer("<word>", "playa", "<ordinal>", "second").Replace(strings.Join(rule.pattern, " "))
		check(phrase + "?")
	}
}
