package fit

import (
	"strings"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkgem/internal/application"
	"inkgem/internal/domain/gems"
	"inkgem/internal/ui/paint"
)

// placeOfStone is where a stone stands among the atlas's own, as the pages number them.
func placeOfStone(r rig, id string) int {
	for i := range r.Stones.Stones {
		if r.Stones.Stones[i].ID == id {
			return i
		}
	}
	r.Fatalf("no stone %s", id)
	return 0
}

// apart holds a page's places for a tap to not lying over one another.
func (r rig) apart(what string, of atlas.Drawn) {
	r.Helper()
	for i, a := range of.Spots {
		for _, b := range of.Spots[:i] {
			if a.Box.Overlaps(b.Box) {
				r.Errorf("%s: %v lies over %v", what, a, b)
			}
		}
	}
}

// fitting holds a page to its words, to its places and to the letters of its figures.
func (r rig) fitting(what string, of atlas.Drawn, rows ...worded.Row) {
	r.Helper()
	r.Fits(what, of)
	r.apart(what, of)
	for _, row := range rows {
		r.Letters(what, row.Label+row.Note+row.Value)
	}
}

// titled holds the title over a stone's page to the room between the icon and the word for
// its kind of figure.
func (r rig) titled(name string) {
	r.Helper()
	const between = 20
	c, g, kind := canvas.NewWhite(r.Fonts, 1, 1), r.p.Geometry(), r.Head().Kind
	side := g.Width - atlas.KindRight - c.TextWidth(kind, atlas.SmallPx, false)
	left := g.Icon.Max.X
	if g.Wide() {
		left, side = atlas.KindLeft+c.TextWidth(kind, atlas.KindPx, false), g.Width
	}
	if half := c.StyledWidth(name, atlas.TitlePx, canvas.SerifBold) / 2; g.Width/2-half < left+between || g.Width/2+half > side-between {
		r.Errorf("the title %q lies over what is beside it", name)
	}
}

// FR-020, FR-021: every page of the families holds its words, whether a gemstone is looked
// for or picked.
func TestTheFamiliesFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Gemstones)
		for _, v := range []application.GemstonesView{application.AllFamilies, application.PickGemstone} {
			r.SeeGemstones(v)
			r.EachPage("the families", func(page int) atlas.Drawn {
				of := r.p.Families(r.Head(), r.TheFamilies(), page)
				r.apart("the families", of)
				return of
			})
		}
	})
}

// FR-022 to FR-025, FR-029: every gemstone's page and all its figures hold their words,
// whatever comes of asking for its article.
func TestEveryGemstoneFits(t *testing.T) {
	over(t, func(r rig) {
		for i, s := range r.Stones.Gemstones() {
			r.OpenGemstone(s.ID)
			page := r.TheGemstone()
			r.titled(page.Name)
			r.Letters(s.ID, page.Look+page.Brief+page.What+page.Note+page.Credit+page.Formula.Value+strings.Join(page.Words, " ")+r.Head().Credit)
			r.fitting(s.ID, r.p.Gemstone(r.Head(), page, atlaskit.Coming[i%len(atlaskit.Coming)]), page.Rows...)
			r.SeeGemstones(application.GemstoneFigures)
			r.sheet(s, r.TheGemstoneFigures(), paint.GemstoneSheet)
		}
	})
}

// sheet holds every page of all that is held of a stone.
func (r rig) sheet(s *gems.Stone, of application.SheetPage, own paint.SheetActs) {
	r.Helper()
	for _, g := range of.Groups {
		for _, row := range g.Rows {
			r.Letters(s.ID, g.Title+row.Label+row.Note+row.Value)
		}
	}
	r.EachPage("all figures of "+s.ID, func(page int) atlas.Drawn {
		drawn := r.p.Everything(r.Head(), of, page, own)
		r.apart("all figures of "+s.ID, drawn)
		return drawn
	})
}

// FR-026: every gemstone stands beside others in the first column and in the last; two to
// four of them do, also while one of them is asked for.
func TestSideBySideFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Gemstones)
		draw := func(what string) {
			page := r.TheBeside()
			for _, row := range page.Rows {
				for _, cell := range row.Cells {
					r.Letters(what, row.Name+row.Note+cell.Text+cell.Short+cell.Under)
				}
			}
			r.fitting(what, r.p.Beside(r.Head(), page))
		}
		for _, s := range r.Stones.Gemstones() {
			for _, place := range []int{0, gems.MostBeside - 1} {
				r.SeeGemstones(application.WhichChanges)
				r.TapBeside(place)
				r.Pick(placeOfStone(r, s.ID))
				draw(s.ID + " beside others")
				r.SeeGemstones(application.WhichChanges)
				r.TapBeside(place)
				r.Pick(placeOfStone(r, "opal"))
			}
		}
		for _, asks := range []application.GemstonesView{application.WhichChanges, application.WhichGoes} {
			r.SeeGemstones(asks)
			draw("a question")
		}
	})
}

// FR-027, FR-028: every page of each ranking holds its words from either end.
func TestTheRankingsFit(t *testing.T) {
	over(t, func(r rig) {
		r.SeeGemstones(application.RankedGemstones)
		for f := range gems.Fields {
			r.RankBy(f)
			for range 2 {
				r.TurnRanking()
				r.Letters(f.String(), r.TheRanked().Words+r.Head().Credit)
				r.EachPage("ranked by "+f.String(), func(page int) atlas.Drawn {
					of := r.p.Ranked(r.Head(), r.TheRanked(), page)
					r.apart("ranked by "+f.String(), of)
					return of
				})
			}
		}
	})
}

// NFR-USE: the buttons of a stone's page are no smaller than the shared atlas's own.
func TestTheGemstonesButtonsAreLargeEnough(t *testing.T) {
	const least = 96
	over(t, func(r rig) {
		r.OpenGemstone("emerald") // it has every link
		all := r.p.Gemstone(r.Head(), r.TheGemstone(), "").Spots
		r.SeeMineral("corundum")
		for _, s := range append(all, r.p.Mineral(r.Head(), r.TheMineral(), "").Spots...) {
			if size := s.Box.Size(); s.Act >= atlas.Own && (size.X < least || size.Y < least) {
				t.Errorf("%d is %v", s.Act, size)
			}
		}
	})
}
