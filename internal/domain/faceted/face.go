package faceted

import (
	"math"

	"remarkablepro-common/domain/hues"

	"inkgem/internal/domain/optics"
	"inkgem/internal/domain/space"
)

// Sky is how bright it is in a direction, from 0 to 1. How the light falls on a stone is
// chosen here, so the page says it (FR-110).
type Sky func(way space.Vec) float64

// Head is how far round straight up the reader's own head keeps dark; LampHalf how far a
// lamp reaches round its middle.
const (
	Head     optics.Degrees = 10
	LampHalf optics.Degrees = 4
)

var headCos, lampCos = math.Cos(Head.Radians()), math.Cos(LampHalf.Radians())

// Open is light from everywhere above but where the reader's head is.
func Open(way space.Vec) float64 {
	if way.Z <= 0 || way.Z > headCos {
		return 0
	}
	return 1
}

// Repeats is the turn after which the lamps stand as they did.
const Repeats optics.Degrees = 45

// ring is lamps at one lean from straight up.
type ring struct {
	sin, cos float64
	each     float64 // the turn from one to the next, in radians
}

func ringOf(lean optics.Degrees, many int) ring {
	sin, cos := math.Sincos(lean.Radians())
	return ring{sin, cos, 2 * math.Pi / float64(many)}
}

var rings = []ring{ringOf(0, 1), ringOf(15, 8), ringOf(30, 8), ringOf(45, 16), ringOf(60, 16), ringOf(75, 24)}

// Lamps is a dark room with rings of small lamps overhead, turned by an angle.
func Lamps(turn optics.Degrees) Sky {
	from := turn.Radians()
	return func(way space.Vec) float64 {
		if way.Z <= 0 {
			return 0
		}
		flat := math.Sqrt(max(0, 1-way.Z*way.Z))
		for _, r := range rings {
			if way.Z*r.cos+flat*r.sin <= lampCos { // too far even from the nearest it could be
				continue
			}
			a := math.Atan2(way.Y, way.X) - from
			if way.Z*r.cos+flat*r.sin*math.Cos(a-math.Round(a/r.each)*r.each) > lampCos {
				return 1
			}
		}
		return 0
	}
}

// Pixel is what the eye above a square of the face gets: how bright it is in each colour of
// light and the shares of the middle one that come from above, from where the head is and
// from below the stone. Met is false beside the stone.
type Pixel struct {
	Bright            [colours]float32
	Above, Head, Lost float32
	Met               bool
}

const (
	colours = 3 // red, a middle one and violet
	middle  = 1
	// faint is the least power that is followed for a picture, less than a step of its greys.
	faint = 0.01
)

// Face is the face a stone shows from above, worked out a row at a time so that the rows can
// be shared out: no two write the same squares.
type Face struct {
	Columns, Rows int
	Pixels        []Pixel
	grid          grid
	lit           *lit
	index         []float64
	sky           Sky
}

// Face is the stone's face under a sky, so many squares over its longer side. The indices
// are those of red, a middle and violet light. Where no others are known they are of the middle
// alone; every colour is then the same.
func (s *Solid) Face(index []float64, sky Sky, across int) *Face {
	g := s.grid(across)
	return &Face{Columns: g.columns, Rows: g.rows, Pixels: make([]Pixel, g.columns*g.rows), grid: g, lit: s.lit(), index: index, sky: sky}
}

// Parts is how many rows have to be followed for the whole of the face.
func (f *Face) Parts() int { return f.grid.high }

// Follow follows the light of a row back from the eye to where it comes from: a path of
// light is the same both ways. It fills in the squares that are the row's turned over too.
func (f *Face) Follow(row int) {
	for column := range f.grid.wide {
		at := f.grid.over(column, row)
		for w, n := range f.index {
			colour := w
			if len(f.index) == 1 {
				colour = middle
			}
			_, met := f.lit.follow(at, n, faint, func(_ int, way space.Vec, power float64, _ bool) {
				f.grid.likes(column, row, func(column, row int, x, y float64) {
					f.Pixels[row*f.Columns+column].takes(colour, float32(power), space.Vec{X: way.X * x, Y: way.Y * y, Z: way.Z}, f.sky)
				})
			})
			if !met {
				break
			}
			f.grid.likes(column, row, func(column, row int, _, _ float64) { f.Pixels[row*f.Columns+column].Met = true })
		}
		if len(f.index) == 1 {
			f.grid.likes(column, row, func(column, row int, _, _ float64) {
				p := &f.Pixels[row*f.Columns+column]
				p.Bright = [colours]float32{p.Bright[middle], p.Bright[middle], p.Bright[middle]}
			})
		}
	}
}

func (p *Pixel) takes(colour int, power float32, way space.Vec, sky Sky) {
	p.Bright[colour] += power * float32(sky(way))
	if colour != middle {
		return
	}
	switch {
	case way.Z <= 0:
		p.Lost += power
	case way.Z > headCos:
		p.Head += power
	default:
		p.Above += power
	}
}

// Tone is the colour a square is drawn in: a step of grey from black; where only part of
// the colours come this way it is the hue of those that do. The hue is Infrared, which cannot be
// seen, for a grey.
type Tone struct {
	Hue  hues.Hue
	Grey int
}

// Greys is how many steps there are from black to white.
const Greys = 8

const (
	// apart is how much more of one colour than of another there has to be before a square
	// is drawn in a hue, as a part of the brightest there is.
	apart = 0.2
	// whole is the brightness drawn as white: what is left of light that crossed two facets
	// of a diamond is about this much.
	whole = 0.8
)

// Tone is that of a square under its sky.
func (p Pixel) Tone() Tone {
	r, m, v := p.Bright[0], p.Bright[middle], p.Bright[colours-1]
	low, high := min(r, m, v), max(r, m, v)
	if high-low <= apart {
		return Tone{Hue: hues.Infrared, Grey: min(Greys-1, int(m/whole*Greys))}
	}
	between := (low + high) * half
	switch [colours]bool{r > between, m > between, v > between} {
	case [colours]bool{true, false, false}:
		return Tone{Hue: hues.Red}
	case [colours]bool{true, true, false}:
		return Tone{Hue: hues.Yellow}
	case [colours]bool{false, true, false}:
		return Tone{Hue: hues.Green}
	case [colours]bool{false, true, true}:
		return Tone{Hue: hues.Cyan}
	case [colours]bool{false, false, true}:
		return Tone{Hue: hues.Blue}
	}
	return Tone{Hue: hues.Purple}
}

// Fate is where most of the light of a square comes from.
type Fate int

// The light is from the sky, from where the reader's head is or from below the stone.
const (
	FromAbove Fate = iota
	FromHead
	FromBelow
	Fates
)

// Fate is that of a square.
func (p Pixel) Fate() Fate {
	switch {
	case p.Lost >= p.Above && p.Lost >= p.Head:
		return FromBelow
	case p.Head > p.Above:
		return FromHead
	}
	return FromAbove
}
