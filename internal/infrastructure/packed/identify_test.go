package packed

import (
	"errors"
	"slices"
	"testing"

	"remarkablepro-common/domain/figures"

	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/identify"
)

func reading(t *testing.T, value, off string) *identify.Reading {
	t.Helper()
	v, one := figures.Parse(value)
	o, two := figures.Parse(off)
	if err := errors.Join(one, two); err != nil {
		t.Fatal(err)
	}
	return &identify.Reading{Value: v, Off: o}
}

func candidate(all []identify.Candidate, id string) (int, identify.Candidate) {
	i := slices.IndexFunc(all, func(c identify.Candidate) bool { return c.Stone.ID == id })
	if i < 0 {
		return i, identify.Candidate{}
	}
	return i, all[i]
}

// An index of 1.580 and a specific gravity of 2.72 fit emerald and aquamarine; of
// glass neither is known (FR-071).
func TestAGreenStoneOfBeryl(t *testing.T) {
	t.Parallel()
	outcome, all := identify.Against(atlas(t).Gemstones(), identify.Measured{Index: reading(t, "1.580", "0.003"), Gravity: reading(t, "2.72", "0.05")})
	if outcome != identify.Listed {
		t.Fatal(outcome)
	}
	for _, id := range []string{"emerald", "aquamarine"} {
		if _, c := candidate(all, id); c.Count(identify.Conflicts) != 0 || c.Count(identify.Fits) != 2 {
			t.Errorf("%s: %+v", id, c.Held)
		}
	}
	if _, c := candidate(all, "glass"); c.Count(identify.NotKnown) != 2 {
		t.Errorf("glass: %+v", c.Held)
	}
}

// Whatever is measured, a figure that is not known never counts as a conflict: over
// every gemstone and every test (FR-072).
func TestNotKnownIsNeverAConflict(t *testing.T) {
	t.Parallel()
	stones := atlas(t).Gemstones()
	wide := reading(t, "50", "50") // so wide that every stone fits, so none is left out
	_, all := identify.Against(stones, identify.Measured{Index: wide, Second: wide, Gravity: wide, Birefringence: wide, Rays: gems.Two, Colour: gems.Red})
	held := 0
	for _, s := range stones {
		_, c := candidate(all, s.ID)
		known := map[identify.Test]bool{identify.Index: s.Figures[gems.Index].Known(), identify.Second: s.Figures[gems.Index].Known(), identify.Gravity: s.Figures[gems.Gravity].Known(),
			identify.Birefringence: s.Figures[gems.Birefringence].Known() || s.Rays == gems.One, identify.Rays: s.Rays != gems.Untold, identify.Colour: len(s.Colours) > 0}
		for _, h := range c.Held {
			held++
			if (h.Answer == identify.NotKnown) == known[h.Test] {
				t.Errorf("%s, %s: %s, where it is %v that it is known", s.ID, h.Test, h.Answer, known[h.Test])
			}
		}
	}
	if held != len(stones)*int(identify.Tests) {
		t.Errorf("%d answers of %d stones", held, len(stones))
	}
}

// A red stone with topaz's figures: colour sorts the list and leaves nothing out
// (FR-074).
func TestColourLeavesNothingOut(t *testing.T) {
	t.Parallel()
	stones := atlas(t).Gemstones()
	outcome, all := identify.Against(stones, identify.Measured{Colour: gems.Red})
	if outcome != identify.Listed || len(all) != len(stones) {
		t.Fatalf("%v, %d of %d", outcome, len(all), len(stones))
	}
	seen := false
	for _, c := range all {
		fits := c.Count(identify.Fits) == 1
		if fits && seen {
			t.Errorf("%s fits and stands below one that does not", c.Stone.ID)
		}
		seen = seen || !fits
	}
	for _, id := range []string{"ruby", "spinel"} {
		if _, c := candidate(all, id); c.Count(identify.Fits) != 1 {
			t.Errorf("%s: %+v", id, c.Held)
		}
	}
	if i, _ := candidate(all, "topaz"); i < 0 {
		t.Error("topaz is left out")
	}
}

// Nothing set asks for a measurement; an index of 3.5 fits no stone and says so
// (FR-075).
func TestNothingSetAndNothingThatFits(t *testing.T) {
	t.Parallel()
	stones := atlas(t).Gemstones()
	if outcome, all := identify.Against(stones, identify.Measured{}); outcome != identify.NothingSet || all != nil {
		t.Error(outcome, len(all))
	}
	if outcome, all := identify.Against(stones, identify.Measured{Index: reading(t, "3.5", "0.01")}); outcome != identify.NothingFits || len(all) == 0 {
		t.Error(outcome, len(all))
	}
}
