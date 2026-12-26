package fit

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/ui/atlas"

	"inkgem/internal/application"
	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/identify"
	"inkgem/internal/ui/paint"
)

// types enters a figure on the number pad and leaves it showing; reads sets it.
func (r rig) types(f application.Figure, figure string) {
	r.TypeFigure(f)
	for r.TheEntry().Typed != "" { // how far off it may be stands there from the start
		r.TypeKey("", true)
	}
	for _, l := range figure {
		r.TypeKey(string(l), false)
	}
}

func (r rig) reads(t identify.Test, figure string) {
	r.types(application.FigureOf(t, false), figure)
	r.PutTyped()
}

// FR-070, FR-075: the page of what was measured holds its words with nothing set, with
// each thing set and with every figure at both of its ends.
func TestWhatWasMeasuredFits(t *testing.T) {
	over(t, func(r rig) {
		const ends = 3000 // more steps than any figure has
		draw := func(what string) {
			page := r.TheMeasures()
			r.Letters(what, page.Title)
			for _, of := range page.Readings {
				r.Letters(what, of.Test.String()+of.How+of.Value.Label+of.Value.Value+of.Off.Label+of.Off.Value)
			}
			r.Fits(what, r.p.Measures(r.Head(), page))
		}
		r.Show(application.Identify)
		draw("nothing measured")
		r.SeeWhatFits()
		draw("nothing measured and what fits asked for")
		for _, end := range []int{-ends, ends} {
			for f := range application.Figures {
				r.MoveFigure(f, 0) // one left out starts here
				r.MoveFigure(f, end)
			}
			draw("every figure at an end")
		}
		for c := range gems.Colours {
			r.SetColour(c)
			r.SetRays(gems.Rays(c) % (gems.Two + 1))
			draw(c.String())
		}
	})
}

// FR-070: the number pad holds its words for each figure, taken or refused.
func TestTheNumberPadFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Identify)
		for f := range application.Figures {
			for _, figure := range []string{"", ".", "8888888"} {
				r.types(f, figure)
				page := r.TheEntry()
				r.Letters("a figure", page.Title+page.Range+page.How+page.Without)
				r.Fits("a figure", r.p.Entry(r.Head(), page))
				r.PutTyped()
				page = r.TheEntry()
				if page.Refused == "" {
					r.Errorf("%q is taken", figure)
				}
				r.Letters("one refused", page.Refused)
				r.Fits("one refused", r.p.Entry(r.Head(), page))
			}
		}
	})
}

// FR-071 to FR-075: every page of the list holds its words and leads to the next for any
// number of measurements; each gemstone stands on one page and only one.
func TestTheListsFit(t *testing.T) {
	over(t, func(r rig) {
		draw := func(what string) {
			page := r.TheFits()
			for _, row := range page.Rows {
				r.Letters(what, row.Name)
				for _, c := range row.Cells {
					r.Letters(what, c.Against+c.Of)
				}
			}
			var seen []int
			r.EachPage(what, func(at int) atlas.Drawn {
				d := r.p.Fits(r.Head(), page, at)
				for _, s := range d.Spots {
					if s.Act == paint.OpenCandidate {
						seen = append(seen, s.At)
						if foot := r.p.Geometry().Identify.Fits.Foot; s.Box.Max.Y > foot {
							r.Errorf("%s: a row reaches %d, past %d", what, s.Box.Max.Y, foot)
						}
					}
				}
				return d
			})
			if len(seen) != len(page.Rows) || !slices.IsSorted(seen) || slices.Max(seen) != len(seen)-1 {
				r.Errorf("%s: %d of %d gemstones are on the pages", what, len(seen), len(page.Rows))
			}
			if d := r.p.Fits(r.Head(), page, len(page.Rows)); len(d.Spots) == 0 || len(d.Cut) > 0 {
				r.Errorf("%s: no page past the last", what)
			}
		}
		set := []func(){
			func() { r.reads(identify.Index, "1.58") }, func() { r.reads(identify.Gravity, "2.61") }, func() { r.SetColour(gems.Colourless) },
			func() { r.SetRays(gems.Two) }, func() { r.reads(identify.Birefringence, "0.0052") }, func() { r.reads(identify.Second, "1.5865") },
		}
		for start := range set { // each alone, then with those after it
			r.Show(application.Identify)
			r.ClearMeasured()
			for n := range set {
				set[(start+n)%len(set)]()
				r.SeeWhatFits()
				draw("measurements")
				r.Keep()
				r.First()
			}
		}
		r.ClearMeasured()
		r.reads(identify.Index, "3.5")
		r.SeeWhatFits()
		draw("nothing that fits")
		r.Keep()
		rows, keeps := r.Bookmarks()
		for i := range rows { // each kept page has a name its line holds
			r.Fits("the bookmarks", r.p.Bookmarks(rows[i:i+1], keeps, true, "", 0))
		}
	})
}

// A stone's figures and conditions grow with the data: rows of long words take the room
// they ask for and no more stand on a page than it holds.
func TestLongWordsTakeMoreRoom(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Identify)
		r.SetRays(gems.One)
		r.SeeWhatFits()
		page := r.TheFits()
		long := application.FitRow{Name: "Laboratory-grown yttrium aluminium garnet", Cells: []application.FitCell{{Against: "2.59 to 2.63 in very impure varieties", Of: "of chrysoberyl"}}}
		for _, cells := range []int{1, int(identify.Tests)} {
			page.Tests, page.Rows = nil, nil
			row := long
			row.Cells = slices.Repeat(long.Cells, cells)
			for i := range cells {
				page.Tests = append(page.Tests, identify.Test(i))
			}
			page.Rows = slices.Repeat([]application.FitRow{row}, 40)
			r.EachPage("long words", func(at int) atlas.Drawn { return r.p.Fits(r.Head(), page, at) })
		}
	})
}

// FR-073: a list says that it is no verdict and gives no chance in a hundred.
func TestAListIsNoVerdict(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Identify)
		r.reads(identify.Index, "1.58")
		r.SeeWhatFits()
		page := r.TheFits()
		if page.Words != identify.NoVerdict || !strings.Contains(page.Words, "not a verdict") {
			r.Errorf("the list says %q", page.Words)
		}
		before := r.p.Fits(r.Head(), page, 0).Frame
		page.Words = ""
		if slices.Equal(before.Pix, r.p.Fits(r.Head(), page, 0).Frame.Pix) {
			r.Error("the page does not draw it")
		}
	})
}
