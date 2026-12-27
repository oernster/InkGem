package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Gemstones is where the parts of the pages of the gemstones sit.
type Gemstones struct {
	Families []Band
	One      Gemstone
	Beside   Beside
	Ranked   Ranked
	// Columns are those of every figure of a stone, from their tops to Foot.
	Columns []atlas.Column
	Foot    int
}

// Band is a row of gemstones under the name of their family.
type Band struct {
	Bar   image.Rectangle
	Tiles []image.Rectangle
}

// Gemstone is one stone's page: its photograph, what it is beside that, its figures and what
// is said of it over the page's last line.
type Gemstone struct {
	Photo     image.Rectangle
	What      atlas.Column
	FormulaPx int
	Rows      Figured // TitleY is nothing where they follow the formula
	Words     atlas.Passage
	Last      atlas.Column
	Links     image.Rectangle // the buttons to the other subjects
}

// Linked are the places of n of those buttons, which share the whole row.
func (g Gemstone) Linked(n int) []image.Rectangle { return atlas.Grid(g.Links, n, 1, buttonGap) }

// Beside is some stones side by side: a photograph and a name at the head of each column,
// with the names of the rows in Side.
type Beside struct {
	Side           image.Rectangle
	Heads          []image.Rectangle
	Photo, NameY   int // how tall a photograph is; the middle of the names
	LabelPx, Lines int
	Rows           image.Rectangle
}

// Ranked is the gemstones by one figure.
type Ranked struct {
	Choices []image.Rectangle
	Rows    []image.Rectangle
	Bars    [2]int // where the scale starts and ends
	TicksY  int
	Words   atlas.Passage
}

// The parts the pages of the gemstones and the minerals share.
const (
	tileGap    = 14
	buttonGap  = 16
	tileAcross = 4
)

func (g *Geometry) gemstones() {
	x, w := g.Across()
	bands, foot, ranks := 3, 130, 12
	one := Gemstone{Photo: rect(x, atlas.PageTop, 880, 640), What: atlas.Column{X: 960, Room: 1160, TitleY: 206}, FormulaPx: atlas.FigurePx,
		Rows:  Figured{Column: atlas.Column{X: 960, Room: 1160}, Step: 70, Limit: 810},
		Words: atlas.Passage{Column: atlas.Column{X: x, Room: w, TitleY: 876}}}
	beside := Beside{LabelPx: atlas.SmallPx, Lines: 2}
	side, columns := 420, 2
	if !g.Wide() {
		bands, foot, ranks = 5, 156, 19
		one = Gemstone{Photo: rect(x, atlas.PageTop, 700, 560), What: atlas.Column{X: 790, Room: 770, TitleY: 206}, FormulaPx: atlas.LabelPx,
			Rows:  Figured{Column: atlas.Column{X: x, Room: w, TitleY: 790}, Step: 70, Limit: 1240},
			Words: atlas.Passage{Column: atlas.Column{X: x, Room: w}}}
		beside, side, columns = Beside{LabelPx: 36, Lines: 3}, 330, 1
	}
	const lastUp, overLast = 22, 44
	tall := g.Pager.Earlier.Dy()
	one.Links = rect(x, g.Pager.Earlier.Min.Y-buttonGap-tall, w, tall)
	one.Last = atlas.Column{X: x, Room: w, TitleY: one.Links.Min.Y - lastUp}
	one.Words.Foot, one.Words.Px = one.Last.TitleY-overLast, atlas.LabelPx
	g.Gemstones = Gemstones{Families: g.bands(bands), One: one, Beside: g.sideBySide(beside, side), Ranked: g.ranked(ranks, foot),
		Columns: atlas.Columned(rect(x, atlas.PageTop, w, 0), columns), Foot: g.End()}
}

// bands are n families that fill the page.
func (g *Geometry) bands(n int) (out []Band) {
	x, w := g.Across()
	for _, r := range atlas.Grid(image.Rect(x, atlas.PageTop, x+w, g.End()), 1, n, tileGap) {
		out = append(out, banded(r))
	}
	return out
}

// banded is a name over stones that fill r.
func banded(r image.Rectangle) Band {
	bar, under := r, r
	bar.Max.Y = r.Min.Y + atlas.HeadBar
	under.Min.Y = bar.Max.Y
	return Band{Bar: bar, Tiles: atlas.Grid(under, tileAcross, 1, tileGap)}
}

func (g *Geometry) sideBySide(b Beside, side int) Beside {
	const photo, name, rows, stones = 256, 296, 342, 4
	x, w := g.Across()
	b.Photo, b.NameY = photo, atlas.PageTop+name
	b.Side = image.Rect(x, atlas.PageTop, x+side, atlas.PageTop+rows)
	b.Heads = atlas.Grid(image.Rect(x+side, atlas.PageTop, x+w, atlas.PageTop+rows), stones, 1, 0)
	b.Rows = image.Rect(x, atlas.PageTop+rows, x+w, g.End())
	return b
}

func (g *Geometry) ranked(n, foot int) Ranked {
	const (
		choicesY, choiceH, choices = 146, 84, 5
		top, ticksUp               = 300, 32
		names, values              = 480, 316 // what stands at each side of the bars
		wordsDown, wordsPx         = 52, 36
	)
	x, w := g.Across()
	list := image.Rect(x, top, x+w, g.End()-foot)
	return Ranked{Choices: atlas.Grid(rect(x, choicesY, w, choiceH), choices, 1, buttonGap), Rows: atlas.Grid(list, 1, n, 0),
		Bars: [2]int{x + names, x + w - values}, TicksY: top - ticksUp,
		Words: atlas.Passage{Column: atlas.Column{X: x, Room: w, TitleY: list.Max.Y + wordsDown}, Foot: g.End(), Px: wordsPx}}
}
