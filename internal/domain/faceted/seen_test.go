package faceted

import (
	"math"
	"testing"

	"inkgem/internal/domain/space"
)

// area is that of a flat shape whose corners go round to the left.
func area(line [][2]float64) (sum float64) {
	for i, a := range line {
		b := line[(i+1)%len(line)]
		sum += (a[0]*b[1] - a[1]*b[0]) / 2
	}
	return sum
}

// FR-090: a cube from above is a square; from its edge it shows two sides, root 2 wide.
func TestACubeFromAboveAndFromItsEdge(t *testing.T) {
	t.Parallel()
	cube, err := Close(box(1, 1, 1))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		from      space.View
		faces     int
		wide, all float64
	}{{space.View{}, 1, 1, 1}, {space.View{Turn: 45, Lean: 90}, 2, math.Sqrt2, math.Sqrt2}, {space.View{Lean: 180}, 1, 1, 1}} {
		seen := cube.Seen(c.from)
		if len(seen.Facets) != c.faces || len(seen.Outline) != 4 {
			t.Errorf("%v: %d faces, %d corners round them", c.from, len(seen.Facets), len(seen.Outline))
		}
		low, high := math.Inf(1), math.Inf(-1)
		for _, p := range seen.Outline {
			low, high = min(low, p[0]), max(high, p[0])
		}
		near(t, "how wide it is", high-low, c.wide*cube.High.X*2, 1e-6)
		near(t, "how much of the page", area(seen.Outline), c.all*cube.High.X*cube.High.X*4, 1e-6)
	}
}

// FR-090: from everywhere the facets seen fill the line round them, each once.
func TestTheFacetsSeenFillTheOutline(t *testing.T) {
	t.Parallel()
	for _, c := range Cuts {
		s := stone(t, c)
		for _, from := range []space.View{{}, {Turn: 14, Lean: 58}, {Lean: 180}, {Lean: 90}, {Turn: 200, Lean: 30}} {
			seen, sum := s.Seen(from), 0.0
			for _, f := range seen.Facets {
				sum += math.Abs(area(f.Corners))
			}
			near(t, c.Key, sum, area(seen.Outline), 1e-6)
		}
	}
}

// FR-109: a corner that stands on a straight edge is none.
func TestACornerOnAStraightEdgeIsNone(t *testing.T) {
	t.Parallel()
	square := []space.Vec{{}, {X: 1}, {X: 2}, {X: 2, Y: 2}, {Y: 2}, {Y: 2}}
	if kept := tidy(square); len(kept) != 4 {
		t.Errorf("a square has %d corners: %v", len(kept), kept)
	}
	if kept := tidy([]space.Vec{{}, {X: 1}, {X: 2}}); len(kept) >= triangle {
		t.Errorf("a line has %d corners", len(kept))
	}
}
