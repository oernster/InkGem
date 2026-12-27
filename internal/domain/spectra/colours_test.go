package spectra

import (
	"errors"
	"slices"
	"testing"
)

// FR-092: a list shows a stone by the colours it is told of with, else by the list's, else by
// its directions', else by those that were seen.
func TestTheColoursOfAStoneThatIsTurned(t *testing.T) {
	t.Parallel()
	all := Turned{Stone: "a", Named: []string{"red"}, Listed: []Listed{{Of: "Blue", Strength: "weak", Colours: []string{"blue", "clear"}}},
		Axes: []Along{{"X", "pale yellow, green"}, {"Z", "pale blue"}}, Seen: []string{"white"}}
	for _, want := range [][]string{{"red"}, {"blue", "clear"}, {"pale yellow", "pale blue"}, {"white"}} {
		if got := all.Colours(); !slices.Equal(got, want) {
			t.Errorf("%v, not %v", got, want)
		}
		switch {
		case all.Named != nil:
			all.Named = nil
		case all.Listed != nil:
			all.Listed = nil
		default:
			all.Axes = nil
		}
	}
}

func TestTheStrongestThatIsSaid(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		of     Turned
		word   string
		rank   int
		listed bool
	}{
		{Turned{}, "", -1, false},
		{Turned{Strength: "strong"}, "strong", 4, false},
		{Turned{Strength: "strong", Listed: []Listed{{Strength: "weak"}, {Strength: "medium"}, {Strength: "very low"}}}, "medium", 3, true},
	} {
		if word, rank, listed := c.of.Strongest(); word != c.word || rank != c.rank || listed != c.listed {
			t.Errorf("%q, %d, %v of %+v", word, rank, listed, c.of)
		}
	}
}

func TestColoursThatCannotBeAreRefused(t *testing.T) {
	t.Parallel()
	good := Turned{Stone: "a", Seen: []string{"red"}}
	a := Atlas{Turned: []Turned{good}}
	if err := a.Check(); err != nil || a.TurnedOf("a") == nil || a.TurnedOf("b") != nil || !slices.Equal(a.Stones(), []string{"a"}) {
		t.Errorf("%v, %+v", err, a)
	}
	for name, of := range map[string][]Turned{
		"four colours": {{Stone: "a", Seen: []string{"red", "blue", "green", "pink"}}},
		"twice":        {good, good}, "none": {{Stone: "a"}}, "a strength": {{Stone: "a", Seen: good.Seen, Strength: "loud"}},
		"a strength listed": {{Stone: "a", Listed: []Listed{{Strength: "loud", Colours: good.Seen}}}},
		"none listed":       {{Stone: "a", Seen: good.Seen, Listed: []Listed{{Strength: "weak"}}}},
	} {
		if err := (&Atlas{Turned: of}).Check(); !errors.Is(err, ErrSpectra) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
