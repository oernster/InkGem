package application_test

import (
	"strings"
	"testing"

	. "inkgem/internal/application"
)

// oneUnit says that every figure of an axis is a plain number in the unit it names. One
// with no figures names none.
func oneUnit(t *testing.T, page string, a Axis) {
	t.Helper()
	const units = "nm;cm⁻¹;%"
	if a.Name == "" || (len(a.Marks) > 0) != (a.Unit != "") || a.Unit != "" && !strings.Contains(units, a.Unit) {
		t.Errorf("%s: the axis %q is in %q with %d figures", page, a.Name, a.Unit, len(a.Marks))
	}
	last := -1.0
	for _, m := range a.Marks {
		if strings.Trim(strings.TrimSuffix(m.Says, a.Unit), "0123456789.") != "" || m.At <= last || m.At > 1 {
			t.Errorf("%s: %q at %.2f on the axis %q in %q", page, m.Says, m.At, a.Name, a.Unit)
		}
		last = m.At
	}
}

// FR-097: on every page of spectra each axis has one unit.
func TestEachAxisHasOneUnit(t *testing.T) {
	t.Parallel()
	d := spectrum()
	oneUnit(t, "the opening page", d.TheSpectra().Shifted.Across)
	for _, c := range d.TheSpectra().SentBack {
		oneUnit(t, "the opening page", c.Up)
	}
	oneUnit(t, "the bands", d.TheBands().Scale.Axis)
	for i := range d.Spectra.Rows {
		d.SeeSpectra(AllBands)
		d.OpenRow(i)
		oneUnit(t, d.Head().Title, d.TheRow().Scale.Axis)
	}
	for _, w := range d.Spectra.Why {
		d.OpenWhy(d.stone(w.Stone))
		oneUnit(t, d.Head().Title, d.TheWhy().Scale.Axis)
	}
	for i := range d.Spectra.Records {
		d.OpenRaman(d.stone(d.Spectra.Records[i].Stone))
		for d.Page().Spectra.Record != d.Spectra.Records[i].Key {
			d.AnotherRecord()
		}
		c := d.TheRaman().Chart
		oneUnit(t, d.Head().Title, c.Across)
		oneUnit(t, d.Head().Title, c.Up)
	}
	for _, r := range d.Spectra.Reflected {
		d.OpenReflected(d.stone(r.Stone))
		for _, past := range []bool{false, true} {
			d.SeePastRed(past)
			page := d.TheReflected()
			for _, c := range append(page.Others, page.Chart) {
				oneUnit(t, d.Head().Title, c.Across)
				oneUnit(t, d.Head().Title, c.Up)
			}
		}
	}
}

// FR-100: of ruby and sapphire no Raman spectrum is held: their pages say so and the list of
// those with one has neither. No page is there for what is not held.
func TestWhatIsNotHeldIsSaid(t *testing.T) {
	t.Parallel()
	d := spectrum()
	for _, id := range []string{"ruby", "sapphire-blue"} {
		d.OpenWhy(d.stone(id))
		holds(t, d.TheWhy().Missing, "Laser light: not known.")
		for _, m := range d.TheRamanMinerals().Of {
			same(t, id+" among those with a spectrum", m.At == d.stone(id), false)
		}
	}
	d.OpenRaman(d.stone("pyrite"))
	if len(d.Spectra.RowsOf("pyrite")) == 0 {
		holds(t, d.TheRaman().Missing, "Colours taken away: not known.")
	}
	same(t, "it is said of none that is held", strings.Contains(d.TheRaman().Missing, "Laser light"), false)
}

// FR-080, FR-098: from a stone's bands to why it has its colour and back to the same row.
func TestBetweenBandsAndCause(t *testing.T) {
	t.Parallel()
	d := spectrum()
	d.bandsOf("ruby")
	row := d.Page().Spectra.Row
	d.WhyThisStone()
	same(t, "why", d.Head().Title, "Ruby: why this colour")
	d.ItsBands()
	same(t, "its bands", d.Page().Spectra.View == OneRow && d.Page().Spectra.Row == row, true)
	d.OpenWhy(d.stone("emerald"))
	d.ItsBands()
	same(t, "another's", d.Spectra.Row(d.Page().Spectra.Row).Stone, "emerald")
}

// FR-001, FR-004, FR-008: each page has its title, its list, its notes and its article; the
// arrows go round the list it is of.
func TestThePlacesOfTheSpectra(t *testing.T) {
	t.Parallel()
	d := spectrum()
	ruby, quartz, malachite := d.stone("ruby"), d.stone("quartz"), d.stone("malachite")
	for _, c := range []struct {
		to          func()
		title, note string
		list        SpectraView
	}{
		{func() { d.SeeSpectra(AllBands) }, "Colours taken away", "", AllSpectra},
		{func() { d.bandsOf("ruby") }, "Ruby: colours taken away", "Ruby", AllBands},
		{func() { d.SeeSpectra(RowBeside) }, "Next to another", "", AllBands},
		{func() { d.SeeSpectra(WhyStones) }, "Why this colour", "", AllSpectra},
		{func() { d.OpenWhy(ruby) }, "Ruby: why this colour", "Ruby", WhyStones},
		{func() { d.ElementAt(0) }, "By element", "", WhyStones},
		{func() { d.SeeSpectra(RamanMinerals) }, "Laser light", "", AllSpectra},
		{func() { d.OpenRaman(quartz) }, "Quartz: laser light", "Quartz", RamanMinerals},
		{func() { d.SeeSpectra(ReflectedMinerals) }, "Light sent back", "", AllSpectra},
		{func() { d.OpenReflected(malachite) }, "Malachite: light sent back", "Malachite", ReflectedMinerals},
		{func() { d.SeeSpectra(TurnedStones) }, "More than one colour", "", AllSpectra},
		{func() { d.SortTurned(NoChange) }, "More than one colour", "", AllSpectra},
		{func() { d.OpenTurned(ruby) }, "Ruby: its colours", "Ruby", TurnedStones},
	} {
		c.to()
		same(t, "its title", d.Head().Title, c.title)
		same(t, "its credit", d.Head().Credit != "", true)
		same(t, c.title+": notes", d.NotesLabel() != "", c.note != "")
		same(t, c.title+": an article", d.Article() != "", c.note != "")
		if c.note != "" {
			same(t, c.title+": of", d.Write().Title, c.note)
		}
		before := d.Page()
		d.Move(1)
		same(t, c.title+": the arrows move", d.Page() != before, c.note != "")
		d.Move(-1)
		same(t, c.title+": and back", d.Page(), before)
		d.First()
		same(t, c.title+": its list", d.Page().Spectra.View, c.list)
	}
}

// FR-008: the arrows go to every row of a stone and come back to it; the lists have
// the one last looked at.
func TestTheStoneLastLookedAt(t *testing.T) {
	t.Parallel()
	d := spectrum()
	met := false
	for i, r := range d.Spectra.Rows {
		if first := d.Spectra.RowsOf(r.Stone)[0]; r.Key() != first.Key() {
			met = true
			d.SeeSpectra(AllBands)
			d.OpenRow(i)
			d.Move(1)
			d.Move(-1)
			same(t, "a second row of a stone", d.Page().Spectra.Row, r.Key())
			d.Keep()
			rows, _ := d.Bookmarks()
			same(t, "its bookmark tells it from the first", rows[0].Name, d.Head().Title+" ("+r.Colour.String()+")")
		}
	}
	same(t, "a stone has two rows", met, true)
	d.SortBands(ByFirstBand)
	d.bandsOf("ruby")
	d.Move(-1)
	d.Move(1)
	same(t, "in the order of the first band", d.Spectra.Row(d.Page().Spectra.Row).Stone, "ruby")
	for id, open := range map[string]func(int){"ruby": d.OpenWhy, "quartz": d.OpenRaman, "malachite": d.OpenReflected} {
		open(d.stone(id))
	}
	for id, page := range map[string]HeldPage{"ruby": d.TheWhyStones(), "quartz": d.TheRamanMinerals(), "malachite": d.TheReflectedMinerals()} {
		same(t, "the one last looked at", page.Of[page.Chosen].At, d.stone(id))
	}
}

// FR-004: what About these figures says counts what is held and names nobody's verdict.
func TestAboutTheSpectra(t *testing.T) {
	t.Parallel()
	d := spectrum()
	all, words := figuresOf(d)
	holds(t, words, "E. T. Wherry", "D. Malacara", "Five records of 47", "Spectral Library Version 7")
	d.OpenWhy(d.stone("ruby"))
	more, words := figuresOf(d)
	same(t, "a stone's has its sentences too", more > all, true)
	holds(t, words, "(Wikipedia, ")
}

// FR-006, FR-009: a kept page of what is no longer held opens on the list it was in.
func TestASpectraPageThatIsGone(t *testing.T) {
	t.Parallel()
	d := spectrum()
	ruby := d.Spectra.RowsOf("ruby")[0].Key()
	for _, c := range []struct{ kept, want SpectraAt }{
		{SpectraAt{View: 99, Order: 99}, SpectraAt{}},
		{SpectraAt{View: OneRow, Row: "gone"}, SpectraAt{View: AllBands}},
		{SpectraAt{View: OneRow, Row: ruby, Beside: "gone"}, SpectraAt{View: OneRow, Row: ruby}},
		{SpectraAt{View: RowBeside}, SpectraAt{View: AllBands}},
		{SpectraAt{View: OneWhy, Stone: "gone"}, SpectraAt{View: WhyStones}},
		{SpectraAt{View: ByElement, Element: "gone"}, SpectraAt{View: ByElement}},
		{SpectraAt{View: OneRaman, Record: "gone"}, SpectraAt{View: RamanMinerals}},
		{SpectraAt{View: OneReflected, Sample: "ruby"}, SpectraAt{View: ReflectedMinerals}},
	} {
		d := opened(Page{Subject: Spectra, Spectra: c.kept})
		d.Return(0)
		same(t, "mended", d.Page().Spectra, c.want)
	}
}

// FR-004: no words of the subject call InkGem an atlas, value a stone or say that one heals.
func TestTheWordsOfTheSpectra(t *testing.T) {
	t.Parallel()
	_, words := figuresOf(spectrum())
	for _, no := range []string{"atlas", "valuable", "healing"} {
		same(t, no, strings.Contains(strings.ToLower(words), no), false)
	}
}
