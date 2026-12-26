package fit

import (
	"image"
	"testing"

	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkgem/internal/application"
	"inkgem/internal/domain/crystals"
	"inkgem/internal/ui/paint"
)

// FR-060 to FR-062: the pages of the systems, of the lattices and of the structures hold
// their words.
func TestCrystalsFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Crystals)
		title, all := r.TheSystems()
		r.Fits("the systems", r.p.Systems(r.Head(), title, all))
		r.TheFourteenLattices()
		r.Fits("the lattices", r.p.Lattices(r.Head(), r.TheLattices()))
		r.Letters("the lattices", r.TheLattices().Words+r.TheLattices().Brief)
		r.EveryStructure()
		r.EachPage("the structures", func(page int) atlas.Drawn { return r.p.Structures(r.Head(), r.TheStructures(), page) })
		r.OpenStructure(len(r.TheStructures().Of) - 1)
		r.EveryStructure()
		r.Fits("the last page", r.p.Structures(r.Head(), r.TheStructures(), -1))
	})
}

// FR-062, FR-064: every structure's page holds its words from both sides, one cell and
// several, whatever its last button says.
func TestEveryStructureFits(t *testing.T) {
	over(t, func(r rig) {
		for i := range r.TheStructures().Of {
			r.OpenStructure(i)
			for _, corner := range []bool{false, true} {
				r.SeeFromCorner(corner)
				for n := range 2 {
					r.AnotherSize()
					page := r.TheCrystal()
					r.Letters(page.Name, page.Words+page.Seen+r.Head().Credit)
					if n == 0 {
						page.Mineral = page.Name
					}
					r.Fits(page.Name, r.p.Crystal(r.Head(), page, atlaskit.Coming[i%len(atlaskit.Coming)]))
				}
			}
		}
	})
}

// FR-062: a figure stands beside its whole name; the edges of a cell alone may leave too
// little room for that, whose name then is "Edges".
func TestTheTwoDensitiesKeepTheirNames(t *testing.T) {
	over(t, func(r rig) {
		c := canvas.NewWhite(r.Fonts, 1, 1)
		for i := range r.TheStructures().Of {
			r.OpenStructure(i)
			for n, row := range r.TheCrystal().Rows {
				wide := c.TextWidth(row.Label, atlas.KeyPx, false) + c.TextWidth(row.Value, atlas.KeyPx, true)
				if room := r.p.Geometry().Crystals.Of.Room - atlas.Between; n > 0 && wide > room {
					r.Errorf("%s: %q leaves its figure too little room", r.TheCrystal().Name, row.Label)
				}
			}
		}
	})
}

// FR-065: a mineral with no structure held shows a cell of any of the seven systems and
// all that is said of it.
func TestACellInPlaceOfAStructureFits(t *testing.T) {
	over(t, func(r rig) {
		for s := range crystals.Systems {
			r.OpenCrystalOf("Hydrogrossular (mineral)", s.String())
			for _, says := range atlaskit.Coming {
				r.Fits(s.String(), r.p.Crystal(r.Head(), r.TheCrystal(), says))
			}
		}
	})
}

// FR-065: what a mineral's page draws of its crystal is marked Schematic where it is no
// more than its system's cell; nothing is drawn of one that is no crystal.
func TestACardOfACrystal(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		of        crystals.Drawing
		schematic bool
	}{{crystals.Drawing{System: crystals.Triclinic, Crystal: true}, true}, {crystals.Drawing{}, false}} {
		got := drawn(t, "a card", func(on canvas.Canvas) {
			if paint.DrawCrystal(on, drawRoom, c.of) != c.schematic {
				t.Error("marked wrongly")
			}
		})
		if blank := len(got) == 1; blank != !c.of.Crystal {
			t.Errorf("%v: drawn in %d colours", c.of, len(got))
		}
	}
}

// NFR-USE: the buttons of the crystals are no smaller than the shared atlas's own.
func TestTheButtonsAreLargeEnough(t *testing.T) {
	const least = 96
	over(t, func(r rig) {
		r.OpenStructure(1)
		for _, s := range r.p.Crystal(r.Head(), r.TheCrystal(), "").Spots {
			if s.Act.Block() != paint.CrystalsActs && s.Act != atlas.Move {
				continue
			}
			if size := s.Box.Size(); size.X < least || size.Y < least {
				t.Errorf("%d is %v", s.Act, image.Pt(size.X, size.Y))
			}
		}
	})
}
