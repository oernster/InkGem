package treatments

import (
	"slices"
	"strings"
	"testing"
)

func say(text string) Saying { return Saying{Text: text, Article: "Ruby", Revision: 1} }

// some is a treatment, a way and an inclusion of ruby with agate, which was never grown, opal
// with azurite, which are grown otherwise; two things that stand in for ruby.
func some() *Atlas {
	of := func(ids ...string) (out []Stone) {
		for _, id := range ids {
			out = append(out, Stone{ID: id, Says: say(id + " is.")})
		}
		return out
	}
	kind := func(id string, of []Stone, says ...Saying) Kind {
		return Kind{ID: id, Parts: []Part{{Title: "What it is", Sentences: says}}, Stones: of}
	}
	azurite := Stone{ID: "azurite", Says: say(""), Mixture: true}
	return &Atlas{
		Treatments: []Kind{kind("heating", of("ruby", "agate"), say("Heat."))}, Ways: []Kind{kind("flame", of("ruby"), say("Fire."))},
		Otherwise: append(of("opal"), azurite), Never: of("agate"), Inclusions: []Kind{kind("silk", of("ruby"))},
		Pairs: []Pair{{Stone: "ruby", By: "Glass", Says: say("Glass is.")}, {Stone: "jet", By: "Glass", Says: say("Too.")},
			{Stone: "ruby", By: "Paste", Says: say("Paste is."), Figures: &Figures{Index: "1.5", Says: say("Its index is 1.5.")}}},
		Apart:    Apart{Grown: say("The same."), Copied: say("Another."), Twice: []Saying{say("Both.")}},
		Pictures: []Picture{{Key: "a", Words: "A ruby"}},
	}
}

// FR-082, FR-105 to FR-107: a stone leads to all that is told of it and every kind to its stones.
func TestWhatIsToldOfAStone(t *testing.T) {
	t.Parallel()
	a := some()
	ruby, agate, opal, none := a.Of("ruby"), a.Of("agate"), a.Of("opal"), a.Of("topaz")
	if len(ruby.Treatments) != 1 || ruby.Treatments[0].Kind.ID != "heating" || ruby.Treatments[0].Says.Text != "ruby is." || len(ruby.Ways) != 1 || len(ruby.Inclusions) != 1 || len(ruby.Pairs) != 2 {
		t.Errorf("ruby has %+v", ruby)
	}
	if !ruby.Grown() || agate.Grown() || agate.Never == nil || !opal.Grown() || opal.Otherwise.Says.Text != "opal is." {
		t.Error("what is grown is wrong")
	}
	if !ruby.Any() || !agate.Any() || !opal.Any() || !a.Of("jet").Any() || none.Any() {
		t.Error("a stone with something told of it has nothing")
	}
	if got := a.Imitated(); !slices.Equal(got, []string{"ruby", "jet"}) {
		t.Errorf("imitated are %q", got)
	}
	if Find(a.Ways, "flame") != 0 || Find(a.Ways, "heating") != -1 {
		t.Error("a way is not where it stands")
	}
	if p, has := a.Picture("a"); !has || p.Words != "A ruby" {
		t.Errorf("the photograph is %+v", p)
	}
	if _, has := a.Picture("b"); has {
		t.Error("there is a photograph of nothing")
	}
}

// Every sentence is told once with what it is about except for one that is not passed on.
func TestEverySentenceIsTold(t *testing.T) {
	t.Parallel()
	var got []string
	some().Sayings(func(about string, s Saying) { got = append(got, about+": "+s.Text) })
	const want = "heating, What it is: Heat.|heating, ruby: ruby is.|heating, agate: agate is.|flame, What it is: Fire.|flame, ruby: ruby is.|silk, ruby: ruby is.|" +
		"grown, opal: opal is.|never grown, agate: agate is.|ruby and Glass: Glass is.|jet and Glass: Too.|ruby and Paste: Paste is.|ruby and Paste: Its index is 1.5.|" +
		"grown or imitated: The same.|grown or imitated: Another.|grown or imitated: Both."
	if all := strings.Join(got, "|"); all != want {
		t.Errorf("told are %s", all)
	}
}

// FR-104: a temperature, a pressure, a time or a mixture is found; a year, an age and a size
// are none of these.
func TestAFigureOfWhatItTakesIsFound(t *testing.T) {
	t.Parallel()
	for words, want := range map[string]string{
		"Heated to 1,600 °C in air.":                         "0 °",
		"It takes 5 GPa.":                                    "5 GPa",
		"At 1500 degrees it melts.":                          "0 degrees",
		"It lies in the oven for several days.":              "several days",
		"This can take a year for the crystals to grow.":     "a year",
		"Mixed with 10% of borax.":                           "0%",
		"It takes 12 hours.":                                 "2 hours",
		"In gems over 2,500 years old.":                      "",
		"A successful test a year after the first, in 1962.": "",
		"Introduced in 1999, it is less than 0.5 mm deep.":   "",
	} {
		if got := Recipe(words); got != want {
			t.Errorf("%q has %q, not %q", words, got, want)
		}
	}
}
