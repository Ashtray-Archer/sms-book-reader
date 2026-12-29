package remote

import (
	"fmt"
	"slices"
	"strings"
)

// Only an explicit request for a list enters the ranker. The ordinary
// passage and a named word question never consult a frequency threshold.
func vocabularyRequest(cmd string) (action, string, bool) {
	switch cmd {
	case "words", "words here", "uncommon words", "uncommon words here", "uncommon words in this passage":
		return suggestWords, "here", true
	case "words chapters 1-4", "words chapters 1–4", "words first four chapters",
		"uncommon words in the first four chapters", "uncommon words in the opening four chapters",
		"what are the uncommon words in the first four chapters":
		return suggestWords, "opening four", true
	case "what does it look like", "what does that look like", "picture", "show me a picture":
		return pictureRequest, "", true
	}
	var term string
	switch {
	case strings.HasPrefix(cmd, "what does ") && strings.HasSuffix(cmd, " look like"):
		term = strings.TrimSuffix(strings.TrimPrefix(cmd, "what does "), " look like")
	default:
		for _, prefix := range []string{"show me a picture of ", "a picture of ", "picture of ", "photo of "} {
			if tail, ok := strings.CutPrefix(cmd, prefix); ok {
				term = tail
				break
			}
		}
	}
	if term != "" {
		for _, article := range []string{"an ", "a ", "the "} {
			term = strings.TrimPrefix(term, article)
		}
		return pictureRequest, term, true
	}
	for _, prefix := range []string{"define ", "what is a ", "what is an ", "what's a ", "what's an "} {
		if term, ok := strings.CutPrefix(cmd, prefix); ok && wholeWord(term) {
			return wordQuestion, term, true
		}
	}
	return 0, "", false
}

func (d *document) studyReply(b *Book, st *State, mark bookmark, act action, question string) string {
	recent := d.deliveredPassages(mark)
	switch act {
	case pictureRequest:
		if question == "" {
			if st.Topic == nil || st.Topic.referent() != "discussed" || st.Topic.Results != nil {
				return "Which word would you like a picture of?"
			}
			question = st.Topic.Word
			origin := st.Topic.wordWindow()
			contained := slices.ContainsFunc(recent, func(p span) bool {
				return p.Start <= origin.Start && origin.End <= p.End
			})
			if !contained || !d.hasPassage(origin) {
				st.Topic = nil
				return "Which word would you like a picture of?"
			}
			recent = []span{origin}
		}
		if uses := d.recentUses(b, recent, question); len(uses) > 0 {
			use := uses[0]
			word := d.body[use.Hit.Start:use.Hit.End]
			st.Topic = &wordTopic{Book: b.ID, Source: b.SourceBlob, Page: mark.Page, Focus: mark.focus(), Origin: &use.Passage, Word: word}
			if strings.EqualFold(word, "oleander") {
				return "Oleander. Long, narrow leaves and clusters of flowers. Botanical plate from Hortus Malabaricus: https://commons.wikimedia.org/wiki/File:Nerium_oleander00.jpg"
			}
			return fmt.Sprintf("I have no illustration for “%s”.", word)
		}
		st.Topic = nil
		return "Which word in your recent passages would you like a picture of?"
	case suggestWords:
		st.Topic = nil
		// An expressly requested chapter range may include unread material.
		if question == "opening four" {
			return d.vocabularySuggestions(b, span{}, true)
		}
		focus := mark.focus()
		for _, p := range recent {
			view := span{max(p.Start, focus.Start), min(p.End, focus.End)}
			if view.Start < view.End {
				return d.vocabularySuggestions(b, view, false)
			}
		}
		return "Send AGAIN to see the passage, then WORDS HERE."
	default:
		st.Topic = nil
		return d.passageReading(b, recent, question)
	}
}

// Short editorial readings for two documented questions. Each requires the
// relevant lines from the active edition in this reader's delivery history.
func (d *document) passageReading(b *Book, recent []span, question string) string {
	if b.ID == "nostromo" {
		for _, p := range recent {
			seen := d.body[p.Start:p.End]
			if strings.Contains(question, "aloofness") && strings.Contains(question, "grog") &&
				strings.Contains(seen, "the more to be feared because of his aloofness") {
				return d.reference(b, p) + "\nThe men fear the distance their foreman keeps. That makes even a joke from him a surprise. Whether he would drink grog with them is left open."
			}
			if strings.Contains(question, "shudder") && strings.Contains(question, "luis") &&
				strings.Contains(seen, "to let a gentle shudder run down his spine") {
				return d.reference(b, p) + "\n“Let a gentle shudder run down his spine” gives Luis a part in the sensation. The pause in his sweeping leaves room for pleasure as well as fear."
			}
		}
	}
	return "No reading note answers that passage question. AGAIN rereads the passage. GO ON continues."
}
