package faceted

import (
	"errors"
	"math"
	"slices"
	"testing"

	"inkgem/internal/domain/space"
)

func near(t *testing.T, what string, got, want, by float64) {
	t.Helper()
	if !(math.Abs(got-want) <= by) {
		t.Errorf("%s: %.12f, want %.12f", what, got, want)
	}
}

func named(t testing.TB, key string) Cut {
	t.Helper()
	c, ok := Named(key)
	if !ok {
		t.Fatalf("no cut %q", key)
	}
	return c
}

func stone(t testing.TB, c Cut) *Solid {
	t.Helper()
	s, err := c.Stone(Moves{})
	if err != nil {
		t.Fatalf("%s: %v", c.Key, err)
	}
	return s
}

// closed is a complaint for each way a solid is not shut: each edge belongs to two facets,
// corners less edges plus facets is 2 and the facets' areas pull no way.
func closed(s *Solid) (faults []string) {
	var seen []space.Vec
	at := func(v space.Vec) int {
		const one = 1e-6 // corners nearer than this are one
		for i, w := range seen {
			if v.Plus(w, -1).Long() < one {
				return i
			}
		}
		seen = append(seen, v)
		return len(seen) - 1
	}
	edges, pull := map[[2]int]int{}, space.Vec{}
	for _, f := range s.Facets {
		pull = pull.Plus(f.Out, f.Area())
		for i, a := range f.Corners {
			a, b := at(a), at(f.Corners[(i+1)%len(f.Corners)])
			edges[[2]int{min(a, b), max(a, b)}]++
		}
	}
	for _, n := range edges {
		if n != 2 {
			faults = append(faults, "an edge that is not of two facets")
			break
		}
	}
	if len(seen)-len(edges)+len(s.Facets) != 2 {
		faults = append(faults, "corners less edges plus facets is not 2")
	}
	if pull.Long() > 1e-9 {
		faults = append(faults, "its areas pull it one way")
	}
	return faults
}

// FR-090: each of the 14 cuts is a closed stone with the facets of its name.
func TestEveryCutCloses(t *testing.T) {
	t.Parallel()
	want := map[string]int{
		"point": 8, "table": 10, "single": 18, "rose": 25, "old": 58, "round": 58, "cushion": 58, "oval": 58,
		"pear": 58, "marquise": 58, "princess": 41, "step": 34, "mixed": 66, "briolette": 48,
	}
	if len(Cuts) != len(want) {
		t.Errorf("%d cuts", len(Cuts))
	}
	for _, c := range Cuts {
		s := stone(t, c)
		for _, fault := range closed(s) {
			t.Errorf("%s: %s", c.Key, fault)
		}
		if above, below := s.Counted(); above+below != want[c.Key] {
			t.Errorf("%s: %d facets above and %d below", c.Key, above, below)
		}
		many := 0
		for _, g := range s.Groups() {
			many += g.Many
			if g.Kind.String() == "" {
				t.Errorf("%s: a facet with no name", c.Key)
			}
		}
		if many != len(s.Facets) {
			t.Errorf("%s: %d facets in groups of %d", c.Key, many, len(s.Facets))
		}
	}
	if _, ok := Named("cabochon"); ok {
		t.Error("a stone with no facets has a cut")
	}
}

// The guard itself: a solid with a facet taken away is told as open.
func TestAStoneWithAHoleIsNotClosed(t *testing.T) {
	t.Parallel()
	s := stone(t, named(t, Usually))
	s.Facets = s.Facets[1:]
	if len(closed(s)) == 0 {
		t.Error("a stone with no table passes as closed")
	}
}

// FR-090: a round brilliant has 57 facets and a culet, from the top to the foot, at the
// angles it is cut to.
func TestTheRoundBrilliant(t *testing.T) {
	t.Parallel()
	s := stone(t, named(t, Usually))
	want := []struct {
		kind Kind
		many int
		lean float64
	}{{Table, 1, 0}, {Star, 8, 24.57}, {Kite, 8, 34.5}, {UpperGirdle, 16, 42.03}, {Girdle, 32, 90}, {LowerGirdle, 16, 42.78}, {Main, 8, 40.75}, {Culet, 1, 0}}
	groups := s.Groups()
	if len(groups) != len(want) {
		t.Fatalf("%d kinds of facet", len(groups))
	}
	for i, w := range want {
		g := groups[i]
		if g.Kind != w.kind || g.Many != w.many || g.Crown != (w.kind < Girdle) {
			t.Errorf("%d: %d of %s, crown %v", i, g.Many, g.Kind, g.Crown)
		}
		near(t, g.Kind.String(), float64(g.Least), w.lean, 0.005)
		near(t, g.Kind.String(), float64(g.Most), w.lean, 0.005)
	}
	if above, below := s.Counted(); above != 33 || below != 25 {
		t.Errorf("%d above and %d below", above, below)
	}
}

func box(x, y, z float64) []Plane {
	return []Plane{
		{Out: space.Vec{X: 1}, At: x}, {Out: space.Vec{X: -1}, At: x}, {Out: space.Vec{Y: 1}, At: y}, {Out: space.Vec{Y: -1}, At: y},
		{Out: space.Vec{Z: 1}, At: z, Crown: true}, {Out: space.Vec{Z: -1}, At: z},
	}
}

// FR-109: a set of facets that leaves a gap, one with a facet twice and one with a facet
// the others cut away are each refused.
func TestASolidThatCannotBeIsRefused(t *testing.T) {
	t.Parallel()
	c := named(t, Usually)
	planes := c.planes(c.Usual)
	noCrown := slices.DeleteFunc(slices.Clone(planes), func(p Plane) bool { return p.Crown })
	for name, set := range map[string][]Plane{
		"no crown":                    noCrown,
		"three facets":                box(1, 1, 1)[:3],
		"a box with no lid":           box(1, 1, 1)[:4],
		"nothing":                     nil,
		"a facet away from the stone": append(slices.Clone(planes), Plane{Out: space.Up, At: 9}),
		"one facet twice":             append(slices.Clone(planes), planes[0]),
	} {
		if s, err := Close(set); !errors.Is(err, ErrOpen) || s != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// FR-109: every setting of every cut goes to an end, where its arrow stops; each stone on
// the way is closed and has the facets it began with.
func TestEveryEndOfEverySetting(t *testing.T) {
	t.Parallel()
	for _, c := range Cuts {
		t.Run(c.Key, func(t *testing.T) {
			t.Parallel()
			above, below := stone(t, c).Counted()
			for of := range Settings {
				for _, way := range []int{-1, 1} {
					by, steps := Moves{}, 0
					for {
						to, ok := c.Moved(by, of, way)
						if !ok {
							if to != by {
								t.Errorf("setting %d moves where it cannot", of)
							}
							break
						}
						by, steps = to, steps+1
						s, err := c.Stone(by)
						if err != nil {
							t.Fatalf("setting %d at %v: %v", of, by, err)
						}
						if faults := closed(s); len(faults) > 0 {
							t.Fatalf("setting %d at %v: %v", of, by, faults)
						}
						if a, b := s.Counted(); a != above || b != below {
							t.Fatalf("setting %d at %v: %d and %d facets", of, by, a, b)
						}
					}
					if fixed := slices.Contains(c.Fixed, of); fixed != (steps == 0) {
						t.Errorf("setting %d goes %d steps, fixed %v", of, steps, fixed)
					}
				}
			}
		})
	}
}
