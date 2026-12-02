package remote

import (
	_ "embed"
	"strconv"
	"strings"
)

// The Idriç resolver emits the phrase patterns, ordinal spellings and pronoun
// decisions. The standard reader binary carries these tables.
//
//go:embed reader_grammar.tsv
var grammarText string

//go:embed reader_ordinals.tsv
var ordinalText string

//go:embed reader_references.tsv
var referenceText string

type contextIntent struct {
	Kind    string
	Word    string
	Ordinal int
}

type phraseRule struct {
	kind    string
	pattern []string
}

var phraseRules = func() []phraseRule {
	var rules []phraseRule
	for _, line := range strings.Split(strings.TrimSpace(grammarText), "\n") {
		kind, pattern, ok := strings.Cut(line, "\t")
		if !ok || pattern == "" {
			panic("invalid embedded reading grammar")
		}
		rules = append(rules, phraseRule{kind, strings.Fields(pattern)})
	}
	return rules
}()

func readingTable(tsv string) map[string]string {
	rows := make(map[string]string)
	for _, line := range strings.Split(strings.TrimSpace(tsv), "\n") {
		key, value, ok := strings.Cut(line, "\t")
		if !ok || key == "" || value == "" || rows[key] != "" {
			panic("invalid embedded reader table")
		}
		rows[key] = value
	}
	return rows
}

var namedOrdinals = readingTable(ordinalText)
var referenceDecisions = readingTable(referenceText)

func readingOrdinal(s string) int {
	if number, ok := namedOrdinals[s]; ok {
		s = number
	}
	if len(s) == 0 || len(s) > 4 || strings.Trim(s, "0123456789") != "" {
		return 0
	}
	n, _ := strconv.Atoi(s)
	return n
}

func readingWord(s string) bool {
	letterBefore := false
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'à' && r <= 'ö', r >= 'ø' && r <= 'ÿ', r == 'ß':
			letterBefore = true
		case (r == '\'' || r == '-') && letterBefore:
			letterBefore = false
		default:
			return false
		}
	}
	return letterBefore
}

func (r phraseRule) match(tokens []string, question bool) (contextIntent, bool) {
	if len(r.pattern) != len(tokens) || (r.kind == "word-question" && !question) {
		return contextIntent{}, false
	}
	intent := contextIntent{Kind: r.kind}
	if intent.Kind == "word-question" {
		intent.Kind = "word"
	}
	for i, pattern := range r.pattern {
		token := tokens[i]
		switch pattern {
		case "<word>":
			if !readingWord(token) {
				return contextIntent{}, false
			}
			intent.Word = token
		case "<ordinal>":
			intent.Ordinal = readingOrdinal(token)
			if intent.Ordinal == 0 {
				return contextIntent{}, false
			}
		default:
			if pattern != token {
				return contextIntent{}, false
			}
		}
	}
	return intent, true
}

// These character classes match the pinned Idriç prelude and the grammar's
// Latin-1 normalization. Edition text retains its original characters.
func phraseSpace(r rune) bool {
	return r == ' ' || (r >= '\t' && r <= '\r') || r == '\u00a0'
}

func phraseLower(r rune) rune {
	switch {
	case r >= 'A' && r <= 'Z', r >= 'À' && r <= 'Ö', r >= 'Ø' && r <= 'Þ':
		return r + 32
	case r == 'Ÿ':
		return 'ÿ'
	case r == '’':
		return '\''
	default:
		return r
	}
}

func parseContextIntent(body string) contextIntent {
	s := strings.TrimFunc(body, phraseSpace)
	question := strings.HasSuffix(s, "?")
	s = strings.TrimRight(strings.TrimLeft(s, "¿¡"), ".!?")
	tokens := strings.FieldsFunc(strings.Map(phraseLower, s), phraseSpace)
	for _, rule := range phraseRules {
		if intent, ok := rule.match(tokens, question); ok {
			return intent
		}
	}
	return contextIntent{Kind: "other"}
}
