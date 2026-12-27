package fit

import (
	"testing"

	"inkgem/internal/application"
	"inkgem/internal/domain/cut"
	"inkgem/internal/domain/faceted"
	"inkgem/internal/ui/paint"
)

// The pages of the cut stones hold their words for every stone at both ends of what is
// seen and for the usual slice with each setting at each of its ends (FR-050 to FR-054).
func TestCutFit(t *testing.T) {
	over(t, func(r rig) {
		const ends = 1000 // more steps than any setting has
		r.Show(application.Cut)
		draw := func(what string) {
			for _, v := range []application.CutView{application.WholeCut, application.EachColour} {
				r.SeeCut(v)
				page := r.TheCut()
				r.Letters(what, page.Title+page.Words+page.Heading)
				for _, row := range page.Rows {
					r.Letters(what, row.Label+row.Note+row.Value)
				}
				r.Fits(what, r.p.Cut(r.Head(), page))
			}
		}
		for i, stone := range r.Optics.Stones {
			r.SeeCut(application.CutStones)
			r.PickCut(i)
			for _, wave := range []int{-ends, ends} {
				r.MoveCut(int(cut.Kinds), wave)
				draw("a cut " + stone.Key)
			}
		}
		for of := range cut.Kinds {
			for _, end := range []int{-ends, ends} {
				r.ResetCut()
				r.MoveCut(int(of), end)
				draw("a slice at its end")
				for other := range cut.Kinds { // and all of them at once
					r.MoveCut(int(other), end)
				}
				draw("a slice at all its ends")
			}
		}
		r.SeeCut(application.CutStones)
		r.Fits("the stones to cut", r.p.CutStones(r.Head(), r.TheCutStones()))
	})
}

// The pages of the solids hold their words for every cut in its usual shape and with each
// setting at each of its ends, in every light, then for every stone (FR-090, FR-109, FR-110).
func TestSolidsFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Cut)
		r.SeeCut(application.AllCuts)
		cuts := r.TheCuts()
		r.Letters("the cuts", cuts.Words)
		r.Fits("all cuts", r.p.Cuts(r.Head(), cuts))
		facets := func(what string) {
			r.SeeCut(application.SolidCut)
			page := r.TheSolid()
			r.Letters(what, page.Title+page.Words+page.Heading+r.Head().Credit)
			drawn := r.p.Solid(r.Head(), page)
			r.Fits(what, drawn)
		}
		light := func(what string) {
			r.SeeCut(application.SolidLit)
			page := paint.Worked(r.TheSolidLight())
			r.Letters(what, page.Title+page.Falls+page.Heading+r.Head().Credit)
			drawn := r.p.SolidLit(r.Head(), page)
			r.Fits(what, drawn)
		}
		for i, c := range cuts.Cuts {
			r.PickSolid(i)
			facets(c.Name)
			light(c.Name)
			for of := range faceted.Settings {
				for _, way := range []int{-1, 1} {
					r.ResetSolid()
					for before := r.Page(); ; before = r.Page() { // as far as the arrow goes
						if r.MoveSolid(int(of), way); r.Page() == before {
							break
						}
					}
					facets(c.Name + " at an end")
				}
			}
		}
		for sky := range application.WhereFrom + 1 {
			r.SeeSky(sky)
			light("in another light")
		}
		for i, stone := range r.Optics.Stones {
			r.SeeCut(application.CutStones)
			r.PickCut(i)
			r.SeeCut(application.SolidLit)
			r.Fits(stone.Key, r.p.SolidLit(r.Head(), r.TheSolidLight().Page()))
		}
	})
}
