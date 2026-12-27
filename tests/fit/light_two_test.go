package fit

import (
	"slices"
	"testing"

	"inkgem/internal/application"
	"inkgem/internal/domain/gems"
	"inkgem/internal/ui/paint"
)

// The pages of the two rays hold their words for every stone that splits a ray, with the light
// and the axis at each of their ends and the thickness at both (FR-091, FR-111 to FR-113).
func TestTwoRaysFit(t *testing.T) {
	over(t, func(r rig) {
		const ends = 100 // more steps than any of them has
		r.Show(application.Light)
		r.SplitLight()
		r.SeeLight(application.TwoStones)
		tiles := r.TheTwoStones()
		r.Letters("the stones that split a ray", tiles.Says)
		for page := 0; page*len(r.g.Spectra.Held.Tiles) < len(tiles.Of); page++ {
			r.Fits("the stones that split a ray", r.p.Held(r.Head(), tiles, page, paint.PickTwo, paint.TwoButtons...))
		}
		for _, tile := range tiles.Of {
			r.PickTwo(slices.IndexFunc(r.Stones.Stones, func(s gems.Stone) bool { return s.Name == tile.Name }))
			for _, slant := range []int{-ends, 2, ends} {
				for _, lean := range []int{-ends, 4, 5, ends} {
					r.SeeLight(application.TwoRays)
					r.ResetTwo()
					r.MoveTwo(application.TwoSlant, slant)
					r.MoveTwo(application.TwoLean, -ends)
					r.MoveTwo(application.TwoLean, lean)
					r.MoveTwo(application.TwoThick, slant)
					page := r.TheTwoRays()
					r.Letters(tile.Name, page.Words+page.Heading+r.Head().Credit)
					r.Fits("two rays in "+tile.Name, r.p.TwoRays(r.Head(), page))
				}
			}
			r.SeeLight(application.Polarisers)
			r.Fits("polarisers with "+tile.Name, r.p.Polarisers(r.Head(), r.ThePolarisers()))
			if r.SeeLight(application.SeenDouble); r.Page().Light.View != application.SeenDouble {
				continue
			}
			for _, thick := range []int{-ends, ends} {
				r.MoveTwo(application.TwoSeen, thick)
				page := r.TheDoubled()
				r.Letters(tile.Name, page.Says+page.Told[1]+r.Head().Credit)
				r.Fits("seen double through "+tile.Name, r.p.Doubled(r.Head(), page))
			}
		}
		r.SeeLight(application.Polarisers)
		r.SeePlain(true)
		for turn := range 36 {
			r.MoveTwo(application.TwoTurn, 1)
			if turn%4 == 0 {
				r.Fits("a stone that splits nothing", r.p.Polarisers(r.Head(), r.ThePolarisers()))
			}
		}
	})
}
