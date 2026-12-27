package tworays

import (
	"errors"
	"math"
	"testing"

	"inkgem/internal/domain/optics"
	"inkgem/internal/domain/space"
)

// spar is calcite at 589.3 nm: G. Ghosh, 1999, from refractiveindex.info.
var spar = Stone{1.65834, 1.48613}

func near(t *testing.T, what string, got, want, by float64) {
	t.Helper()
	if !(math.Abs(got-want) <= by) {
		t.Errorf("%s: %.6f, want %.6f", what, got, want)
	}
}

func in(t *testing.T, s Stone, slant, lean optics.Degrees) (o, e Ray) {
	t.Helper()
	o, e, err := s.In(slant, lean)
	if err != nil {
		t.Fatal(err)
	}
	return o, e
}

// FR-091: Christiaan Huygens, Treatise on Light (1690), chapter V, translated by S. P.
// Thompson, 1912: the axis of Iceland spar makes 45° 20' with the face; with CP 105,032, CS
// 93,410 and N 156,962 the ray that comes straight down leans 6° 40'.
func TestHuygens(t *testing.T) {
	t.Parallel()
	_, e := in(t, Huygens.Stone, 0, Huygens.Lean)
	near(t, "Huygens' ray", float64(e.Aside()), float64(Huygens.Aside), 0.5/Minutes)
}

// FR-091: at 45° the two part by 6.23° and leave 10 mm of calcite 1.09 mm apart; at 0° and
// 90° they do not. Between them the angle keeps the closed form tan(lean + aside) =
// (N/E)² tan(lean).
func TestSparToday(t *testing.T) {
	t.Parallel()
	_, e := in(t, spar, 0, 45)
	near(t, "aside", float64(e.Aside()), 6.23, 0.005)
	near(t, "after 10 mm", 10*spar.Apart(45), 1.09, 0.005)
	for lean := optics.Degrees(1); lean < 90; lean++ {
		_, e := in(t, spar, 0, lean)
		want := optics.InDegrees(math.Atan(math.Pow(spar.Ordinary/spar.Extraordinary, 2)*math.Tan(lean.Radians()))) - lean
		near(t, "the closed form", float64(e.Aside()), float64(want), 1e-9)
	}
	for lean, index := range map[optics.Degrees]float64{0: spar.Ordinary, 90: spar.Extraordinary} {
		o, e := in(t, spar, 0, lean)
		near(t, "its index", e.Index, index, 1e-12)
		near(t, "aside", float64(e.Aside()), 0, 1e-9)
		near(t, "apart", spar.Apart(lean), 0, 1e-12)
		near(t, "the swings are across each other", o.Swings.Dot(e.Swings), 0, 1e-9)
	}
}

// FR-091: both waves keep Snell's law for any slant and axis; their light swings at right
// angles to the wave, the ordinary's to the axis too; a stone whose indices are one does not split.
func TestSnellForBoth(t *testing.T) {
	t.Parallel()
	for slant := 0.0; slant < 90; slant += 7 {
		sine, cosine := math.Sincos(slant * math.Pi / 180)
		way := space.Vec{X: sine, Z: -cosine}
		for lean := 0.0; lean <= 90; lean += 9 {
			for turn := 0.0; turn < 360; turn += 40 {
				a := space.Leaning(optics.Degrees(lean))
				sin, cos := math.Sincos(turn * math.Pi / 180)
				axis := space.Vec{X: a.X * cos, Y: a.X * sin, Z: a.Z}
				o, e, err := spar.Split(way, space.Up, axis)
				if err != nil {
					t.Fatal(err)
				}
				for _, r := range []Ray{o, e} {
					near(t, "Snell", r.Index*r.Wave.X, sine, 1e-12)
					near(t, "in the plane", r.Wave.Y, 0, 1e-12)
					near(t, "swings across", r.Swings.Dot(r.Wave), 0, 1e-12)
				}
				c := e.Wave.Dot(axis)
				near(t, "index", 1/(e.Index*e.Index), c*c/(spar.Ordinary*spar.Ordinary)+(1-c*c)/(spar.Extraordinary*spar.Extraordinary), 1e-12)
				if math.Abs(c) < 1-1e-9 {
					near(t, "across the axis", o.Swings.Dot(axis), 0, 1e-12)
				}
				one, two, _ := (Stone{1.5, 1.5}).Split(way, space.Up, axis)
				near(t, "glass", one.Light.Plus(two.Light, -1).Long(), 0, 1e-12)
			}
		}
	}
}

func TestWhatDoesNotMeetIsRefused(t *testing.T) {
	t.Parallel()
	for _, s := range []Stone{{0, 1.5}, {1.5, math.NaN()}, {1.5, math.Inf(1)}} {
		if _, _, err := s.In(0, 0); !errors.Is(err, ErrStone) || s.Apart(45) != 0 {
			t.Errorf("%v is taken", s)
		}
	}
	if _, _, err := spar.Split(space.Up, space.Up, space.Up); !errors.Is(err, ErrStone) {
		t.Error("a ray going away is taken")
	}
}

// FR-112: none at 0° and 90°, the most at 45°; four light and four dark in a turn.
func TestCrossed(t *testing.T) {
	t.Parallel()
	for turn, want := range map[optics.Degrees]float64{0: 0, 30: 0.75, 45: 1, 90: 0, 135: 1} {
		near(t, "the share", Crossed(turn, Brightest), want, 1e-12)
	}
	light, dark := 0, 0
	for a := optics.Degrees(0); a < 360; a++ {
		now, was, next := Crossed(a, Brightest), Crossed(a-1, Brightest), Crossed(a+1, Brightest)
		if now > was && now > next {
			light++
		}
		if now < was && now < next {
			dark++
		}
	}
	if light != 4 || dark != 4 {
		t.Errorf("%d light and %d dark", light, dark)
	}
}
