package faceted

import (
	"math"

	"inkgem/internal/domain/optics"
	"inkgem/internal/domain/space"
)

const (
	half     = 0.5
	quarters = 4
	fullTurn = 360
)

func tan(a optics.Degrees) float64 { return math.Tan(a.Radians()) }

// edge is a place on the girdle with the way straight out of it.
type edge struct{ x, y, nx, ny float64 }

// support is how far from the middle its tangent stands.
func (e edge) support() float64 { return e.x*e.nx + e.y*e.ny }

// at is the place of an outline shrunk to a part of itself.
func (e edge) at(part, z float64) space.Vec { return space.Vec{X: e.x * part, Y: e.y * part, Z: z} }

// level is an outline shrunk to a part of itself at a height.
type level struct{ part, z float64 }

// side is the facet that joins an outline at one level to the outline at another, along the
// tangent of e.
func (e edge) side(kind Kind, crown bool, a, b level) Plane {
	h := e.support()
	p := space.Vec{X: e.nx * h * a.part, Y: e.ny * h * a.part, Z: a.z}
	q := space.Vec{X: e.nx * h * b.part, Y: e.ny * h * b.part, Z: b.z}
	return through(kind, crown, p, q, p.Plus(space.Vec{X: -e.ny, Y: e.nx}, 1), space.Vec{})
}

// upright is the facet of the girdle at e.
func (e edge) upright() Plane {
	return Plane{Out: space.Vec{X: e.nx, Y: e.ny}, At: e.support(), Kind: Girdle}
}

// meet is where the tangents of two places cross.
func meet(a, b edge) edge {
	ha, hb, det := a.support(), b.support(), a.nx*b.ny-a.ny*b.nx
	return edge{x: (ha*b.ny - hb*a.ny) / det, y: (hb*a.nx - ha*b.nx) / det}
}

// outline is a closed curve with no hollow: part goes from 0 to 1 round it from the right.
type outline func(part float64) edge

func ellipse(long float64) outline {
	return func(part float64) edge {
		sin, cos := math.Sincos(2 * math.Pi * part)
		n := math.Hypot(cos/long, sin)
		return edge{half * long * cos, half * sin, cos / long / n, sin / n}
	}
}

var round = ellipse(1)

// cushion is a square with bowed sides and round corners, one across from side to side.
func cushion(power float64) outline {
	return func(part float64) edge {
		sin, cos := math.Sincos(2 * math.Pi * part)
		r := half / math.Pow(math.Pow(math.Abs(cos), power)+math.Pow(math.Abs(sin), power), 1/power)
		nx, ny := math.Copysign(math.Pow(math.Abs(cos), power-1), cos), math.Copysign(math.Pow(math.Abs(sin), power-1), sin)
		n := math.Hypot(nx, ny)
		return edge{r * cos, r * sin, nx / n, ny / n}
	}
}

// bow is a place on the arc from a point at (reach, 0) to its middle at (0, half): turn goes
// from 1 at the point to 0 at the middle.
func bow(reach, turn float64) edge {
	r := reach*reach + half*half
	sin, cos := math.Sincos(turn * math.Asin(reach/r))
	return edge{r * sin, half - r + r*cos, sin, cos}
}

// marquise is two bows that meet in a point at each end.
func marquise(long float64) outline {
	return func(part float64) edge {
		quarter := int(part * quarters)
		turn := 1 - (part*quarters - float64(quarter))
		if quarter%2 == 1 {
			turn = 1 - turn
		}
		e := bow(long*half, turn)
		if turn == 1 { // the point itself faces along the stone
			e = edge{x: long * half, nx: 1}
		}
		return e.mirrored(quarter)
	}
}

// mirrored is a place of the first quarter in another.
func (e edge) mirrored(quarter int) edge {
	if quarter == 1 || quarter == 2 {
		e.x, e.nx = -e.x, -e.nx
	}
	if quarter >= 2 {
		e.y, e.ny = -e.y, -e.ny
	}
	return e
}

// pear is half a circle and two bows that meet in a point at the right.
func pear(long float64) outline {
	return func(part float64) edge {
		if quarter := int(part * quarters); quarter == 1 || quarter == 2 {
			return round(part)
		}
		return marquise(2*long - 1)(part) // the bow reaches the rest of the length
	}
}

// drawnRound is how many facets a rounded girdle is drawn with.
const drawnRound = 32

func (of outline) girdle() (planes []Plane) {
	for i := range drawnRound {
		planes = append(planes, of((float64(i)+half)/drawnRound).upright())
	}
	return planes
}

// polygon is an outline of straight sides.
type polygon []edge

// facing is a side that faces along an angle at a distance.
func facing(a optics.Degrees, off float64) edge {
	sin, cos := math.Sincos(a.Radians())
	return edge{cos * off, sin * off, cos, sin}
}

func regular(n int) (p polygon) {
	for i := range n {
		p = append(p, facing(optics.Degrees(fullTurn*i)/optics.Degrees(n), half))
	}
	return p
}

func (p polygon) girdle() (planes []Plane) {
	for _, e := range p {
		planes = append(planes, e.upright())
	}
	return planes
}

// steps are the facets between one level and the next, for each side.
func (p polygon) steps(kind Kind, crown bool, levels ...level) (planes []Plane) {
	for i := range levels[1:] {
		for _, e := range p {
			planes = append(planes, e.side(kind, crown, levels[i], levels[i+1]))
		}
	}
	return planes
}

// flat is a level facet at a height, the top of a stone or its foot.
func flat(kind Kind, crown bool, z float64) Plane {
	out := space.Up
	if !crown {
		out = out.Times(-1)
	}
	return Plane{Out: out, At: math.Abs(z), Kind: kind, Crown: crown}
}
