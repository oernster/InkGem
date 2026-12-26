package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/figures"

	. "inkgem/internal/application"
	"inkgem/internal/domain/gems"
)

// beside are the names side by side.
func beside(d desk) string {
	var names []string
	for _, s := range d.TheBeside().Of {
		names = append(names, s.Name)
	}
	return strings.Join(names, " ")
}

// row is one of those side by side.
func row(t *testing.T, of BesidePage, name string) BesideRow {
	t.Helper()
	for _, r := range of.Rows {
		if r.Name == name {
			return r
		}
	}
	t.Fatalf("no row %q", name)
	return BesideRow{}
}

// FR-026, FR-025: given emerald, ruby, diamond and tanzanite side by side, each row has its
// condition, a stone with two indices says so and what is of the mineral says so.
func TestFourSideBySide(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Gemstones)
	d.SeeGemstones(SideBySide)
	of := d.TheBeside()
	same(t, "the stones", beside(d), "Diamond Ruby Emerald Tanzanite")
	same(t, "hardness is on", row(t, of, "Hardness").Note, "Mohs")
	same(t, "dispersion is between", row(t, of, "Dispersion").Note, "B to G")
	index := row(t, of, "Index").Cells
	same(t, "diamond's one index", index[0], BesideCell{Text: "2.418", Short: "2 …"})
	same(t, "emerald's two", index[2].Text+", "+index[2].Under, "1.564 to 1.602, two of them")
	same(t, "of beryl", row(t, of, "Dispersion").Cells[2].Under, "of beryl")
	same(t, "not known", row(t, of, "Dispersion").Cells[3].Text, gems.NotKnown)
	same(t, "a question", of.Asks, "")
	same(t, "room for more", of.More, false)
	same(t, "one can go", of.Fewer, true)
	d.TapBeside(0)
	d.OpenGemstone("alexandrite")
	d.BesideOthers()
	same(t, "two that are the mineral's", row(t, d.TheBeside(), "Index").Cells[3].Under, "two, of chrysoberyl")
}

// FR-026: any one gives way to another; one is taken away while two are left and one added
// while four are not there.
func TestChangingWhatStandsSideBySide(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Gemstones)
	d.SeeGemstones(WhichChanges)
	holds(t, d.TheBeside().Asks, "Which one gives way?")
	d.TapBeside(1)
	picking := d.TheFamilies()
	same(t, "one is picked", picking.Picking, true)
	marked := 0
	for _, r := range picking.Rows {
		for _, p := range r {
			for _, tile := range p.Of {
				if tile.On {
					marked++
				}
			}
		}
	}
	same(t, "those that stand there are marked", marked, 4)
	d.Pick(d.at(t, "opal"))
	same(t, "opal for ruby", beside(d), "Diamond Opal Emerald Tanzanite")
	for _, left := range []string{"Opal Emerald Tanzanite", "Emerald Tanzanite"} {
		d.SeeGemstones(WhichGoes)
		holds(t, d.TheBeside().Asks, "Which one goes?")
		d.TapBeside(0)
		same(t, "one fewer", beside(d), left)
		same(t, "room for more", d.TheBeside().More, true)
	}
	same(t, "two stay", d.TheBeside().Fewer, false)
	d.AddBeside()
	d.Pick(d.at(t, "pearl"))
	same(t, "one more", beside(d), "Emerald Tanzanite Pearl")
	d.TapBeside(2)
	same(t, "a tap opens it", d.TheGemstone().Name, "Pearl")
	d.BesideOthers()
	same(t, "it stands there already", beside(d), "Emerald Tanzanite Pearl")
	for _, id := range []string{"ruby", "topaz"} {
		d.OpenGemstone(id)
		d.BesideOthers()
	}
	same(t, "the last gives way where four stand", beside(d), "Emerald Tanzanite Pearl Topaz")
}

// ranked is the desk at a ranking.
func ranked(by gems.Field) desk {
	d := opened()
	d.Show(Gemstones)
	d.SeeGemstones(RankedGemstones)
	d.RankBy(by)
	return d
}

// FR-027, FR-028: by hardness diamond is first; the page says that the steps are an order
// and not equal and that hard is not tough; the scale goes from 1 to 10.
func TestByHardness(t *testing.T) {
	t.Parallel()
	d := ranked(gems.Hardness)
	of := d.TheRanked()
	same(t, "the first", of.Rows[0].Name, "Diamond")
	same(t, "as long as the scale", of.Rows[0].High, 1.0)
	holds(t, of.Words, "an order and not equal", "Hard means slow to scratch, not slow to break")
	same(t, "from", of.Ticks[0], Tick{Label: "1"})
	same(t, "to", of.Ticks[len(of.Ticks)-1], Tick{Label: "10", At: 1})
	same(t, "how it stands", of.Order, "Hardest first")
	d.TurnRanking()
	turned := d.TheRanked()
	same(t, "turned round", turned.Rows[len(turned.Rows)-1].Name, "Diamond")
	same(t, "and says so", turned.Order, "Softest first")
}

// FR-027: given any of the five figures, each stone with a value has a bar on the scale, a
// range as one, the greatest first; those without are counted.
func TestEachRanking(t *testing.T) {
	t.Parallel()
	const mostTicks = 11
	for f := range gems.Fields {
		d := ranked(f)
		of := d.TheRanked()
		held := d.Stones.Rank(f)
		same(t, "the rows by "+f.String(), len(of.Rows), len(held.Rows))
		same(t, "the choice", of.Choices[f].On, true)
		if n := len(of.Ticks); n < 2 || n > mostTicks {
			t.Errorf("%s: %d marks", f, n)
		}
		for i, r := range of.Rows {
			if r.Low < 0 || r.Low > r.High || r.High > 1 || r.High == 0 {
				t.Errorf("%s by %s: from %v to %v", r.Name, f, r.Low, r.High)
			}
			same(t, r.Name+" is a range", r.Low < r.High, strings.Contains(r.Value, "to"))
			same(t, "where it opens", d.Stones.Stones[r.At].Name, r.Name)
			if i > 0 && r.High > of.Rows[i-1].High {
				t.Errorf("%s stands after %s by %s", r.Name, of.Rows[i-1].Name, f)
			}
		}
		if n := len(held.NotKnown); n > 0 {
			holds(t, of.Words, "more the figure is not known")
		}
		if f != gems.Hardness {
			same(t, "how it stands", of.Order, "Greatest first")
			d.TurnRanking()
			same(t, "turned", d.TheRanked().Order, "Least first")
		}
		same(t, "its source", strings.HasPrefix(d.Head().Credit, "Figures: "), true)
	}
	d := ranked(gems.Hardness)
	d.Stones = gems.New([]gems.Stone{{ID: "a", Name: "A", Gem: true, Kind: gems.Mineral}})
	holds(t, d.TheRanked().Words, "Of 1 stone more the figure is not known.")
	holds(t, ranked(gems.Birefringence).TheRanked().Words, "a ray stays one, so there is no gap")
	holds(t, ranked(gems.Dispersion).Head().Credit, "G. F. Herbert Smith, 1919")
}

// FR-027: the scale's marks are even steps of 1, 2 or 5 of a power of ten, whatever the
// figures; one that is said to be up to a value starts at nothing.
func TestTheScale(t *testing.T) {
	t.Parallel()
	d := ranked(gems.Gravity)
	for _, c := range []struct {
		most  int64
		marks string
	}{
		{4, "0 0.5 1.0 1.5 2.0 2.5 3.0 3.5 4.0"}, {20, "0 2 4 6 8 10 12 14 16 18 20"}, {130, "0 20 40 60 80 100 120 140"}, {41, "0 5 10 15 20 25 30 35 40 45"},
	} {
		s := gems.Stone{ID: "a", Name: "A", Gem: true, Kind: gems.Mineral}
		s.Figures[gems.Gravity] = gems.Figure{Ranges: []gems.Range{{High: figures.Decimal{Digits: c.most}, Low: figures.Decimal{Digits: c.most}, Mark: gems.UpTo}}}
		d.Stones = gems.New([]gems.Stone{s})
		of := d.TheRanked()
		var marks []string
		for _, tick := range of.Ticks {
			marks = append(marks, tick.Label)
		}
		same(t, "its marks", strings.Join(marks, " "), c.marks)
		same(t, "up to", of.Rows[0].Low, 0)
	}
}

// FR-027: the ranking turns to the stone last looked at.
func TestTheRankingKeepsItsStone(t *testing.T) {
	t.Parallel()
	d := ranked(gems.Hardness)
	d.OpenGemstone("opal")
	d.SeeGemstones(RankedGemstones)
	of := d.TheRanked()
	same(t, "chosen", of.Rows[of.Chosen].Name, "Opal")
	same(t, "one of them", slices.ContainsFunc(of.Choices, func(c StoneChoice) bool { return c.On }), true)
}
