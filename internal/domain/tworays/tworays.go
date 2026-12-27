// Package tworays splits a ray of light in a stone with one optic axis (REQUIREMENTS.md
// FR-091, FR-111 and FR-112). The ordinary ray keeps Snell's law with one index; the
// extraordinary ray's index depends on its way to the axis and its light goes aside of the
// way its waves face.
//
// The published equations: Wikipedia, "Index ellipsoid" and "Birefringence". With N the
// ordinary and E the extraordinary index, the waves of the extraordinary ray face along k
// where (k.k)/E² + (k.c)² (1/N² - 1/E²) = 1; its light goes along the normal of that surface.
package tworays

import (
	"errors"
	"math"

	"inkgem/internal/domain/optics"
	"inkgem/internal/domain/space"
)

// Stone is a stone with one optic axis by its two indices.
type Stone struct{ Ordinary, Extraordinary float64 }

// Huygens is Iceland spar as Christiaan Huygens measured it (Treatise on Light, 1690, chapter
// V, in S. P. Thompson's translation of 1912): the axis makes 45 degrees 20 minutes with the
// face and the ray that comes straight down goes 6 degrees 40 minutes aside. The indices are
// his lines N over his CS and CP.
var Huygens = struct {
	Stone       Stone
	Lean, Aside optics.Degrees
}{Stone{huygensN / huygensCS, huygensN / huygensCP}, optics.Flat - 45 - 20.0/Minutes, 6 + 40.0/Minutes}

const (
	huygensN, huygensCS, huygensCP = 156962.0, 93410.0, 105032.0

	// Minutes are the parts of a degree.
	Minutes = 60
)

// Ray is one of the two: Wave is the way its waves face and Light the way its light goes,
// both one long; Index is that of its waves; Swings is the way its light swings, at right
// angles to Wave.
type Ray struct {
	Wave, Light, Swings space.Vec
	Index               float64
}

// Aside is the angle between the way the waves face and the way the light goes.
func (r Ray) Aside() optics.Degrees { return r.Wave.To(r.Light) }

// ErrStone is a pair of indices that no stone has or a ray that does not meet it.
var ErrStone = errors.New("not a ray and a stone that it meets")

// Holds says that the indices are of a stone.
func (s Stone) Holds() bool {
	return s.Ordinary >= 1 && s.Extraordinary >= 1 && !math.IsInf(s.Ordinary+s.Extraordinary, 0)
}

// Split is what becomes of a ray that comes from air: way and axis are one long and out
// points out of the stone.
func (s Stone) Split(way, out, axis space.Vec) (ordinary, extraordinary Ray, err error) {
	if !s.Holds() || way.Dot(out) >= 0 {
		return ordinary, extraordinary, ErrStone
	}
	along := way.Plus(out, -way.Dot(out)) // what every wave keeps along the face
	down := out.Times(-1)
	o, e := 1/(s.Ordinary*s.Ordinary), 1/(s.Extraordinary*s.Extraordinary)

	k := along.Plus(down, math.Sqrt(s.Ordinary*s.Ordinary-along.Dot(along)))
	ordinary = Ray{Wave: k.Unit(), Light: k.Unit(), Index: s.Ordinary, Swings: across(k, axis, out)}

	// k = along + t down in the equation above is a quadratic in t; the greater root goes in.
	ac, dc := along.Dot(axis), down.Dot(axis)
	a, b, c := e+dc*dc*(o-e), ac*dc*(o-e), along.Dot(along)*e+ac*ac*(o-e)-1
	k = along.Plus(down, (-b+math.Sqrt(b*b-a*c))/a)
	light := k.Times(e).Plus(axis, k.Dot(axis)*(o-e))
	extraordinary = Ray{Wave: k.Unit(), Light: light.Unit(), Index: k.Long(), Swings: across(k, axis, out).Cross(k).Unit()}
	return ordinary, extraordinary, nil
}

// across is at right angles to a wave and to the axis; along the axis there is no such way
// and any will do.
func across(k, axis, out space.Vec) space.Vec {
	const along = 1e-9
	at := space.Vec{Y: 1}
	for _, other := range []space.Vec{out, axis} {
		if a := k.Unit().Cross(other); a.Long() > along {
			at = a.Unit()
		}
	}
	return at
}

// In is a ray that comes from the left at an angle from upright onto a level face whose
// axis leans to the right: the plane of the page holds them all.
func (s Stone) In(slant, lean optics.Degrees) (ordinary, extraordinary Ray, err error) {
	return s.Split(space.Leaning(-slant).Times(-1), space.Up, space.Leaning(lean))
}

// Straight is how far to the right a ray goes for each part down.
func (r Ray) Straight() float64 { return -r.Light.X / r.Light.Z }

// Apart is how far the two rays stand from each other for each part of the way down, for
// light that comes straight down on a face whose axis leans. It is nothing where they do
// not split.
func (s Stone) Apart(lean optics.Degrees) float64 {
	o, e, err := s.In(optics.Upright, lean)
	if err != nil {
		return 0
	}
	return math.Abs(e.Straight() - o.Straight())
}

// Crossed is the share of the light the first polariser lets by that comes through the
// second, at right angles to it, with the stone turned by an angle and one ray a part of a
// wave behind the other: sin² 2a · sin² of half a turn for each wave (FR-112).
func Crossed(turn optics.Degrees, behind float64) float64 {
	return math.Pow(math.Sin((2*turn).Radians())*math.Sin(math.Pi*behind), 2)
}

// Brightest is how far behind one ray is where the most light comes through.
const Brightest = 0.5
