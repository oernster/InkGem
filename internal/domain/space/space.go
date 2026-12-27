// Package space is places and ways in three dimensions, for the stone that is cut and the
// two rays (REQUIREMENTS.md FR-090 and FR-091).
package space

import (
	"math"

	"inkgem/internal/domain/optics"
)

// Vec is a place or a way: X to the right, Y away from the reader and Z up.
type Vec struct{ X, Y, Z float64 }

// Up is straight up.
var Up = Vec{Z: 1}

// Plus is a with so many times b put to it.
func (a Vec) Plus(b Vec, times float64) Vec {
	return Vec{a.X + b.X*times, a.Y + b.Y*times, a.Z + b.Z*times}
}

// Times is a made so many times as long.
func (a Vec) Times(times float64) Vec { return Vec{a.X * times, a.Y * times, a.Z * times} }

// Dot is how far a goes along b, times the length of b.
func (a Vec) Dot(b Vec) float64 { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }

// Cross is at right angles to both.
func (a Vec) Cross(b Vec) Vec {
	return Vec{a.Y*b.Z - a.Z*b.Y, a.Z*b.X - a.X*b.Z, a.X*b.Y - a.Y*b.X}
}

// Long is the length of a and Unit the same way with a length of one.
func (a Vec) Long() float64 { return math.Sqrt(a.Dot(a)) }

// Unit is a made one long.
func (a Vec) Unit() Vec { return a.Times(1 / a.Long()) }

// To is the angle between two ways.
func (a Vec) To(b Vec) optics.Degrees {
	return optics.InDegrees(math.Atan2(a.Cross(b).Long(), a.Dot(b)))
}

// Leaning is a way that leans from straight up to the right by an angle.
func Leaning(by optics.Degrees) Vec {
	sin, cos := math.Sincos(by.Radians())
	return Vec{X: sin, Z: cos}
}

// View is where the reader looks from: the stone is turned about its upright, then leaned
// back, nothing being from straight above and 90 from the side.
type View struct{ Turn, Lean optics.Degrees }

// Seen is a place as the reader sees it: to the right, up the page and towards the eye.
func (v View) Seen(p Vec) (right, up, near float64) {
	sin, cos := math.Sincos(v.Turn.Radians())
	x, y := p.X*cos-p.Y*sin, p.X*sin+p.Y*cos
	sin, cos = math.Sincos(v.Lean.Radians())
	return x, y*cos + p.Z*sin, p.Z*cos - y*sin
}
