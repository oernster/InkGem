package faceted

import (
	"math"
	"slices"

	"inkgem/internal/domain/cut"
	"inkgem/internal/domain/optics"
)

// Shape is what the facets of a cut are worked out from: angles from the level and widths
// and heights as parts of the stone's width, across the narrower way. High is how high the
// crown of a princess stands; Long is how much longer than wide a stone is.
type Shape struct {
	Crown, Pavilion                  optics.Degrees
	Table, Girdle, Culet, High, Long float64
}

// Setting is one of the proportions an arrow changes.
type Setting int

// The settings of a solid, in the order of the page.
const (
	CrownAngle Setting = iota
	PavilionAngle
	TableWidth
	Settings
)

// Moves is how many steps each setting stands from the cut's usual shape, so that nothing
// drifts as it is moved there and back.
type Moves [Settings]int

// limits are those of the flat slice's settings, whose table is in hundredths.
var limits = [Settings]cut.Limit{
	CrownAngle: cut.Limits(cut.Crown), PavilionAngle: cut.Limits(cut.Pavilion),
	TableWidth: hundredths(cut.Limits(cut.Table)),
}

func hundredths(l cut.Limit) cut.Limit {
	const hundred = 100
	return cut.Limit{Low: l.Low / hundred, High: l.High / hundred, Step: l.Step / hundred}
}

// Cut is a way of cutting a stone. Fixed are the settings its facets do not have.
type Cut struct {
	Key, Name string
	Usual     Shape
	Fixed     []Setting
	planes    func(Shape) []Plane
}

// Usually is the key of the cut the pages open on.
const Usually = "round"

// The halves of a modern brilliant reach these parts of the way from the girdle to the
// table and to the culet; the latter is chosen here, as no source read gives it. Those of
// an old one meet half way.
const (
	upperReach, lowerReach = 0.575, 0.625
	oldReach               = 0.5
	bowed                  = 2.8 // how square a cushion is: 2 would be round
)

func brilliantOf(of outline, up, down float64) func(Shape) []Plane {
	return func(s Shape) []Plane { return brilliant(of, s, up, down) }
}

func modern(of func(long float64) outline) func(Shape) []Plane {
	return func(s Shape) []Plane { return brilliant(of(s.Long), s, upperReach, lowerReach) }
}

// tolkowsky is the round brilliant of M. Tolkowsky, 1919, as Wikipedia gives it.
var tolkowsky = Shape{Crown: 34.5, Pavilion: 40.75, Table: 0.53, Girdle: 0.03, Culet: 0.01, Long: 1}

func (s Shape) with(girdle, long float64) Shape {
	s.Girdle, s.Long = girdle, long
	return s
}

// Cuts are the ways of cutting in the order the page has them (FR-090).
var Cuts = []Cut{
	{Key: "point", Name: "Point cut", planes: octahedron, Usual: Shape{Crown: octahedral}, Fixed: []Setting{CrownAngle, PavilionAngle, TableWidth}},
	{Key: "table", Name: "Table cut", planes: octahedron, Usual: Shape{Crown: octahedral, Table: 0.5, Culet: 0.12}, Fixed: []Setting{CrownAngle, PavilionAngle}},
	{Key: "single", Name: "Single cut", planes: single, Usual: tolkowsky},
	{Key: "rose", Name: "Rose cut", planes: hollandRose, Fixed: []Setting{CrownAngle, PavilionAngle, TableWidth}},
	{Key: "old", Name: "Old brilliant", planes: brilliantOf(round, oldReach, oldReach), Usual: Shape{Crown: 40, Pavilion: 40, Table: 0.48, Girdle: 0.03, Culet: 0.08}},
	{Key: Usually, Name: "Round brilliant", planes: brilliantOf(round, upperReach, lowerReach), Usual: tolkowsky},
	{Key: "cushion", Name: "Cushion", planes: brilliantOf(cushion(bowed), oldReach, oldReach), Usual: Shape{Crown: 40, Pavilion: 40, Table: 0.48, Girdle: 0.04, Culet: 0.08}},
	{Key: "oval", Name: "Oval", planes: modern(ellipse), Usual: tolkowsky.with(0.04, 1.5)},
	{Key: "pear", Name: "Pear", planes: modern(pear), Usual: tolkowsky.with(0.05, 1.6)},
	{Key: "marquise", Name: "Marquise", planes: modern(marquise), Usual: tolkowsky.with(0.05, 2)},
	{Key: "princess", Name: "Princess", planes: princess, Usual: Shape{Crown: 45.6, Pavilion: 41, Table: 0.5, Girdle: 0.03, High: 0.165}},
	{Key: "step", Name: "Step cut", planes: stepped, Usual: Shape{Crown: 38, Pavilion: 41, Table: 0.6, Girdle: 0.03, Culet: 0.06, Long: 1.4}},
	{Key: "mixed", Name: "Mixed cut", planes: mixed, Usual: Shape{Crown: 39, Pavilion: 44, Table: 0.6, Girdle: 0.04, Culet: 0.06}},
	{Key: "briolette", Name: "Briolette", planes: briolette, Fixed: []Setting{CrownAngle, PavilionAngle, TableWidth}},
}

// octahedral is how steep a face of a regular octahedron is over its middle: its tangent is
// the root of 2.
var octahedral = optics.InDegrees(math.Atan(math.Sqrt2))

// Named is the cut of a key; false for one there is not.
func Named(key string) (Cut, bool) {
	at := slices.IndexFunc(Cuts, func(c Cut) bool { return c.Key == key })
	if at < 0 {
		return Cut{}, false
	}
	return Cuts[at], true
}

// value is where a setting of a shape is kept.
func (s *Shape) value(of Setting) float64 {
	return [Settings]float64{float64(s.Crown), float64(s.Pavilion), s.Table}[of]
}

// Shape is the cut's usual one with its settings moved.
func (c Cut) Shape(by Moves) Shape {
	s := c.Usual
	s.Crown += optics.Degrees(float64(by[CrownAngle]) * limits[CrownAngle].Step)
	s.Pavilion += optics.Degrees(float64(by[PavilionAngle]) * limits[PavilionAngle].Step)
	s.Table += float64(by[TableWidth]) * limits[TableWidth].Step
	return s
}

// Stone is the cut with its settings moved; an error where they cannot be (FR-109).
func (c Cut) Stone(by Moves) (*Solid, error) {
	s := c.Shape(by)
	for of, l := range limits {
		if v := s.value(Setting(of)); by[of] != 0 && (slices.Contains(c.Fixed, Setting(of)) || v < l.Low-hair || v > l.High+hair) {
			return nil, ErrOpen
		}
	}
	return Close(c.planes(s))
}

// Moved is one setting moved by a step or so; false where the stone would not be one, which
// is when its arrow is grey.
func (c Cut) Moved(by Moves, of Setting, steps int) (Moves, bool) {
	to := by
	to[of] += steps
	if _, err := c.Stone(to); err != nil {
		return by, false
	}
	return to, true
}
