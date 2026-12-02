package remote

import (
	"context"
	"strings"
	"testing"
)

func TestOrdinalItalianUsesDiscussedOccurrences(t *testing.T) {
	r, src, _ := testService(t)
	defer src.Close()
	say := func(body string) string { return send(t, r, "reader", "", body) }
	say("read Infierno")
	saved := say("next")
	preview := say("show me canto I, verses 22–30")
	gloss := say("playa?")
	if !strings.Contains(gloss, "orilla") || !strings.Contains(gloss, "ladera") {
		t.Fatal(gloss)
	}
	const first = "E come quei che con lena affannata,\nuscito fuor del pelago a la riva,\nsi volge a l’acqua perigliosa e guata,\n\ncosì l’animo mio, ch’ancor fuggiva,\nsi volse a retro a rimirar lo passo\nche non lasciò già mai persona viva."
	const second = "Poi ch’èi posato un poco il corpo lasso,\nripresi via per la piaggia diserta,\nsì che ’l piè fermo sempre era ’l più basso."
	if got := say("the first one in Italian?"); got != first {
		t.Fatal(got)
	}
	r = &Service{Catalog: r.Catalog, Texts: &Texts{CacheDir: r.Store.Dir}, Store: r.Store}
	if got := say("the second one in Italian?"); got != second {
		t.Fatal(got)
	}
	if got := say("the first one in Italian?"); got != first {
		t.Fatal("successive Italian lookups lost their Spanish antecedent", got)
	}
	if got := say("the third one in Italian?"); !strings.Contains(got, "no occurrence 3") {
		t.Fatal(got)
	}
	_, spanish, _ := strings.Cut(preview, "\n\n")
	if got := say("00"); got != spanish {
		t.Fatal("Italian lookup replaced the preview", got)
	}
	if got := say("back"); got != saved {
		t.Fatal("Italian lookup moved the reading place", got)
	}
	if got := say("the second one in Italian?"); !strings.Contains(got, "Which word") {
		t.Fatal("the earlier preview supplied an occurrence", got)
	}
}

func TestOrdinalItalianNeedsAnActiveWordDiscussion(t *testing.T) {
	r, src, _ := testService(t)
	defer src.Close()
	say := func(body string) string { return send(t, r, "reader", "", body) }
	say("read Infierno")
	say("canto I, verses 22–30")
	say("playa?")
	say("ladera?") // A gloss alias, absent from the displayed Aranda text.
	if got := say("the first one in Italian?"); !strings.Contains(got, "Which word") {
		t.Fatal("an alias borrowed the previous word's occurrence", got)
	}
	say("playa?")
	say("does playa occur again?")
	if got := say("the first one in Italian?"); !strings.Contains(got, "Which word") {
		t.Fatal("forward results supplied the wrong antecedent", got)
	}
	say("canto II")
	say("atmósfera?")
	if got := say("the first one in Italian?"); !strings.Contains(got, "No aligned Italian") {
		t.Fatal("another canto supplied the Italian", got)
	}
	if got := say("does he use it again?"); !strings.Contains(got, "No later uses of “atmósfera”") {
		t.Fatal("an unavailable Italian translation made the edition ambiguous", got)
	}
	say("read Nostromo")
	say("indigo?")
	if got := say("the first one in Italian?"); !strings.Contains(got, "one edition of Nostromo") {
		t.Fatal(got)
	}
}

func TestOrdinalItalianNeedsFullAlignment(t *testing.T) {
	r, src, _ := testService(t)
	defer src.Close()
	b := r.Catalog.byID["infierno"]
	d, err := r.Texts.load(context.Background(), b)
	if err != nil {
		t.Fatal(err)
	}
	p, ok := d.lookupCanto("canto i, vv. 28-30")
	if !ok {
		t.Fatal("missing test passage")
	}
	p.Start += len("Después de ")
	if got, translated := d.wordParallel(b, p, "playa", 1); translated || !strings.Contains(got, "part of an alignment") {
		t.Fatal(got)
	}
}

func TestSearchAfterShowingAnotherEdition(t *testing.T) {
	r, src, _ := testService(t)
	defer src.Close()
	say := func(body string) string { return send(t, r, "reader", "", body) }
	say("read Infierno")
	say("canto i, vv. 22-30")
	for _, show := range []string{"the second one in Italian?", "IT", "compare translations", "OTRA"} {
		say("playa?")
		say(show)
		if got := say("does he use it again?"); !strings.Contains(got, "Aranda y Sanjuán") || !strings.Contains(got, "find playa ahead") {
			t.Fatalf("after %q: %s", show, got)
		}
		if got := say("find playa ahead"); !strings.Contains(got, "No later uses of “playa”") {
			t.Fatal("explicit primary-edition search failed", got)
		}
	}
	say("playa?")
	say("the first one in Italian?")
	say("playa?")
	if got := say("does he use it again?"); !strings.Contains(got, "No later uses of “playa”") {
		t.Fatal("explicitly resuming the Spanish word discussion did not restore its referent", got)
	}
}
