package layout

import (
	"image"
	"testing"

	"remarkablepro-common/domain/surface"

	"inkgem/internal/application"
)

// The places of the approved drawings: the first tile and the last of each layout,
// to the nearest pixel (FR-001).
func TestTheTilesAreThoseOfTheDrawings(t *testing.T) {
	t.Parallel()
	for l, want := range map[surface.Layout][2]image.Rectangle{
		surface.Landscape: {image.Rect(40, 156, 440, 788), image.Rect(1720, 808, 2120, 1440)},
		surface.Portrait:  {image.Rect(60, 156, 800, 504), image.Rect(820, 1628, 1560, 1976)},
	} {
		g := For(l)
		if len(g.Front) != len(application.Subjects) {
			t.Fatalf("%s: %d tiles", l, len(g.Front))
		}
		if got := [2]image.Rectangle{g.Front[0].Box, g.Front[len(g.Front)-1].Box}; got != want {
			t.Errorf("%s: %v, not %v", l, got, want)
		}
		for i, f := range g.Front {
			if !f.Art.In(f.Box) || f.NameY < f.Art.Max.Y || f.UnderY < f.NameY || f.UnderY > f.Box.Max.Y || f.Box.Max.Y > g.NavRule {
				t.Errorf("%s: the parts of tile %d leave it", l, i)
			}
			for _, o := range g.Front[:i] {
				if f.Box.Overlaps(o.Box) {
					t.Errorf("%s: %v and %v overlap", l, f.Box, o.Box)
				}
			}
		}
	}
}
