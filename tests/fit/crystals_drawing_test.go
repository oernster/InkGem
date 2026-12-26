package fit

import (
	"image"
	"image/color"
	"testing"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/solids"
	shared "remarkablepro-common/ui/theme"

	"inkgem/internal/domain/crystals"
	"inkgem/internal/infrastructure/packed"
	"inkgem/internal/ui/paint"
	"inkgem/internal/ui/theme"
)

const sheetWide, sheetHigh = 700, 600

// drawRoom is where a drawing goes, short of the edge of its canvas on every side.
var drawRoom = image.Rect(40, 40, sheetWide-40, sheetHigh-40)

// drawn is how many pixels a drawing has of each colour; one outside its room is a fault.
func drawn(t *testing.T, name string, draw func(c canvas.Canvas)) map[color.RGBA]int {
	t.Helper()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	c := canvas.NewWhite(fonts, sheetWide, sheetHigh)
	draw(c)
	out, over := map[color.RGBA]int{}, 0
	for y := range sheetHigh {
		for x := range sheetWide {
			col := c.Img.RGBAAt(x, y)
			out[col]++
			if col != shared.White && !image.Pt(x, y).In(drawRoom) {
				over++
			}
		}
	}
	if over > 0 {
		t.Errorf("%s: %d pixels outside its room", name, over)
	}
	return out
}

// FR-060, FR-061: each system and each lattice is drawn in its room; the points inside a
// cell are of another colour and only a lattice that has some shows it.
func TestTheCellsAreDrawn(t *testing.T) {
	t.Parallel()
	for s := range crystals.Systems {
		got := drawn(t, s.String(), func(c canvas.Canvas) { paint.DrawSystem(c, drawRoom, s) })
		if got[theme.CornerPoint] == 0 || got[theme.MiddlePoint] != 0 || got[shared.Black] == 0 {
			t.Errorf("%s: %d and %d", s, got[theme.CornerPoint], got[theme.MiddlePoint])
		}
	}
	for _, l := range crystals.Lattices {
		const corners = 8
		got := drawn(t, l.System.String(), func(c canvas.Canvas) { paint.DrawLattice(c, drawRoom, l) })
		if (got[theme.MiddlePoint] > 0) != (l.Points() > corners) {
			t.Errorf("%s, %s: %d pixels of the points inside", l.System, l.Centring, got[theme.MiddlePoint])
		}
	}
}

// FR-062, FR-064: every structure is drawn in its room from both sides, one cell and
// several, with each of its elements to be seen and named in the key.
func TestTheStructuresAreDrawn(t *testing.T) {
	t.Parallel()
	all, err := packed.Structures()
	if err != nil {
		t.Fatal(err)
	}
	for i := range all.Structures {
		s := &all.Structures[i]
		for _, v := range []solids.View{paint.FromCorner, paint.StraightOn} {
			for _, several := range []bool{false, true} {
				got := drawn(t, s.Name, func(c canvas.Canvas) {
					if plain := paint.DrawStructure(c, drawRoom, s, several, v); len(plain) > 0 {
						t.Errorf("%s: no colour for %q", s.Name, plain)
					}
				})
				for _, e := range s.Elements() {
					// One atom may stand wholly behind another seen straight on.
					if col, _ := theme.Atom(e); v == paint.FromCorner && got[col] == 0 {
						t.Errorf("%s: no %s to be seen", s.Name, e)
					}
				}
			}
		}
		lines := 0
		key := drawn(t, s.Name+"'s key", func(c canvas.Canvas) {
			lines = paint.DrawAtomKey(c, image.Pt(drawRoom.Min.X, drawRoom.Min.Y+paint.KeyStep), drawRoom.Dx(), s)
		})
		for _, e := range s.Elements() {
			if col, _ := theme.Atom(e); key[col] == 0 {
				t.Errorf("%s: no %s in the key", s.Name, e)
			}
		}
		const most = 3
		if lines < 1 || lines > most {
			t.Errorf("%s: a key of %d lines", s.Name, lines)
		}
	}
}

// NFR-PERF: the drawing that takes longest, to be read with -bench.
func BenchmarkTheLargestStructure(b *testing.B) {
	all, err := packed.Structures()
	if err != nil {
		b.Fatal(err)
	}
	fonts, err := canvas.NewFonts()
	if err != nil {
		b.Fatal(err)
	}
	s, ok := all.Of("Almandine")
	if !ok {
		b.Fatal("not held")
	}
	c := canvas.NewWhite(fonts, sheetWide, sheetHigh)
	for b.Loop() {
		paint.DrawStructure(c, drawRoom, s, true, paint.FromCorner)
	}
}

// FR-062: every element of a structure has a colour and no two of one structure share one.
func TestNoTwoElementsOfAStructureLookAlike(t *testing.T) {
	t.Parallel()
	all, err := packed.Structures()
	if err != nil {
		t.Fatal(err)
	}
	for i := range all.Structures {
		s := &all.Structures[i]
		had := map[color.RGBA]string{}
		for _, e := range s.Elements() {
			col, ok := theme.Atom(e)
			if !ok || had[col] != "" {
				t.Errorf("%s: %s has no colour or that of %q", s.Name, e, had[col])
			}
			had[col] = e
		}
	}
}
