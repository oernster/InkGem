package application_test

import (
	"slices"
	"strings"
	"testing"

	. "inkgem/internal/application"
	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/identify"
)

// typed enters a figure on the number pad; reads sets it as a measurement.
func (d desk) typed(f Figure, figure string) {
	d.TypeFigure(f)
	for d.TheEntry().Typed != "" {
		d.TypeKey("", true)
	}
	for _, l := range figure {
		d.TypeKey(string(l), false)
	}
	d.PutTyped()
}

func (d desk) reads(t identify.Test, figure string) { d.typed(FigureOf(t, false), figure) }

func measuring() desk {
	d := opened()
	d.Show(Identify)
	return d
}

// listed is where a gemstone stands on the list; it fails where it is not.
func listed(t *testing.T, page FitsPage, name string) (int, FitRow) {
	t.Helper()
	i := slices.IndexFunc(page.Rows, func(r FitRow) bool { return r.Name == name })
	if i < 0 {
		t.Fatalf("%s is not on the list", name)
	}
	return i, page.Rows[i]
}

func answers(r FitRow, of identify.Answer) (n int) {
	for _, c := range r.Cells {
		if c.Answer == of {
			n++
		}
	}
	return n
}

// FR-070: a measurement is held as the range it was given with; each may be left out.
func TestWhatWasMeasured(t *testing.T) {
	t.Parallel()
	d := measuring()
	same(t, "its figures are", d.Head().Kind, "Your measurements")
	same(t, "said under it", strings.Contains(d.Head().Credit, "Nothing you enter leaves the tablet."), true)
	d.reads(identify.Index, "1.580")
	d.SeeWhatFits()
	same(t, "held as", d.TheFits().Title, "Index 1.577 to 1.583")
	same(t, "the list is", d.Head().Kind, "Worked out")
	d.First()
	d.reads(identify.Second, "1.586")
	d.reads(identify.Gravity, "2.72")
	d.reads(identify.Birefringence, "0.001")
	d.SetRays(gems.Two)
	d.SetColour(gems.Green)
	d.SeeWhatFits()
	same(t, "all held as", d.TheFits().Title,
		"Index 1.577 to 1.583, second index 1.583 to 1.589, specific gravity 2.67 to 2.77, birefringence 0.000 to 0.003, two rays inside, green")
	same(t, "tests", len(d.TheFits().Tests), int(identify.Tests))
	d.First()
	d.ClearReading(identify.Index)
	d.SetRays(gems.One)
	d.SeeWhatFits()
	same(t, "with one left out", strings.HasPrefix(d.TheFits().Title, "Second index 1.583"), true)
	same(t, "one ray", strings.Contains(d.TheFits().Title, "one ray inside"), true)
	d.First()
	d.ClearMeasured()
	same(t, "cleared", d.TheMeasures().Colour, gems.Unset)
}

// FR-070: the arrows start at a figure of a stone, stop at their ends and take the next step.
func TestTheArrowsOfAReading(t *testing.T) {
	t.Parallel()
	d := measuring()
	for f := range Figures {
		shown := func() Stepper {
			row := d.TheMeasures().Readings[f/2]
			if f%2 == 1 {
				return row.Off
			}
			return row.Value
		}
		if f%2 == 0 {
			same(t, "left out", shown(), Stepper{Label: "measured", Value: "not set", Less: true, More: true})
			d.MoveFigure(f, 1)
		}
		before := shown()
		d.MoveFigure(f, 1)
		same(t, "a step on", shown().Value != before.Value, true)
		d.MoveFigure(f, -1)
		same(t, "and back", shown(), before)
		d.MoveFigure(f, -100*farther)
		same(t, "at the least", shown().Less, false)
		d.MoveFigure(f, 100*farther)
		same(t, "at the most", shown().More, false)
		same(t, "less then", shown().Less, true)
	}
}

// FR-070: what cannot be is refused in words and changes nothing.
func TestAFigureThatCannotBe(t *testing.T) {
	t.Parallel()
	d := measuring()
	d.reads(identify.Index, "1.58")
	for figure, why := range map[string]string{
		"0.9": "0.9 is not taken: it is not from 1.000 to 4.000. Nothing is changed.", "15.80": "15.80 is not taken: it is not from 1.000 to 4.000. Nothing is changed.",
		"": "No figure is typed yet. Nothing is changed.", ".": "No figure is typed yet. Nothing is changed.",
	} {
		d.reads(identify.Index, figure)
		same(t, figure, d.TheEntry().Refused, why)
		d.TypeKey("1", false)
		same(t, "typing on", d.TheEntry().Refused, "")
		d.LeaveTyped()
		same(t, "after "+figure, d.TheMeasures().Readings[identify.Index].Value.Value, "1.58")
	}
	d.typed(FigureOf(identify.Gravity, true), "9")
	same(t, "too far off", d.TheEntry().Refused, "9 is not taken: it is not from 0.01 to 1.00. Nothing is changed.")
}

// FR-070: the first key takes the place of what stood there, a second point is not taken and
// a figure may be left out from its own page.
func TestTheNumberPad(t *testing.T) {
	t.Parallel()
	d := measuring()
	d.reads(identify.Gravity, "2..7.2")
	same(t, "one point", d.TheMeasures().Readings[identify.Gravity].Value.Value, "2.72")
	d.TypeFigure(FigureOf(identify.Gravity, false))
	same(t, "stands there", d.TheEntry().Typed, "2.72")
	d.TypeKey("", true)
	same(t, "a letter off", d.TheEntry().Typed, "2.7")
	d.LeaveTyped()
	d.TypeFigure(FigureOf(identify.Gravity, false))
	d.TypeKey("4", false)
	same(t, "in its place", d.TheEntry().Typed, "4")
	d.WithoutTyped()
	same(t, "left out", d.TheMeasures().Readings[identify.Gravity].Value.Value, "not set")
	off := FigureOf(identify.Gravity, true)
	d.typed(off, "0.2")
	same(t, "how far off", d.TheMeasures().Readings[identify.Gravity].Off.Value, "0.2")
	d.TypeFigure(off)
	page := d.TheEntry()
	same(t, "under the pad", d.Head().Credit, "Nothing you enter leaves the tablet.")
	same(t, "its page", page.Title+" "+page.Without, "Specific gravity: how far off may it be? The usual 0.05")
	d.WithoutTyped()
	same(t, "the usual", d.TheMeasures().Readings[identify.Gravity].Off.Value, "0.05")
	same(t, "the measurement", d.TheMeasures().Readings[identify.Gravity].Value.Value, "not set")
}

// FR-071: emerald and aquamarine have no conflict; what is not known says so.
func TestWhatFits(t *testing.T) {
	t.Parallel()
	d := measuring()
	d.reads(identify.Index, "1.580")
	d.reads(identify.Gravity, "2.72")
	d.SeeWhatFits()
	page := d.TheFits()
	same(t, "said", page.Says, "")
	for _, name := range []string{"Emerald", "Aquamarine"} {
		_, r := listed(t, page, name)
		same(t, name, answers(r, identify.Fits), len(r.Cells))
		same(t, name+"'s figure", r.Cells[0].Against != "", true)
	}
	_, glass := listed(t, page, "Glass")
	for i, c := range glass.Cells {
		if c.Against == "" && c.Answer != identify.NotKnown {
			t.Errorf("glass, %s: %s against nothing", page.Tests[i], c.Answer)
		}
	}
	_, heliodor := listed(t, page, "Heliodor")
	same(t, "whose figure", heliodor.Cells[0].Of, "of beryl")
	for i := 1; i < len(page.Rows); i++ {
		a, b := page.Rows[i-1], page.Rows[i]
		if x, y := answers(a, identify.Conflicts), answers(b, identify.Conflicts); x > y || x == y && answers(a, identify.Fits) < answers(b, identify.Fits) {
			t.Errorf("%s stands before %s", a.Name, b.Name)
		}
	}
	d.First()
	d.ClearMeasured()
	d.reads(identify.Index, "2.417")
	d.reads(identify.Gravity, "3.52")
	d.SetRays(gems.One)
	d.SeeWhatFits()
	same(t, "of diamond's figures", d.TheFits().Rows[0].Name, "Diamond")
	d.First()
	d.ClearMeasured()
	d.SetRays(gems.Two)
	d.SeeWhatFits()
	_, strained := listed(t, d.TheFits(), "Fluorite")
	same(t, "a strained stone", strained.Cells[0].Against, "two by strain")
}

// FR-072: over every gemstone, a figure that is not known is told as that and is no conflict.
func TestNotKnownIsNoConflict(t *testing.T) {
	t.Parallel()
	d := measuring()
	d.reads(identify.Index, "1.58")
	d.reads(identify.Second, "1.59")
	d.reads(identify.Gravity, "2.7")
	d.reads(identify.Birefringence, "0.01")
	d.SetRays(gems.Two)
	d.SetColour(gems.Green)
	d.SeeWhatFits()
	page := d.TheFits()
	same(t, "all of them are listed", len(page.Rows), len(d.Stones.Gemstones()))
	missing := 0
	for _, s := range d.Stones.Gemstones() {
		_, r := listed(t, page, s.Name)
		known := []bool{
			len(s.Figures[gems.Index].Cases()) > 0, len(s.Figures[gems.Index].Cases()) > 0, len(s.Figures[gems.Gravity].Cases()) > 0,
			len(s.Figures[gems.Birefringence].Cases()) > 0 || s.Rays == gems.One, s.Rays != gems.Untold, len(s.Colours) > 0,
		}
		for i, c := range r.Cells {
			if known[i] == (c.Answer == identify.NotKnown) {
				t.Errorf("%s, %s: told as %s", s.Name, page.Tests[i], c.Answer)
			}
			if !known[i] {
				missing++
			}
		}
	}
	if missing == 0 {
		t.Error("no gemstone lacks a figure, so this shows nothing")
	}
}

// FR-073: every list says that it is no verdict; no chance in a hundred is on its page.
func TestNoVerdict(t *testing.T) {
	t.Parallel()
	d := measuring()
	d.reads(identify.Index, "1.58")
	for c := gems.Unset + 1; c < gems.Colours; c++ {
		d.SetColour(c)
		d.SeeWhatFits()
		page := d.TheFits()
		for _, part := range []string{"list to learn from, not a verdict", "laboratory", "treated"} {
			same(t, part, strings.Contains(page.Words, part), true)
		}
		all := page.Title + page.Says + page.Words + d.Head().Credit
		for _, r := range page.Rows {
			for _, cell := range r.Cells {
				all += r.Name + cell.Against + cell.Of + cell.Answer.String()
			}
		}
		same(t, "a percentage", strings.Contains(all, "%"), false)
		d.First()
	}
}

// FR-074: red lists ruby and spinel among those that fit; topaz stays on the list and no
// stone is left out for its colour.
func TestColourIsNoProof(t *testing.T) {
	t.Parallel()
	d := measuring()
	d.SetColour(gems.Red)
	d.SeeWhatFits()
	page := d.TheFits()
	same(t, "all are listed", len(page.Rows), len(d.Stones.Gemstones()))
	first := slices.IndexFunc(page.Rows, func(r FitRow) bool { return r.Cells[0].Answer != identify.Fits })
	for _, name := range []string{"Ruby", "Spinel"} {
		if at, _ := listed(t, page, name); at >= first {
			t.Errorf("%s is after one that does not fit", name)
		}
	}
	listed(t, page, "Topaz")
	d.First()
	d.reads(identify.Index, "1.62")
	d.reads(identify.Gravity, "3.53")
	d.SetColour(gems.Black) // topaz's figures in a colour it is not named in
	d.SeeWhatFits()
	page = d.TheFits()
	at, topaz := listed(t, page, "Topaz")
	same(t, "its colour", topaz.Cells[2].Answer, identify.Conflicts)
	for _, r := range page.Rows[:at] {
		if r.Cells[0].Answer == identify.Conflicts || r.Cells[1].Answer == identify.Conflicts {
			t.Errorf("%s, whose figures conflict, is before topaz", r.Name)
		}
	}
}

// FR-075: nothing set asks for one measurement; an index of 3.5 says that nothing fits.
func TestNothingSetAndNothingFits(t *testing.T) {
	t.Parallel()
	d := measuring()
	asks := func() bool { return d.TheMeasures().Asks }
	same(t, "at first", asks(), false)
	set := []func(){
		func() { d.MoveFigure(0, 1) }, func() { d.SetRays(gems.One) }, func() { d.SetColour(gems.Red) }, func() { d.Show(Light); d.Show(Identify) },
	}
	for _, sets := range set {
		d.ClearMeasured()
		d.SeeWhatFits()
		same(t, "with nothing set", d.TheMeasures().Title, identify.NothingSet.String())
		same(t, "asked", asks(), true)
		sets()
		same(t, "after that", asks(), false)
	}
	d.reads(identify.Index, "3.5")
	d.SeeWhatFits()
	page := d.TheFits()
	same(t, "said", page.Says, "No gemstone here fits all of that. These have the fewest conflicts.")
	same(t, "a list", len(page.Rows) > 0, true)
}
