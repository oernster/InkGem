package cut

import (
	"math"

	"inkgem/internal/domain/optics"
)

const (
	// Rays is how many the account follows (FR-051).
	Rays = 1000
	// Floor is the least power, as a part of what the ray came with, that is followed on.
	Floor = 1e-4
	// Most is how many times a ray may meet the inside of the stone. One that is always
	// thrown back whole would never come under the floor.
	Most = 500
	// Near is how far from straight up light may leave and still be counted as Near.
	Near optics.Degrees = 30

	// along is less than any light that is not going along a face makes with it.
	along = 1e-12
)

// Kind is where a piece of a path is.
type Kind int

// A piece comes to the stone, is inside it, leaves it or is thrown back before going in.
const (
	Arriving Kind = iota
	Inside
	Leaving
	ThrownOff
)

// Piece is one straight part of a path with its share of the power the ray came with.
// Outside the stone it is one width long, for the page to cut where it likes. Side is the
// one it ends at; for a piece that goes away it is the one it starts from. Meeting counts the times the
// light has met the inside of the stone, the piece's own end counted.
type Piece struct {
	From, To Point
	Power    float64
	Kind     Kind
	Side     Side
	Meeting  int
}

// Angle is the way a piece goes, from straight up and to the right when more than 0.
func (p Piece) Angle() optics.Degrees {
	return optics.InDegrees(math.Atan2(p.To.X-p.From.X, p.To.Y-p.From.Y))
}

// Account is where power went, as shares of what came. Top and Below are what left by the
// table and the crown and by the girdle and the pavilion; Near is the part of Top that went
// close to straight up. Thrown went off before going in; Left was not followed to its end.
type Account struct{ Top, Near, Below, Thrown, Left float64 }

// Whole is all of it, which is 1 but for the last digits of the reckoning.
func (a Account) Whole() float64 { return a.Top + a.Below + a.Thrown + a.Left }

func (a *Account) leaves(power float64, by Side, way Point) {
	if !by.Up() {
		a.Below += power
		return
	}
	a.Top += power
	if way.Y > math.Cos(Near.Radians()) {
		a.Near += power
	}
}

// Path is one ray with all that became of it.
type Path struct {
	Pieces []Piece
	Account
}

// Account follows Rays spread evenly over the stone as the light sees it, in a stone of an
// index (FR-051).
func (s Settings) Account(index float64) (all Account) {
	of := s.slice()
	for i := range Rays {
		one := s.follow(&of, index, (float64(i)+half)/Rays, nil)
		all.Top += one.Top / Rays
		all.Near += one.Near / Rays
		all.Below += one.Below / Rays
		all.Thrown += one.Thrown / Rays
		all.Left += one.Left / Rays
	}
	return all
}

// Path follows one ray for the page to draw (FR-050). Across is where it stands in the
// light that meets the stone, from 0 at the left to 1.
func (s Settings) Path(index, across float64) (p Path) {
	of := s.slice()
	p.Account = s.follow(&of, index, across, func(piece Piece) { p.Pieces = append(p.Pieces, piece) })
	return p
}

// Shown are the places across the light of the few rays that are drawn: one that meets the
// crown and one that meets the table of the usual stone.
func Shown() []float64 { return []float64{0.14, 0.66} }

// arrives is where a ray meets the stone and by which face. The outline has no hollow, so
// that it is the last of the faces towards the light that the ray comes to.
func (s Settings) arrives(of *slice, across float64) (at, way Point, by int) {
	sin, cos := math.Sincos(optics.Degrees(s[Tilt]).Radians())
	way = Point{sin, -cos}
	aside := Point{cos, sin}
	low, high := math.Inf(1), math.Inf(-1)
	for _, f := range of {
		low, high = min(low, f.at.dot(aside)), max(high, f.at.dot(aside))
	}
	from := Point{}.plus(aside, low+(high-low)*across)
	last := math.Inf(-1)
	for i, f := range of {
		if towards := way.dot(f.out); towards < -along {
			if t := (f.at.dot(f.out) - from.dot(f.out)) / towards; t > last {
				last, by = t, i
			}
		}
	}
	return from.plus(way, last), way, by
}

// next is the face light inside comes to first and where.
func (of *slice) next(at, way Point) (Point, int) {
	first, by := math.Inf(1), 0
	for i, f := range of {
		if towards := way.dot(f.out); towards > along {
			if t := (f.at.dot(f.out) - at.dot(f.out)) / towards; t < first {
				first, by = t, i
			}
		}
	}
	return at.plus(way, max(0, first)), by
}

// follow sends one ray through the stone and says where its power went, telling each piece
// to tell where that is given. The light is not polarised at any surface it meets: each
// throws back the mean of the two polarisations, as on the page of one ray.
func (s Settings) follow(of *slice, index, across float64, tell func(Piece)) (sum Account) {
	say := func(p Piece) {
		if tell != nil {
			tell(p)
		}
	}
	at, way, by := s.arrives(of, across)
	f := &of[by]
	say(Piece{From: at.plus(way, -1), To: at, Power: 1, Kind: Arriving, Side: f.side})
	cos := -way.dot(f.out)
	c := optics.Cross(optics.Air, index, cos)
	sum.Thrown = c.Thrown.Unpolarised
	say(Piece{From: at, To: at.plus(way.plus(f.out, 2*cos), 1), Power: sum.Thrown, Kind: ThrownOff, Side: f.side})
	power := c.On.Unpolarised
	way = Point{}.plus(way, 1/index).plus(f.out, cos/index-c.Cosine)
	for meeting := 1; ; meeting++ {
		if power <= Floor || meeting > Most {
			sum.Left = power
			return sum
		}
		from := at
		at, by = of.next(from, way)
		f = &of[by]
		say(Piece{From: from, To: at, Power: power, Kind: Inside, Side: f.side, Meeting: meeting})
		cos = way.dot(f.out)
		c = optics.Cross(index, optics.Air, cos)
		if !c.Past {
			out := Point{}.plus(way, index).plus(f.out, c.Cosine-index*cos)
			sum.leaves(power*c.On.Unpolarised, f.side, out)
			say(Piece{From: at, To: at.plus(out, 1), Power: power * c.On.Unpolarised, Kind: Leaving, Side: f.side, Meeting: meeting})
		}
		power *= c.Thrown.Unpolarised
		way = way.plus(f.out, -2*cos)
	}
}
