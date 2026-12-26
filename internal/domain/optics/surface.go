package optics

import "math"

// Degrees is an angle, measured from the upright of a surface unless told otherwise.
type Degrees float64

const halfTurn = 180

// Upright is an angle of light straight on; Flat is one along the surface.
const (
	Upright Degrees = 0
	Flat    Degrees = 90
)

// Radians is d as the functions of angles take it.
func (d Degrees) Radians() float64 { return float64(d) * math.Pi / halfTurn }

// InDegrees is an angle given in radians.
func InDegrees(radians float64) Degrees { return Degrees(radians * halfTurn / math.Pi) }

// Shares are parts of the light that arrives: of light polarised Across the page, of
// light polarised InPage and of light that is not polarised, which is half of each.
type Shares struct{ Across, InPage, Unpolarised float64 }

func shares(across, inPage float64) Shares {
	const half = 0.5
	return Shares{Across: across, InPage: inPage, Unpolarised: half * (across + inPage)}
}

// Crossing is what becomes of light at a surface: the parts thrown back and going on and
// the cosine of the angle it goes on at. Past says that nothing goes on.
type Crossing struct {
	Thrown, On Shares
	Cosine     float64
	Past       bool
}

// Cross is light meeting the surface between two indices, the cosine being that of its
// angle on the near side (Snell's law and Fresnel's equations). The two parts are worked
// out each by its own equation, so that their sum is a check on both (NFR-ACCURATE-003).
func Cross(from, to, cosine float64) Crossing {
	sine := from / to * math.Sqrt(max(0, 1-cosine*cosine))
	if sine >= 1 {
		return Crossing{Thrown: shares(1, 1), Past: true}
	}
	on := math.Sqrt(1 - sine*sine)
	thrown := func(a, b float64) float64 { r := (a - b) / (a + b); return r * r }
	goes := func(a, b float64) float64 { return 4 * a * b / ((a + b) * (a + b)) }
	return Crossing{
		Thrown: shares(thrown(from*cosine, to*on), thrown(to*cosine, from*on)),
		On:     shares(goes(from*cosine, to*on), goes(to*cosine, from*on)),
		Cosine: on,
	}
}

// Meeting is a Crossing told in angles: Angle is that of the light going on.
type Meeting struct {
	Crossing
	Angle Degrees
}

// Meet is light meeting a surface at an angle (FR-040 and FR-042). Light in air has the
// index Air on its side.
func Meet(from, to float64, angle Degrees) Meeting {
	m := Meeting{Crossing: Cross(from, to, max(0, math.Cos(angle.Radians())))}
	if !m.Past {
		// By its sine, which near the upright tells angles apart that a cosine does not.
		m.Angle = InDegrees(math.Asin(min(1, from/to*math.Sin(angle.Radians()))))
	}
	return m
}

// Air is the index the records are told against, so that of air itself is 1.
const Air = 1.0

// Critical is the angle past which no light gets through; false where it all can, as
// for light going into a stone (FR-041).
func Critical(from, to float64) (Degrees, bool) {
	if from <= to {
		return 0, false
	}
	return InDegrees(math.Asin(to / from)), true
}

// Brewster is the angle at which light polarised in the page all goes on (FR-042).
func Brewster(from, to float64) Degrees { return InDegrees(math.Atan(to / from)) }
