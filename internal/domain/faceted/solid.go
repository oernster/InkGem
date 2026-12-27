// Package faceted is a cut stone in three dimensions, built from the planes of its facets,
// with the light that is followed through it (REQUIREMENTS.md FR-090, FR-109 and FR-110).
// What lies behind every plane is the stone, so that it has no hollow and closes by
// construction. Its shape is ideal: no real stone and no grade.
package faceted

import (
	"errors"
	"fmt"
	"math"

	"inkgem/internal/domain/optics"
	"inkgem/internal/domain/space"
)

// Plane is a facet before the others have cut it: Out points away from the stone and At is
// how far along Out it stands, in widths of the stone. Crown says it is above the girdle.
type Plane struct {
	Out   space.Vec
	At    float64
	Kind  Kind
	Crown bool
}

// through is the plane through three places, its Out turned away from inside.
func through(kind Kind, crown bool, a, b, c, inside space.Vec) Plane {
	out := b.Plus(a, -1).Cross(c.Plus(a, -1)).Unit()
	if out.Dot(inside) > out.Dot(a) {
		out = out.Times(-1)
	}
	return Plane{Out: out, At: out.Dot(a), Kind: kind, Crown: crown}
}

// Tilt is the angle of a facet from the level.
func (p Plane) Tilt() optics.Degrees { return optics.InDegrees(math.Acos(min(1, math.Abs(p.Out.Z)))) }

// Facet is a plane with the corners the others leave of it, in order round it.
type Facet struct {
	Plane
	Corners []space.Vec
}

// Area is that of a facet, in squares one width of the stone a side.
func (f Facet) Area() float64 {
	const half = 0.5
	sum := space.Vec{}
	for i, a := range f.Corners {
		sum = sum.Plus(a.Cross(f.Corners[(i+1)%len(f.Corners)]), half)
	}
	return sum.Dot(f.Out)
}

// Solid is a closed stone. Low and High are the ends of the box it stands in.
type Solid struct {
	Facets    []Facet
	Low, High space.Vec
}

// ErrOpen is a set of planes that is no stone (FR-109).
var ErrOpen = errors.New("the facets do not make a stone")

const (
	far       = 100.0 // half the side of the sheet each plane starts as, in widths of the stone
	oneCorner = 1e-7  // places nearer than this are one corner
	hair      = 1e-12 // less than any distance or slope that tells
	straight  = 1e-9  // a bend less than this is none, as a part of the edges that meet
	noArea    = 1e-14 // and so is one this small whatever the edges
	fewest    = 4     // facets of a solid
	triangle  = 3     // corners of the least facet
)

// Close cuts each plane by all the others. It refuses planes that leave the stone open, two
// that are one and one of which nothing is left (FR-109).
func Close(planes []Plane) (*Solid, error) {
	s := &Solid{Low: space.Vec{X: far, Y: far, Z: far}, High: space.Vec{X: -far, Y: -far, Z: -far}}
	for i, p := range planes {
		corners := sheet(p)
		for j, q := range planes {
			if i == j {
				continue
			}
			if p.Out.Dot(q.Out) > 1-hair && math.Abs(p.At-q.At) < oneCorner {
				return nil, fmt.Errorf("%w: facets %d and %d are one", ErrOpen, i, j)
			}
			corners = trim(corners, q)
		}
		corners = tidy(corners)
		if len(corners) < triangle {
			return nil, fmt.Errorf("%w: nothing is left of facet %d", ErrOpen, i)
		}
		if !s.reaches(corners) {
			return nil, fmt.Errorf("%w: open at facet %d", ErrOpen, i)
		}
		s.Facets = append(s.Facets, Facet{Plane: p, Corners: corners})
	}
	if len(s.Facets) < fewest {
		return nil, fmt.Errorf("%w: %d facets", ErrOpen, len(s.Facets))
	}
	return s, nil
}

// reaches widens the box to hold some corners; false for one so far off that the stone is
// open there.
func (s *Solid) reaches(corners []space.Vec) bool {
	const open = far / 2
	for _, c := range corners {
		if max(math.Abs(c.X), math.Abs(c.Y), math.Abs(c.Z)) > open {
			return false
		}
		s.Low = space.Vec{X: min(s.Low.X, c.X), Y: min(s.Low.Y, c.Y), Z: min(s.Low.Z, c.Z)}
		s.High = space.Vec{X: max(s.High.X, c.X), Y: max(s.High.Y, c.Y), Z: max(s.High.Z, c.Z)}
	}
	return true
}

// sheet is a large square in a plane.
func sheet(p Plane) []space.Vec {
	const mostlyAcross = 0.7
	aside := space.Vec{X: 1}
	if math.Abs(p.Out.X) > mostlyAcross {
		aside = space.Vec{Y: 1}
	}
	u := p.Out.Cross(aside).Unit()
	v := p.Out.Cross(u)
	at := p.Out.Times(p.At)
	return []space.Vec{
		at.Plus(u, far).Plus(v, far), at.Plus(u, -far).Plus(v, far),
		at.Plus(u, -far).Plus(v, -far), at.Plus(u, far).Plus(v, -far),
	}
}

// trim keeps the part of a shape that is behind a plane.
func trim(shape []space.Vec, q Plane) (kept []space.Vec) {
	for i, a := range shape {
		b := shape[(i+1)%len(shape)]
		da, db := q.Out.Dot(a)-q.At, q.Out.Dot(b)-q.At
		if da <= hair {
			kept = append(kept, a)
		}
		if da < -hair && db > hair || da > hair && db < -hair {
			kept = append(kept, a.Plus(b.Plus(a, -1), da/(da-db)))
		}
	}
	return kept
}

// tidy drops corners that are one and those on a straight edge.
func tidy(shape []space.Vec) (kept []space.Vec) {
	for i, a := range shape {
		if a.Plus(shape[(i+len(shape)-1)%len(shape)], -1).Long() > oneCorner {
			kept = append(kept, a)
		}
	}
	for i := 0; i < len(kept) && len(kept) >= triangle; {
		a, b, c := kept[(i+len(kept)-1)%len(kept)], kept[i], kept[(i+1)%len(kept)]
		if ab, bc := b.Plus(a, -1), c.Plus(b, -1); ab.Cross(bc).Long() < straight*ab.Long()*bc.Long()+noArea {
			kept = append(kept[:i], kept[i+1:]...)
			continue
		}
		i++
	}
	return kept
}

// Counted is how many facets the trade counts, all but those of the girdle, with those
// above it and below it apart.
func (s *Solid) Counted() (above, below int) {
	for _, f := range s.Facets {
		switch {
		case f.Kind == Girdle:
		case f.Crown:
			above++
		default:
			below++
		}
	}
	return above, below
}
