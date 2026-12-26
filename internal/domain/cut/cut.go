// Package cut is a cut stone as a flat slice seen from the side: a table, a crown, a
// girdle and a pavilion, with the light that is followed through it (REQUIREMENTS.md
// FR-050 to FR-054). A slice explains the angles; it is no round brilliant. The same
// settings always give the same answer: nothing here is left to chance.
package cut

import (
	"math"

	"inkgem/internal/domain/optics"
)

// Setting is one of the things an arrow changes.
type Setting int

// The settings: the angles of the crown and the pavilion from the level, the table's width
// and the girdle's thickness in hundredths of the stone's width and how far the light leans
// from straight down, to the right when it is more than 0. Angles are in degrees.
const (
	Crown Setting = iota
	Pavilion
	Table
	Girdle
	Tilt
	Kinds
)

// Settings are a value for each.
type Settings [Kinds]float64

// Limit is as far as a setting goes and how far an arrow moves it.
type Limit struct{ Low, High, Step float64 }

// limits keep every outline whole whatever the others are set to: a table narrower than
// the stone, a crown and a pavilion with a height and a girdle with a thickness (FR-052).
// The light leans less than would bring it along the steepest pavilion from above. Every
// step is a sum of halves, so that no setting drifts as it is moved there and back.
var limits = [Kinds]Limit{
	Crown:    {Low: 10, High: 50, Step: 0.5},
	Pavilion: {Low: 20, High: 59, Step: 0.25},
	Table:    {Low: 30, High: 90, Step: 1},
	Girdle:   {Low: 0.5, High: 10, Step: 0.5},
	Tilt:     {Low: -30, High: 30, Step: 1},
}

// Usual is the stone the page opens on, that of the approved drawing.
func Usual() Settings { return Settings{Crown: 34.5, Pavilion: 40.75, Table: 57, Girdle: 3} }

// Limits are those of a setting.
func Limits(of Setting) Limit { return limits[of] }

// Moved is s with one setting moved by so many steps and no further than its limit; false
// where it already stands there, which is when its arrow is grey.
func (s Settings) Moved(of Setting, steps int) (Settings, bool) {
	l, was := limits[of], s[of]
	s[of] = min(l.High, max(l.Low, was+float64(steps)*l.Step))
	return s, s[of] != was
}

// Valid says that every setting is within its limits, which one read from a file may not be.
func (s Settings) Valid() bool {
	for of, l := range limits {
		if !(s[of] >= l.Low && s[of] <= l.High) {
			return false
		}
	}
	return true
}

// Side is a part of the outline.
type Side int

// The sides, those that face up first.
const (
	OnTable Side = iota
	OnCrown
	OnGirdle
	OnPavilion
)

// Up says that light leaving by a side leaves by the top.
func (s Side) Up() bool { return s <= OnCrown }

// Point is a place in the slice or a way in it: X to the right and Y up, in widths of the
// stone, from the middle of the girdle.
type Point struct{ X, Y float64 }

func (p Point) plus(q Point, times float64) Point { return Point{p.X + q.X*times, p.Y + q.Y*times} }

func (p Point) dot(q Point) float64 { return p.X*q.X + p.Y*q.Y }

// corners is how many the outline has.
const corners = 7

// sides is the part each edge belongs to, from the corner of its number to the next.
var sides = [corners]Side{OnTable, OnCrown, OnGirdle, OnPavilion, OnPavilion, OnGirdle, OnCrown}

const (
	half    = 0.5
	hundred = 100
)

// Outline is the corners in order: across the table from the left and on round the stone.
func (s Settings) Outline() [corners]Point {
	table, girdle := half*s[Table]/hundred, half*s[Girdle]/hundred
	top := girdle + (half-table)*math.Tan(optics.Degrees(s[Crown]).Radians())
	foot := -girdle - half*math.Tan(optics.Degrees(s[Pavilion]).Radians())
	return [corners]Point{{-table, top}, {table, top}, {half, girdle}, {half, -girdle}, {0, foot}, {-half, -girdle}, {-half, girdle}}
}

// face is an edge of the outline: a corner on it and the way straight out of it.
type face struct {
	at, out Point
	side    Side
}

// slice is an outline made ready to follow light through.
type slice [corners]face

func (s Settings) slice() (of slice) {
	points := s.Outline()
	for i, a := range points {
		b := points[(i+1)%corners]
		long := math.Hypot(b.X-a.X, b.Y-a.Y)
		of[i] = face{at: a, out: Point{-(b.Y - a.Y) / long, (b.X - a.X) / long}, side: sides[i]}
	}
	return of
}
