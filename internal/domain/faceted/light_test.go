package faceted

import (
	"math"
	"testing"

	"remarkablepro-common/domain/hues"

	"inkgem/internal/domain/cut"
	"inkgem/internal/domain/optics"
	"inkgem/internal/domain/space"
)

const diamond, sapphire, quartz = 2.41726, 1.76808, 1.54421

// Straight through a plate or a cube the light goes to and fro: with r thrown back at each
// face, (1-r)/(1+r) comes out below and 2r/(1+r) above, r of it before going in.
func TestACubeAndAPlate(t *testing.T) {
	t.Parallel()
	for _, n := range []float64{diamond, sapphire, quartz} {
		r := math.Pow((n-1)/(n+1), 2)
		for _, z := range []float64{0.5, 0.05} {
			s, err := Close(box(0.5, 0.5, z))
			if err != nil {
				t.Fatal(err)
			}
			a, rays := s.Account(n, 20)
			if rays != 400 {
				t.Errorf("%d rays met it", rays)
			}
			near(t, "below", a.Below+a.Left/(1+r), (1-r)/(1+r), cut.Floor)
			near(t, "thrown", a.Thrown, r, 1e-12)
			near(t, "all above", a.Top+a.Thrown, 2*r/(1+r), cut.Floor)
			near(t, "whole", a.Whole(), 1, 1e-12)
		}
	}
}

// A roof of two faces at 45 degrees under a flat top turns light straight back up in a
// stone whose critical angle is less than 45 degrees: 1-r goes in and 1-r of that comes out.
func TestARoofPrism(t *testing.T) {
	t.Parallel()
	h := math.Sqrt2 / 2
	s, err := Close([]Plane{{Out: space.Up, At: 0.1, Crown: true}, {Out: space.Vec{X: h, Z: -h}, At: h}, {Out: space.Vec{X: -h, Z: -h}, At: h},
		{Out: space.Vec{Y: 1}, At: 0.5}, {Out: space.Vec{Y: -1}, At: 0.5}, {Out: space.Vec{X: 1}, At: 0.9}, {Out: space.Vec{X: -1}, At: 0.9}})
	if err != nil {
		t.Fatal(err)
	}
	r, first := math.Pow((diamond-1)/(diamond+1), 2), 0.0
	_, met := s.lit().follow(space.Vec{X: 0.3, Y: 0.1, Z: 2}, diamond, 0.5, func(_ int, way space.Vec, power float64, thrown bool) {
		if !thrown {
			first = power
			near(t, "straight up", way.Z, 1, 1e-12)
		}
	})
	near(t, "first out", first, (1-r)*(1-r), 1e-12)
	if _, beside := s.lit().follow(space.Vec{X: 3, Z: 2}, diamond, 0.5, nil); beside || !met {
		t.Error("a ray beside the stone meets it")
	}
}

// FR-090: the slice of FR-051 drawn out into a long solid has the slice's own account, of
// which 73.8% leaves by the top.
func TestAgainstTheFlatSlice(t *testing.T) {
	t.Parallel()
	for i, set := range []cut.Settings{cut.Usual(), {34.5, 45, 57, 3, 0}, {20, 38, 70, 2, 0}} {
		outline := set.Outline()
		planes := []Plane{{Out: space.Vec{Y: 1}, At: 0.5}, {Out: space.Vec{Y: -1}, At: 0.5}}
		for i, a := range outline {
			b := outline[(i+1)%len(outline)]
			long := math.Hypot(b.X-a.X, b.Y-a.Y)
			out := space.Vec{X: -(b.Y - a.Y) / long, Z: (b.X - a.X) / long}
			planes = append(planes, Plane{Out: out, At: out.Dot(space.Vec{X: a.X, Z: a.Y}), Crown: out.Z > 0})
		}
		long, err := Close(planes)
		if err != nil {
			t.Fatal(err)
		}
		for _, n := range []float64{diamond, sapphire, quartz} {
			got, _ := long.Account(n, cut.Rays)
			want := set.Account(n)
			for name, pair := range map[string][2]float64{"top": {got.Top, want.Top}, "near": {got.Near, want.Near}, "below": {got.Below, want.Below}, "thrown": {got.Thrown, want.Thrown}, "left": {got.Left, want.Left}} {
				near(t, name, pair[0], pair[1], 1e-9)
			}
			if i == 0 && n == diamond {
				near(t, "out of the top", got.Top, 0.738, 0.0005)
			}
		}
	}
}

// FR-090: in every cut and at every end of its settings the shares add up to the whole.
func TestNothingIsLost(t *testing.T) {
	t.Parallel()
	for _, c := range Cuts {
		t.Run(c.Key, func(t *testing.T) {
			t.Parallel()
			ends := []Moves{{}}
			for of := range Settings {
				for _, way := range []int{-1, 1} {
					by, ok := Moves{}, true
					for ok {
						by, ok = c.Moved(by, of, way)
					}
					ends = append(ends, by)
				}
			}
			for _, by := range ends {
				s, err := c.Stone(by)
				if err != nil {
					t.Fatal(err)
				}
				for _, n := range []float64{diamond, sapphire, quartz} {
					a, _ := s.Account(n, 60)
					near(t, c.Key, a.Whole(), 1, 1e-9)
				}
			}
		})
	}
}

// painted is the whole of a face.
func painted(s *Solid, index []float64, sky Sky, across int) *Face {
	f := s.Face(index, sky, across)
	for row := range f.Parts() {
		f.Follow(row)
	}
	return f
}

// FR-090: following a part of a stone and turning it over gives the face that following all
// of it gives, with lamps that do not stand as the stone does.
func TestTurnedOverPartsAreTheWhole(t *testing.T) {
	t.Parallel()
	const some = 50 // a ray that meets an edge exactly may go either way: one square in so many
	sky, index := Lamps(10), []float64{2.407, diamond, 2.452}
	for _, c := range Cuts {
		t.Run(c.Key, func(t *testing.T) {
			t.Parallel()
			s := stone(t, c)
			part, all := painted(s, index, sky, 60), s.Face(index, sky, 60)
			all.grid.overAcross, all.grid.overAway = false, false
			all.grid.wide, all.grid.high = all.Columns, all.Rows
			differ := 0
			for row := range all.Parts() {
				all.Follow(row)
			}
			for i, p := range all.Pixels {
				if p.Tone() != part.Pixels[i].Tone() || p.Met != part.Pixels[i].Met {
					differ++
				}
			}
			if differ*some > len(all.Pixels) {
				t.Errorf("%d of %d squares differ", differ, len(all.Pixels))
			}
		})
	}
}

// Where an index is known in one light alone the face is grey: no hue is made up.
func TestOneLightGivesNoHue(t *testing.T) {
	t.Parallel()
	s := stone(t, named(t, "pear"))
	greys := map[int]bool{}
	for _, p := range painted(s, []float64{diamond}, Lamps(0), 60).Pixels {
		if !p.Met {
			continue
		}
		tone := p.Tone()
		if tone.Hue.Seen() {
			t.Fatalf("a square is drawn in hue %d", tone.Hue)
		}
		greys[tone.Grey] = true
	}
	if !greys[0] || !greys[Greys-1] {
		t.Errorf("the greys drawn are %v", greys)
	}
}

// FR-110: the head is dark, the lamps stand where the rings are and turn with their angle.
func TestTheSkies(t *testing.T) {
	t.Parallel()
	at := func(lean, turn float64) space.Vec {
		sin, cos := math.Sincos(turn * math.Pi / 180)
		v := space.Leaning(optics.Degrees(lean))
		return space.Vec{X: v.X * cos, Y: v.X * sin, Z: v.Z}
	}
	for _, c := range []struct {
		name string
		sky  Sky
		way  space.Vec
		want float64
	}{
		{"the head", Open, at(5, 0), 0}, {"the sky", Open, at(15, 0), 1}, {"below", Open, at(95, 0), 0},
		{"the lamp overhead", Lamps(0), at(3, 77), 1}, {"a lamp of the first ring", Lamps(0), at(15, 45), 1},
		{"between two rings", Lamps(0), at(22.5, 0), 0}, {"between two lamps", Lamps(0), at(30, 22.5), 0},
		{"the same turned", Lamps(22.5), at(30, 22.5), 1}, {"after a whole turn of them", Lamps(Repeats), at(30, 0), 1},
		{"under the floor", Lamps(0), at(100, 0), 0},
	} {
		near(t, c.name, c.sky(c.way), c.want, 0)
	}
}

// NFR-COLOUR-001, FR-090: each mixture of the three lights has its hue; what is alike is a
// grey between black and white. A square's fate is where the most of its light is from.
func TestToneAndFate(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		bright [colours]float32
		want   Tone
	}{
		{[colours]float32{1, 0, 0}, Tone{Hue: hues.Red}}, {[colours]float32{1, 1, 0}, Tone{Hue: hues.Yellow}},
		{[colours]float32{0, 1, 0}, Tone{Hue: hues.Green}}, {[colours]float32{0, 1, 1}, Tone{Hue: hues.Cyan}},
		{[colours]float32{0, 0, 1}, Tone{Hue: hues.Blue}}, {[colours]float32{1, 0, 1}, Tone{Hue: hues.Purple}},
		{[colours]float32{}, Tone{Hue: hues.Infrared}}, {[colours]float32{1, 1, 1}, Tone{Hue: hues.Infrared, Grey: Greys - 1}},
	} {
		if got := (Pixel{Bright: c.bright}).Tone(); got != c.want {
			t.Errorf("%v is %v", c.bright, got)
		}
	}
	for want, p := range map[Fate]Pixel{FromAbove: {Above: 2, Head: 1}, FromHead: {Above: 1, Head: 2}, FromBelow: {Lost: 3, Head: 2}} {
		if got := p.Fate(); got != want {
			t.Errorf("%v is from %d", p, got)
		}
	}
}

func BenchmarkAccount(b *testing.B) {
	s := stone(b, named(b, Usually))
	for b.Loop() {
		s.Account(diamond, 113)
	}
}

func BenchmarkFace(b *testing.B) {
	s := stone(b, named(b, Usually))
	for b.Loop() {
		painted(s, []float64{2.407, diamond, 2.452}, Lamps(10), 300)
	}
}

func BenchmarkClose(b *testing.B) {
	for b.Loop() {
		stone(b, named(b, Usually))
	}
}
