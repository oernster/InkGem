package space

import (
	"math"
	"testing"

	"inkgem/internal/domain/optics"
)

func near(t *testing.T, what string, got, want Vec) {
	t.Helper()
	if got.Plus(want, -1).Long() > 1e-12 {
		t.Errorf("%s: %v, want %v", what, got, want)
	}
}

func TestPlacesAndWays(t *testing.T) {
	t.Parallel()
	near(t, "right across away is up", Vec{X: 1}.Cross(Vec{Y: 1}), Up)
	near(t, "one long", Vec{X: 3, Z: 4}.Unit(), Vec{X: 0.6, Z: 0.8})
	near(t, "leaning over whole", Leaning(optics.Flat), Vec{X: 1})
	if a := Up.To(Leaning(30)); math.Abs(float64(a)-30) > 1e-12 {
		t.Errorf("leans %v", a)
	}
}

// FR-090: from above, the right of the stone is the right of the page and its far side the
// top; from the side its top is; from below its near side comes up. A turn goes about the upright.
func TestWhereTheReaderLooksFrom(t *testing.T) {
	t.Parallel()
	at := Vec{X: 1, Y: 2, Z: 3}
	for _, c := range []struct {
		name string
		from View
		want Vec
	}{
		{"above", View{}, Vec{1, 2, 3}}, {"the side", View{Lean: 90}, Vec{1, 3, -2}},
		{"below", View{Lean: 180}, Vec{1, -2, -3}}, {"above, turned", View{Turn: 90}, Vec{-2, 1, 3}},
	} {
		right, up, eye := c.from.Seen(at)
		near(t, c.name, Vec{right, up, eye}, c.want)
	}
}
