package collection_test

import (
	"math"
	"testing"

	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/figures"

	. "inkgem/internal/domain/collection"
	"inkgem/internal/domain/gems"
	"inkgem/testkit"
)

func decimal(t *testing.T, s string) figures.Decimal {
	t.Helper()
	d, err := figures.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// FR-087: a length, a width or a depth is from 0.1 to 999.9 mm and a mass from 0.01 to
// 99,999.99 ct; the figures Identify asks for are what they are there.
func TestWhatAFigureMayBe(t *testing.T) {
	t.Parallel()
	for f, ends := range [Figures][4]string{
		Length: {"0", "0.1", "999.9", "1000"}, Width: {"0.09", "0.1", "999.9", "999.91"}, Depth: {"0", "0.1", "999.9", "1000"},
		Mass: {"0", "0.01", "99999.99", "100000"}, Index: {"0.999", "1", "4", "4.001"}, Second: {"0", "1", "4", "5"}, Gravity: {"0.49", "0.5", "25", "25.01"},
	} {
		for i, s := range ends {
			taken := i == 1 || i == 2
			if got := Figure(f).Span().Holds(decimal(t, s)); got != taken {
				t.Errorf("figure %d: %s taken: %v", f, s, got)
			}
		}
	}
	for _, d := range []figures.Decimal{{Digits: 1, Places: -3}, {Digits: 1, Places: 400}, {Digits: math.MaxInt64, Places: 12}} {
		if Length.Span().Holds(d) {
			t.Errorf("%+v is taken", d)
		}
	}
}

// FR-085: what could not have been entered is not a stone.
func TestAStoneThatCannotBe(t *testing.T) {
	t.Parallel()
	if !testkit.Emerald(1).Valid() || !(Stone{ID: 1}).Valid() {
		t.Error("a stone that can be is refused")
	}
	for name, change := range map[string]func(*Stone){
		"no number": func(s *Stone) { s.ID = 0 }, "a shape there is none of": func(s *Stone) { s.Shape = Shapes },
		"a shape before the first": func(s *Stone) { s.Shape = -1 }, "a colour there is none of": func(s *Stone) { s.Colour = gems.Colours },
		"no length": func(s *Stone) { s.Of[Length].Value = figures.Decimal{} },
	} {
		s := testkit.Emerald(1)
		if change(&s); s.Valid() {
			t.Errorf("%s is taken", name)
		}
	}
}

// FR-083: each outline reaches the ends of its box, so that a stone is drawn as large as it is,
// and goes no further.
func TestTheOutlines(t *testing.T) {
	t.Parallel()
	const near = .01
	for s := range Shapes {
		var ends [4]float64
		for _, p := range s.Outline() {
			ends = [4]float64{min(ends[0], p[0]), max(ends[1], p[0]), min(ends[2], p[1]), max(ends[3], p[1])}
		}
		for i, want := range [4]float64{-1, 1, -1, 1} {
			if math.Abs(ends[i]-want) > near {
				t.Errorf("%v reaches %v", s, ends)
				break
			}
		}
		if s.String() == "" {
			t.Errorf("shape %d has no name", s)
		}
	}
	if NotKnown.Faceted() || Cabochon.Faceted() || Rough.Faceted() || !Octagon.Faceted() {
		t.Error("a stone nobody cut has a table")
	}
}

// FR-083: a stone lies along the page, a pear stands on its round end and one figure is
// enough for a round one.
func TestTheFaceOfAStone(t *testing.T) {
	t.Parallel()
	long, wide := Reading{true, decimal(t, "9.1")}, Reading{true, decimal(t, "7.2")}
	for name, c := range map[string]struct {
		s            Stone
		across, down Reading
		known        bool
	}{
		"an octagon":        {Stone{Shape: Octagon, Of: [Figures]Reading{Length: long, Width: wide}}, long, wide, true},
		"a pear":            {Stone{Shape: Pear, Of: [Figures]Reading{Length: long, Width: wide}}, wide, long, true},
		"round, its length": {Stone{Shape: Round, Of: [Figures]Reading{Length: long}}, long, long, true},
		"round, its width":  {Stone{Shape: Round, Of: [Figures]Reading{Width: wide}}, wide, wide, true},
		"round, no size":    {Stone{Shape: Round}, Reading{}, Reading{}, false},
		"no width":          {Stone{Shape: Oval, Of: [Figures]Reading{Length: long}}, long, Reading{}, false},
	} {
		across, down, known := c.s.Face()
		if across != c.across || down != c.down || known != c.known {
			t.Errorf("%s: %v by %v, %v", name, across, down, known)
		}
	}
}

// FR-083: the heaviest first, those not weighed last and as they were; the total is of those
// weighed alone.
func TestStonesByMass(t *testing.T) {
	t.Parallel()
	of := func(id int, ct string) Stone {
		s := Stone{ID: id}
		if ct != "" {
			s.Of[Mass] = Reading{true, decimal(t, ct)}
		}
		return s
	}
	all := []Stone{of(5, ""), of(4, "0.5"), of(3, ""), of(2, "12"), of(1, "0.51")}
	for i, s := range Heaviest(all) {
		if want := []int{2, 1, 4, 5, 3}[i]; s.ID != want {
			t.Errorf("in place %d stands %d, not %d", i, s.ID, want)
		}
	}
	if mass, n := Total(all); mass.String() != "13.01" || n != 3 {
		t.Errorf("%v ct in %d", mass, n)
	}
}

// A journal keeps stones by their number: the last added first, since none has a day.
func TestAStoneInAJournal(t *testing.T) {
	t.Parallel()
	if s := (Stone{}).Numbered(7); s.Number() != 7 || s.On() != (dates.Date{}) {
		t.Errorf("%+v", s)
	}
}

// FR-088: a stone can be held against the gemstones once an index, its specific gravity or its
// colour is set; its size and its mass say nothing of what it is.
func TestWhatCanBeTested(t *testing.T) {
	t.Parallel()
	on := Reading{On: true}
	for f, want := range map[Figure]bool{Length: false, Mass: false, Index: true, Second: true, Gravity: true} {
		s := Stone{}
		s.Of[f] = on
		if s.Tested() != want {
			t.Errorf("figure %d alone: %v", f, !want)
		}
	}
	if !(Stone{Colour: gems.Green}).Tested() {
		t.Error("a colour alone is not held")
	}
}
