package collection

import "math"

// Shape is that of a stone seen from above. What is kept has its number, so a new one goes
// at the end.
type Shape int

const (
	NotKnown Shape = iota
	Round
	Oval
	Octagon
	Cushion
	Pear
	Marquise
	Rectangle
	Cabochon
	Rough
	Shapes
)

var shapes = [Shapes]string{"Not known", "Round", "Oval", "Octagon", "Cushion", "Pear", "Marquise", "Rectangle", "Cabochon", "Rough"}

// String is the shape's name.
func (s Shape) String() string { return shapes[s] }

// Faceted reports whether its face is cut, with a table in the middle.
func (s Shape) Faceted() bool { return s != NotKnown && s != Cabochon && s != Rough }

// round is how many corners stand for a curve.
const round = 72

// rough is the edge of a stone nobody cut.
var rough = [][2]float64{{-.55, -.92}, {.1, -1}, {.68, -.74}, {1, -.12}, {.82, .5}, {.3, 1}, {-.4, .86}, {-.9, .42}, {-1, -.3}}

// Outline is the edge of a shape, which reaches from -1 to 1 both ways: a stone's length is
// across; a pear stands on its round end. One not known has the box it fits in.
func (s Shape) Outline() [][2]float64 {
	const (
		corner  = .62 // where an octagon's long sides end
		square  = 3.2 // how near a cushion is to its box; 2 is an oval
		shorter = 1.6 // how much the ends of a marquise are drawn in
	)
	switch s {
	case Octagon:
		return [][2]float64{{-corner, -1}, {corner, -1}, {1, -corner}, {1, corner}, {corner, 1}, {-corner, 1}, {-1, corner}, {-1, -corner}}
	case Rectangle, NotKnown:
		return [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}}
	case Rough:
		return rough
	case Cushion:
		return curve(func(c, s float64) (float64, float64) { return bent(c, 2/square), bent(s, 2/square) })
	case Marquise:
		return curve(func(c, s float64) (float64, float64) { return c, bent(s, shorter) })
	case Pear:
		return curve(func(c, s float64) (float64, float64) {
			const in, more, point = .42, .5, 1.1 // the upper half is drawn in towards its point
			up := max(0, -s)
			return c * (1 - in*math.Pow(up, point)*(1+more*up)), s
		})
	}
	return curve(func(c, s float64) (float64, float64) { return c, s })
}

// bent is v to a power with its own sign.
func bent(v, power float64) float64 { return math.Copysign(math.Pow(math.Abs(v), power), v) }

func curve(at func(c, s float64) (x, y float64)) (out [][2]float64) {
	for i := range round {
		s, c := math.Sincos(2 * math.Pi * float64(i) / round)
		x, y := at(c, s)
		out = append(out, [2]float64{x, y})
	}
	return out
}

// Face is how many mm of the page a stone takes at life size with the figures they are;
// false for one whose length and width were not both given. A round one has one for both.
func (s Stone) Face() (across, down Reading, known bool) {
	across, down = s.Of[Length], s.Of[Width]
	if s.Shape == Round {
		if !across.On {
			across = down
		} else if !down.On {
			down = across
		}
	}
	if s.Shape == Pear {
		across, down = down, across
	}
	return across, down, across.On && down.On
}
