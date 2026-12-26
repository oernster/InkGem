package identify

import (
	"strings"
	"testing"

	"remarkablepro-common/domain/figures"

	"inkgem/internal/domain/gems"
)

func reading(t *testing.T, value, off string) *Reading {
	t.Helper()
	v, err := figures.Parse(value)
	o, other := figures.Parse(off)
	if err != nil || other != nil {
		t.Fatal(err, other)
	}
	return &Reading{Value: v, Off: o}
}

func figureOf(t *testing.T, ends ...string) gems.Figure {
	t.Helper()
	low, high := reading(t, ends[0], "0").Value, reading(t, ends[1], "0").Value
	return gems.Figure{Ranges: []gems.Range{{Low: low, High: high}}}
}

// some are emerald, ruby, red spinel, topaz with no red named and glass of which
// little is known.
func some(t *testing.T) []*gems.Stone {
	t.Helper()
	make := func(name string, rays gems.Rays, colours ...gems.Colour) *gems.Stone {
		return &gems.Stone{ID: strings.ToLower(name), Name: name, Rays: rays, Colours: colours}
	}
	emerald := make("Emerald", gems.Two, gems.Green)
	emerald.Figures[gems.Index], emerald.Figures[gems.Gravity] = figureOf(t, "1.564", "1.602"), figureOf(t, "2.68", "2.78")
	emerald.Figures[gems.Birefringence] = figureOf(t, "0.0040", "0.0070")
	emerald.Figures[gems.Birefringence].Of = "beryl"
	ruby := make("Ruby", gems.Two, gems.Red)
	ruby.Figures[gems.Index], ruby.Figures[gems.Gravity] = figureOf(t, "1.762", "1.778"), figureOf(t, "3.97", "4.05")
	spinel := make("Spinel", gems.One, gems.Red, gems.Blue)
	spinel.Figures[gems.Index] = figureOf(t, "1.719", "1.719")
	spinel.Figures[gems.Gravity] = figureOf(t, "3.58", "3.61")
	zinc := figureOf(t, "4.40", "4.40").Ranges[0]
	zinc.Note = "rich in zinc"
	spinel.Figures[gems.Gravity].Ranges = append(spinel.Figures[gems.Gravity].Ranges, zinc)
	garnet := make("Garnet", gems.One, gems.Brown)
	garnet.Strained = true
	return []*gems.Stone{emerald, ruby, spinel, make("Topaz", gems.Two, gems.Colourless, gems.Yellow), garnet, make("Glass", gems.Untold)}
}

func answersOf(all []Candidate, name string) string {
	for _, c := range all {
		if c.Stone.Name == name {
			var out []string
			for _, h := range c.Held {
				out = append(out, h.Answer.String())
			}
			return strings.Join(out, ", ")
		}
	}
	return "not listed"
}

// An index of 1.580 give or take 0.003 is held as 1.577 to 1.583 (FR-070).
func TestAReadingIsARange(t *testing.T) {
	t.Parallel()
	if got := reading(t, "1.580", "0.003").Range().String(); got != "1.577 to 1.583" {
		t.Errorf("the reading is held as %q", got)
	}
}

// Emerald has no conflict and glass, whose figures are not known, none either
// (FR-071 and FR-072); no row gives a chance in a hundred (FR-073).
func TestEachStoneFitsConflictsOrIsNotKnown(t *testing.T) {
	t.Parallel()
	came, all := Against(some(t), Measured{Index: reading(t, "1.580", "0.003"), Gravity: reading(t, "2.72", "0.05"), Birefringence: reading(t, "0.006", "0.001")})
	if came != Listed || came.String() != "" || Second.String() != "Second index" || len(all) != 6 {
		t.Fatalf("%d are listed, outcome %d", len(all), came)
	}
	for name, want := range map[string]string{
		"Emerald": "fits, fits, fits", "Ruby": "conflicts, conflicts, not known", "Spinel": "conflicts, conflicts, conflicts",
		"Glass": "not known, not known, not known", "Garnet": "not known, not known, conflicts",
	} {
		if got := answersOf(all, name); got != want {
			t.Errorf("%s: %s", name, got)
		}
	}
	if all[0].Stone.Name != "Emerald" || all[0].Held[2].Of != "beryl" || all[0].Held[0].Against != "1.564 to 1.602" {
		t.Errorf("the first is %+v", all[0])
	}
	for _, c := range all {
		for _, h := range c.Held {
			if strings.Contains(h.Against, "%") {
				t.Errorf("%s has a chance in a hundred", c.Stone.Name)
			}
			if h.Answer == NotKnown && h.Against != "" || h.Answer != NotKnown && h.Against == "" {
				t.Errorf("%s, %s: %s against %q", c.Stone.Name, h.Test, h.Answer, h.Against)
			}
		}
	}
	if !strings.Contains(NoVerdict, "not a verdict") || !strings.Contains(NoVerdict, "gemmological laboratory") {
		t.Error("the list passes for a verdict")
	}
}

// A figure in a case of its own fits and says which case it is.
func TestACaseOfItsOwnFits(t *testing.T) {
	t.Parallel()
	_, all := Against(some(t), Measured{Gravity: reading(t, "4.38", "0.05")})
	for _, c := range all {
		if h := c.Held[0]; c.Stone.Name == "Spinel" && (h.Answer != Fits || h.Against != "4.40 rich in zinc") {
			t.Errorf("spinel: %+v", h)
		}
	}
}

// Garnet gives one ray though strain often shows two, so two do not conflict.
func TestTheRaysInside(t *testing.T) {
	t.Parallel()
	_, all := Against(some(t), Measured{Rays: gems.Two})
	for name, want := range map[string]string{"Emerald": "fits", "Spinel": "conflicts", "Garnet": "fits", "Glass": "not known"} {
		if got := answersOf(all, name); got != want {
			t.Errorf("%s: %s", name, got)
		}
	}
}

// Red puts ruby and spinel first and leaves topaz on the list (FR-074): a colour is
// no proof, so its conflict weighs less than a measured one.
func TestAColourLeavesNoStoneOut(t *testing.T) {
	t.Parallel()
	came, all := Against(some(t), Measured{Colour: gems.Red})
	if came != Listed || len(all) != 6 || all[0].Stone.Name != "Ruby" || all[1].Stone.Name != "Spinel" || answersOf(all, "Topaz") != "conflicts" {
		t.Errorf("outcome %d, first %s then %s, topaz %s", came, all[0].Stone.Name, all[1].Stone.Name, answersOf(all, "Topaz"))
	}
	_, all = Against(some(t), Measured{Colour: gems.Red, Index: reading(t, "1.580", "0.003")})
	if first := all[0].Stone.Name; first != "Glass" {
		t.Errorf("%s stands first", first)
	}
	for i, c := range all {
		if c.Stone.Name == "Emerald" && (i > 3 || c.Count(Conflicts) != 1) {
			t.Errorf("emerald, whose colour alone conflicts, stands at %d after stones whose index does", i)
		}
	}
}

// With nothing set the page asks; an index of 3.5 conflicts with every stone whose
// index is known and the list says that it holds the fewest conflicts (FR-075).
func TestNothingSetAndNothingFits(t *testing.T) {
	t.Parallel()
	if came, all := Against(some(t), Measured{}); came != NothingSet || all != nil || !strings.HasPrefix(came.String(), "Set one") {
		t.Errorf("nothing set gives %d, %v", came, all)
	}
	came, all := Against(some(t), Measured{Index: reading(t, "3.5", "0.003")})
	if came != NothingFits || len(all) != 3 || answersOf(all, "Glass") != "not known" || answersOf(all, "Ruby") != "not listed" {
		t.Errorf("an index of 3.5 gives %d and %d stones", came, len(all))
	}
	known := some(t)[:3]
	came, all = Against(known, Measured{Index: reading(t, "3.5", "0.003"), Gravity: reading(t, "4.00", "0.01")})
	if came != NothingFits || !strings.Contains(came.String(), "No gemstone here fits") || len(all) != 1 || all[0].Stone.Name != "Ruby" {
		t.Errorf("an index of 3.5 gives %d and %d stones", came, len(all))
	}
}
