package cut

import (
	"math"
	"reflect"
	"testing"

	"remarkablepro-common/domain/figures"

	"inkgem/internal/domain/optics"
)

func decimal(digits int64, places int) figures.Decimal {
	return figures.Decimal{Digits: digits, Places: places}
}

// peter is diamond as F. Peter measured it in 1923.
func peter() *optics.Record {
	return &optics.Record{Key: "diamond", Low: decimal(226, 3), High: decimal(760, 3), Constants: []figures.Decimal{
		{}, decimal(3306, 4), decimal(1750, 4), decimal(43356, 4), decimal(1060, 4)}}
}

func diamond() float64 {
	n, _ := peter().Index(optics.Sodium)
	return n
}

func near(a, b, by float64) bool { return math.Abs(a-b) <= by }

// whole is how near to all of the light the shares come (FR-051 asks for 0.0001).
const whole = 1e-12

// FR-051: a diamond at 34.5°, 40.75°, 57% and 3% sends 73.8% out by the top; the rest is
// as the approved drawing has it and the shares add up.
func TestWhereTheLightGoesInADiamond(t *testing.T) {
	t.Parallel()
	a := Usual().Account(diamond())
	for what, c := range map[string][2]float64{
		"out by the top": {a.Top, 0.738}, "close to straight up": {a.Near, 0.567}, "out below": {a.Below, 0.088}, "thrown off": {a.Thrown, 0.173},
	} {
		if !near(c[0], c[1], 0.0005) {
			t.Errorf("%s: %.5f, want %v", what, c[0], c[1])
		}
	}
	if !near(a.Whole(), 1, whole) || a.Left > Floor {
		t.Errorf("%v in all, %v not followed", a.Whole(), a.Left)
	}
}

// corner is every setting at one of its ends, taken by the bits of a number.
func corner(bits int) (s Settings) {
	for of, l := range limits {
		if s[of] = l.Low; bits>>of&1 == 1 {
			s[of] = l.High
		}
	}
	return s
}

func cross(a, b, c Point) float64 { return (b.X-a.X)*(c.Y-b.Y) - (b.Y-a.Y)*(c.X-b.X) }

// FR-052: at every end of every setting, together and one by one along its way, the
// outline goes once round a stone with no hollow, so that no part of it crosses another.
func TestEveryOutlineIsWhole(t *testing.T) {
	t.Parallel()
	check := func(s Settings) {
		t.Helper()
		points, turn := s.Outline(), 0.0
		for i, a := range points {
			b, c := points[(i+1)%corners], points[(i+2)%corners]
			if math.Hypot(b.X-a.X, b.Y-a.Y) < limits[Girdle].Low/hundred*(1-whole) || cross(a, b, c) >= 0 {
				t.Fatalf("%v has a side that is gone or a hollow at corner %d", s, i)
			}
			turn += math.Atan2(cross(a, b, c), (b.X-a.X)*(c.X-b.X)+(b.Y-a.Y)*(c.Y-b.Y))
		}
		if !near(turn, -2*math.Pi, 1e-9) { // more than once round would cross itself
			t.Fatalf("%v turns by %v", s, turn)
		}
		if !s.Valid() {
			t.Fatalf("%v is not within its limits", s)
		}
	}
	for bits := range 1 << Kinds {
		check(corner(bits))
	}
	for of := range Kinds {
		s := Usual()
		s[of] = limits[of].Low
		for steps, moved := 0, true; moved; steps++ {
			check(s)
			s, moved = s.Moved(of, 1)
			if steps > 1000 {
				t.Fatalf("setting %d never comes to its end", of)
			}
		}
		if s[of] != limits[of].High {
			t.Errorf("setting %d stops at %v", of, s[of])
		}
	}
}

// FR-052: an arrow at its end moves nothing and says so; there and back is the same stone.
func TestAnArrowStopsAtItsEnd(t *testing.T) {
	t.Parallel()
	for of := range Kinds {
		l := Limits(of)
		for _, way := range []int{-1, 1} {
			end, moved := Usual().Moved(of, way*10000)
			if !moved || end[of] != l.Low && end[of] != l.High {
				t.Errorf("setting %d runs to %v", of, end[of])
			}
			if again, moved := end.Moved(of, way); moved || again != end {
				t.Errorf("setting %d moves past its end to %v", of, again[of])
			}
		}
		there, _ := Usual().Moved(of, 7)
		if back, _ := there.Moved(of, -7); back != Usual() || there == back {
			t.Errorf("setting %d there and back is %v", of, back)
		}
		past := Usual()
		past[of] = math.NaN()
		if past.Valid() {
			t.Errorf("setting %d may be no number", of)
		}
	}
}

// FR-051 over the stones there can be: at every end of every setting and for the least and
// the greatest index held no light is lost or made.
func TestNoLightIsLost(t *testing.T) {
	t.Parallel()
	for _, index := range []float64{1.43, 1.77, 2.4173, 3.3} {
		for bits := range 1 << Kinds {
			s := corner(bits)
			a := s.Account(index)
			if !near(a.Whole(), 1, whole) {
				t.Errorf("%v at %v keeps %v", s, index, a.Whole())
			}
			if a.Near > a.Top || min(a.Top, a.Near, a.Below, a.Thrown, a.Left) < 0 {
				t.Errorf("%v at %v: %+v", s, index, a)
			}
		}
	}
}

// Light that leans to the left is the light that leans to the right in a mirror.
func TestTheStoneIsTheSameBothWays(t *testing.T) {
	t.Parallel()
	right, left := Usual(), Usual()
	right[Tilt], left[Tilt] = 12, -12
	a, b := right.Account(diamond()), left.Account(diamond())
	if !near(a.Top, b.Top, 1e-9) || !near(a.Below, b.Below, 1e-9) || near(a.Top, Usual().Account(diamond()).Top, 1e-6) {
		t.Errorf("to the right %+v, to the left %+v", a, b)
	}
}

// FR-050: the same settings give the same paths; each path is one line whose pieces inside
// begin where the last ended and whose light is all accounted for.
func TestAPathIsFollowed(t *testing.T) {
	t.Parallel()
	for i, across := range Shown() {
		p := Usual().Path(diamond(), across)
		if again := Usual().Path(diamond(), across); !reflect.DeepEqual(p, again) {
			t.Errorf("ray %d goes another way the second time", i)
		}
		if want := []Side{OnCrown, OnTable}[i]; p.Pieces[0].Kind != Arriving || p.Pieces[0].Side != want || p.Pieces[1].Kind != ThrownOff {
			t.Errorf("ray %d starts %+v", i, p.Pieces[:2])
		}
		away, at := 0.0, p.Pieces[0].To
		for _, piece := range p.Pieces {
			switch piece.Kind {
			case Inside:
				if piece.From != at || piece.Power <= Floor {
					t.Errorf("ray %d breaks off at %+v", i, piece)
				}
				at = piece.To
			case Leaving, ThrownOff:
				away += piece.Power
				if long := math.Hypot(piece.To.X-piece.From.X, piece.To.Y-piece.From.Y); piece.From != at || !near(long, 1, 1e-9) {
					t.Errorf("ray %d goes off from %v for %v", i, piece.From, long)
				}
			}
		}
		if !near(away+p.Left, 1, whole) || !near(p.Whole(), 1, whole) {
			t.Errorf("ray %d keeps %v of its light", i, away+p.Left)
		}
	}
	// Straight down on the table a ray goes on straight and the light thrown off goes straight up.
	middle := Usual().Path(diamond(), 0.55).Pieces
	if middle[1].Angle() != 0 || !near(math.Abs(float64(middle[2].Angle())), 180, 1e-9) {
		t.Errorf("straight down goes on at %v and off at %v", middle[2].Angle(), middle[1].Angle())
	}
}

// Light that no face lets out is given up after Most meetings and told as not followed.
func TestLightThatNeverLeaves(t *testing.T) {
	t.Parallel()
	const huge = 1000 // an index of no stone, out of which almost nothing finds its way
	if a := Usual().Path(huge, 0.66); a.Left < Floor || len(a.Pieces) < Most {
		t.Errorf("%v is left after %d pieces", a.Left, len(a.Pieces))
	}
}

// FR-054: in diamond the three colours go out by one side at three angles.
func TestEachColourGoesItsOwnWay(t *testing.T) {
	t.Parallel()
	for _, across := range Shown() {
		fan := Usual().Colours(peter(), across)
		if fan.Meeting == 0 || len(fan.Of) != 3 {
			t.Fatalf("at %v they are not told apart: %+v", across, fan)
		}
		red, green, violet := fan.Of[0], fan.Of[1], fan.Of[2]
		if !(red.Index < green.Index && green.Index < violet.Index) {
			t.Errorf("indices %v, %v and %v", red.Index, green.Index, violet.Index)
		}
		if a, b := float64(green.Leaves-red.Leaves), float64(violet.Leaves-green.Leaves); a*b <= 0 || near(a, 0, 0.01) || near(b, 0, 0.01) {
			t.Errorf("at %v they leave at %v, %v and %v", across, red.Leaves, green.Leaves, violet.Leaves)
		}
	}
}

// FR-044: no path is drawn in a colour the record does not reach; where the colours part
// inside the stone no angles are set beside each other.
func TestColoursThatAreNotTold(t *testing.T) {
	t.Parallel()
	short := peter()
	short.Low = decimal(436, 3)
	fan := Usual().Colours(short, 0.14)
	if violet := fan.Of[2]; violet.Held || violet.Path.Pieces != nil || violet.Leaves != 0 || fan.Meeting == 0 || fan.Of[0].Leaves == 0 {
		t.Errorf("violet is not measured and yet %+v", violet)
	}
	short.Low = decimal(700, 3)
	if fan := Usual().Colours(short, 0.14); fan.Meeting != 0 || fan.Of[0].Held {
		t.Errorf("nothing is measured and yet %+v", fan)
	}
	parted, some := 0, 0
	for at := range 200 {
		if fan := Usual().Colours(peter(), (float64(at)+0.5)/200); fan.Meeting == 0 {
			parted++
		} else {
			some++
		}
	}
	if some == 0 {
		t.Errorf("%d rays part and none stays together", parted)
	}
	// An index that changes so fast with colour that the first side met is another.
	wild := peter()
	wild.Constants[3], wild.Constants[4] = decimal(9, 2), decimal(4, 1)
	seen := false
	for at := range 200 {
		seen = seen || Usual().Colours(wild, (float64(at)+0.5)/200).Meeting == 0
	}
	if !seen {
		t.Error("colours that part at once are set beside each other")
	}
}

// BenchmarkAccount is the 1,000 rays of the page (assumption A-2).
func BenchmarkAccount(b *testing.B) {
	n := diamond()
	for b.Loop() {
		Usual().Account(n)
	}
}

// BenchmarkLongest is the same in the slowest of the stones at the ends of the settings.
func BenchmarkLongest(b *testing.B) {
	n, most, of := diamond(), 0, Usual()
	for bits := range 1 << Kinds {
		s, many := corner(bits), 0
		for i := range Rays {
			many += len(s.Path(n, (float64(i)+half)/Rays).Pieces)
		}
		if many > most {
			most, of = many, s
		}
	}
	for b.Loop() {
		of.Account(n)
	}
}

// BenchmarkColours is one ray in the three colours with its pieces.
func BenchmarkColours(b *testing.B) {
	r := peter()
	for b.Loop() {
		Usual().Colours(r, Shown()[0])
	}
}
