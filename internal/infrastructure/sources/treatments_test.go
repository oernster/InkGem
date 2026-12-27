package sources

import (
	"errors"
	"strings"
	"testing"

	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/treatments"
)

// handWritten is a small list that holds together.
func handWritten() WrittenTreatments {
	says := treatments.Saying{Text: "It has an index of 1.83.", Article: "Agate", Revision: 7}
	in := WrittenTreatments{Pictures: []WrittenShot{{Key: "a", Words: "An agate", WrittenPicture: WrittenPicture{Maker: "A", Licence: "CC0"}}, {Key: "b"}, {Key: "c"}}}
	in.Treatments = []treatments.Kind{{ID: "heating", Parts: []treatments.Part{{Title: "What it is", Sentences: []treatments.Saying{says}}}, Stones: []treatments.Stone{{ID: "agate", Says: says}}, Pictures: []string{"a"}}}
	in.Otherwise = []treatments.Stone{{ID: "agate", Says: treatments.Saying{Text: "Mix so much of it.", Article: "Azurite", Revision: 8}, Mixture: true}}
	in.Pairs = []treatments.Pair{{Stone: "agate", By: "Glass", Picture: "b", Says: says, Figures: &treatments.Figures{Index: "1.83", Says: says}}}
	in.Apart = treatments.Apart{Grown: says, Copied: says, Pictures: []string{"c"}}
	return in
}

func agates() *gems.Atlas { return gems.New([]gems.Stone{{ID: "agate", Name: "Agate", Gem: true}}) }

// A list that holds together is built in; a sentence that tells what to mix is held to its
// article and not passed on (FR-104).
func TestTheTreatmentsAreMade(t *testing.T) {
	t.Parallel()
	in := handWritten()
	out, err := Treatments(in, agates())
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Pictures) != 3 || out.Pictures[0].Words != "An agate" || out.Pictures[0].Maker != "A" {
		t.Errorf("%+v", out.Pictures)
	}
	if out.Otherwise[0].Says.Text != "" || out.Otherwise[0].Says.Article != "Azurite" || in.Otherwise[0].Says.Text == "" {
		t.Errorf("the mixture is %+v", out.Otherwise[0])
	}
	held := TreatmentPassages(in)
	if len(held) != 2 || held["Azurite at 8"].Sentences[0] != "Mix so much of it." || held["Agate at 7"].Article != "Agate" {
		t.Errorf("held to their articles: %+v", held)
	}
}

// What does not hold together is refused and named: a stone or a photograph that is not
// there, one that no page shows, a kind twice, a figure its sentence lacks or one that says
// what a treatment takes (FR-104, FR-106).
func TestAListOfTreatmentsThatDoesNotHold(t *testing.T) {
	t.Parallel()
	for want, spoil := range map[string]func(*WrittenTreatments){
		`names the stone "ruby"`:            func(in *WrittenTreatments) { in.Pairs[0].Is = "ruby" },
		`names the photograph "none"`:       func(in *WrittenTreatments) { in.Pairs[0].Picture = "none" },
		`no page shows the photograph "d"`:  func(in *WrittenTreatments) { in.Pictures = append(in.Pictures, WrittenShot{Key: "d"}) },
		"heating stands there twice":        func(in *WrittenTreatments) { in.Ways = in.Treatments },
		"figures of Glass are not in their": func(in *WrittenTreatments) { in.Pairs[0].Figures.Index = "1.9" },
		`"0 °" tells what it takes`:         func(in *WrittenTreatments) { in.Apart.Twice = []treatments.Saying{{Text: "Heat it to 900 °C."}} },
		`"two hours" tells what it takes`:   func(in *WrittenTreatments) { in.Apart.Twice = []treatments.Saying{{Text: "It takes two hours."}} },
	} {
		in := handWritten()
		spoil(&in)
		if _, err := Treatments(in, agates()); !errors.Is(err, ErrTreatments) || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", want, err)
		}
	}
}
