package faceted

import (
	"math"

	"inkgem/internal/domain/optics"
	"inkgem/internal/domain/space"
)

// The princess: the angles of the facets by the table and across the corners are those of
// U.S. patent 10,321,743. How near the corner of the table the latter pass and how the
// pavilion steepens from the point to the girdle are chosen here.
const (
	princessStar optics.Degrees = 24.6
	princessKite optics.Degrees = 28.6
	drawnIn                     = 0.93
)

// princessSlopes are how far out from the middle each part of the pavilion's middle line
// goes and how much it rises for each part outwards.
var princessSlopes = []struct{ to, slope float64 }{{0.22, 0.83}, {0.33, 1.25}, {0.41, 1.75}}

// princess is a square stone: a crown of twelve facets and a pavilion whose facets fan out
// from the corners of the girdle.
func princess(s Shape) []Plane {
	of := regular(quarters)
	return append(append(s.princessCrown(of), s.princessPavilion(of)...), of.girdle()...)
}

func (s Shape) princessCrown(of polygon) (planes []Plane) {
	g := s.Girdle * half
	high := g + s.High
	// The facets by the girdle and by the table meet where the crown is as high as it is.
	in := (s.High - half*(1-s.Table)*tan(princessStar)) / (tan(s.Crown) - tan(princessStar))
	mid := level{1 - 2*in, g + in*tan(s.Crown)}
	planes = append(planes, flat(Table, true, high))
	planes = append(planes, of.steps(UpperGirdle, true, level{1, g}, mid)...)
	planes = append(planes, of.steps(Star, true, mid, level{s.Table, high})...)
	sin, cos := math.Sincos(princessKite.Radians())
	for _, e := range corners(1) {
		at := s.Table * half * math.Sqrt2 * drawnIn
		out := space.Vec{X: e.nx * sin, Y: e.ny * sin, Z: cos}
		planes = append(planes, Plane{Out: out, At: out.Dot(space.Vec{X: e.nx * at, Y: e.ny * at, Z: high}), Kind: Kite, Crown: true})
	}
	return planes
}

// corners are the ways to the corners of a square.
func corners(off float64) (out polygon) {
	const first, right = optics.Degrees(45), optics.Degrees(90)
	for i := range quarters {
		out = append(out, facing(first+optics.Degrees(i)*right, off))
	}
	return out
}

func (s Shape) princessPavilion(of polygon) (planes []Plane) {
	g := s.Girdle * half
	foot := space.Vec{Z: -g - half*math.Sqrt2*tan(s.Pavilion)} // along the ridge from the corner
	for _, e := range of {
		middle := []space.Vec{foot}
		from := 0.0
		for _, st := range princessSlopes {
			last := middle[len(middle)-1]
			middle = append(middle, space.Vec{X: e.nx * st.to, Y: e.ny * st.to, Z: last.Z + (st.to-from)*st.slope})
			from = st.to
		}
		corner := func(hand float64) space.Vec {
			return space.Vec{X: e.x - e.ny*half*hand, Y: e.y + e.nx*half*hand, Z: -g}
		}
		for _, hand := range []float64{-1, 1} {
			for i, m := range middle[1:] {
				kind := Chevron
				if i == 0 {
					kind = Main
				}
				planes = append(planes, through(kind, false, corner(hand), middle[i], m, space.Vec{}))
			}
		}
		planes = append(planes, through(LowerGirdle, false, corner(1), corner(-1), middle[len(middle)-1], space.Vec{}))
	}
	return planes
}
