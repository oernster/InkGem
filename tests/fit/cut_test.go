package fit

import (
	"testing"

	"inkgem/internal/application"
	"inkgem/internal/domain/cut"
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
