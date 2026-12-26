package fit

import (
	"testing"

	"inkgem/internal/application"
)

// slants are angles from straight on to almost along the surface, in steps of the arrows.
var slants = []int{0, 3, 20, 25, 45, 60, 89}

// The pages of what a stone does to light hold their words for every stone, going in and
// coming out at every sort of angle, at both ends of what is seen and at the lamp's own
// wavelength (FR-040 to FR-046).
func TestLightFit(t *testing.T) {
	over(t, func(r rig) {
		const ends = 100 // more steps than there are wavelengths or angles
		r.Show(application.Light)
		for i, stone := range r.Optics.Stones {
			r.SeeLight(application.LightStones)
			r.PickLight(i)
			for _, wave := range []int{-ends, 0, ends} {
				r.ResetLight()
				r.ShiftLight(wave)
				r.SeeLight(application.ThrownBack)
				back := r.TheThrownBack()
				r.Letters(stone.Key, back.Title+back.In+back.Words+back.Whose+r.Head().Credit)
				r.Fits("thrown back by "+stone.Key, r.p.ThrownBack(r.Head(), back))
				r.SeeLight(application.OneRay)
				for _, into := range []bool{true, false} {
					r.SendLight(into)
					for _, slant := range slants {
						r.TurnLight(-ends)
						r.TurnLight(slant)
						ray := r.TheLight()
						r.Letters(stone.Key, ray.Title+ray.Words+ray.Whose+ray.Arrives+ray.Leaves+ray.Goes+ray.Thrown)
						r.Fits("a ray in "+stone.Key, r.p.Light(r.Head(), ray))
					}
				}
			}
		}
		r.SeeLight(application.LightStones)
		r.Fits("the stones", r.p.LightStones(r.Head(), r.TheLightStones()))
	})
}

// The index by colour holds its words with one stone to three, each beside every other of
// another record.
func TestByColourFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Light)
		draw := func(what string) {
			r.SeeLight(application.ByColour)
			for _, wave := range []int{-len(r.Optics.Stones) - 3, 60} { // to both ends
				r.ShiftLight(wave)
				page := r.TheByColour()
				for _, s := range page.Stones {
					r.Letters(what, s.Titled+s.Whose+s.Index+s.Spread)
				}
				r.Fits(what, r.p.ByColour(r.Head(), page))
			}
		}
		for i, a := range r.Optics.Stones {
			r.SeeLight(application.ColourStones)
			r.PickLight(i)
			r.Fits("stones to choose", r.p.LightStones(r.Head(), r.TheLightStones()))
			draw("by colour, " + a.Key)
		}
		// The two farthest apart share a scale (FR-043).
		for _, key := range []string{"rutile", "fluorite"} {
			r.SeeLight(application.ColourStones)
			r.PickLight(placeOf(r, key))
			draw("by colour with " + key)
		}
		r.SeeLight(application.ColourStones)
		for len(r.TheByColour().Stones) > 1 { // taken away one by one
			for i, s := range r.TheLightStones().Rows {
				if s.On {
					r.PickLight(i)
					break
				}
			}
			draw("fewer stones")
			r.SeeLight(application.ColourStones)
		}
	})
}

func placeOf(r rig, key string) int {
	for i, s := range r.Optics.Stones {
		if s.Key == key {
			return i
		}
	}
	r.Fatalf("no index of %s", key)
	return 0
}
