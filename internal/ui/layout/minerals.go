package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Minerals is where the parts of the pages of the minerals sit.
type Minerals struct {
	// Head is over the list, whose columns start at Columns and end where the next does.
	Head    image.Rectangle
	Rows    []image.Rectangle
	Columns []atlas.Column
	One     Mineral
}

// Mineral is one mineral's page: its photograph, its formula and its class beside that, its
// figures, what is said of it and its gemstones.
type Mineral struct {
	Photo     image.Rectangle
	Formula   atlas.Column
	Foot      int // the lowest that stands beside the photograph
	Rows      Figured
	Words     atlas.Passage
	Gemstones Band
}

func (g *Geometry) minerals() {
	const headY, headH = 146, 52
	x, w := g.Across()
	n, starts := 11, []int{0, 380, 1010, 1380}
	one := Mineral{Photo: rect(x, atlas.PageTop, 620, 520), Formula: atlas.Column{X: 680, Room: 336, TitleY: 220}, Foot: 670,
		Rows:      Figured{Column: atlas.Column{X: 1030, Room: 1090, TitleY: 196}, Step: 54, Limit: 790},
		Words:     atlas.Passage{Column: atlas.Column{X: x, Room: 960, TitleY: 736}, Foot: g.End(), Px: atlas.SmallPx},
		Gemstones: banded(image.Rect(1030, 800, 2120, g.End()))}
	if !g.Wide() {
		n, starts = 15, []int{0, 300, 800, 1110}
		one = Mineral{Photo: rect(x, atlas.PageTop, 620, 500), Formula: atlas.Column{X: 710, Room: 850, TitleY: 220}, Foot: 650,
			Rows:      Figured{Column: atlas.Column{X: x, Room: w, TitleY: 716}, Step: 54, Limit: 1360},
			Words:     atlas.Passage{Column: atlas.Column{X: 710, Room: 850}, Foot: 650, Px: atlas.KeyPx},
			Gemstones: banded(image.Rect(x, 1384, x+w, g.End()))}
	}
	m := Minerals{Head: rect(x, headY, w, headH), One: one}
	m.Rows = atlas.Grid(image.Rect(x, m.Head.Max.Y, x+w, g.End()), 1, n, 0)
	const apart = 14
	for i, from := range starts {
		to := w + apart
		if i+1 < len(starts) {
			to = starts[i+1]
		}
		m.Columns = append(m.Columns, atlas.Column{X: x + from, Room: to - from - apart})
	}
	g.Minerals = m
}
