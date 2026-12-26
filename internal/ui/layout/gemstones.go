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

// Passage is where words go that may take what room there is, down to Foot. TitleY is the
// baseline of the first line; where it is nothing they start under what is over them.
type Passage struct {
	atlas.Column
	Foot, Px int
}

// Gemstone is one stone's page: its photograph, what it is beside that, its figures and what
// is said of it over the page's last line.
type Gemstone struct {
	Photo     image.Rectangle
	What      atlas.Column
	FormulaPx int
	Rows      Figured // TitleY is nothing where they follow the formula
	Words     Passage
	Last      atlas.Column
}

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
	Words   Passage
}

// The parts the pages of the gemstones and the minerals share.
const (
	HeadBar     = 52 // a name over figures or stones
	tileGap     = 14
	buttonGap   = 16
	tileAcross  = 4
	arrowAcross = 110
	// saysAcross is wide enough for what comes of asking for an article, in portrait.
	saysAcross = 370
)

func (g *Geometry) gemstones() {
	x, w := g.across()
	bands, foot, ranks := 3, 130, 12
	one := Gemstone{Photo: rect(x, atlas.PageTop, 880, 640), What: atlas.Column{X: 960, Room: 1160, TitleY: 206}, FormulaPx: atlas.FigurePx,
		Rows:  Figured{Column: atlas.Column{X: 960, Room: 1160}, Step: 70, Limit: 810},
		Words: Passage{Column: atlas.Column{X: x, Room: w, TitleY: 876}}}
	beside := Beside{LabelPx: atlas.SmallPx, Lines: 2}
	side, columns := 420, 2
	if !g.Wide() {
		bands, foot, ranks = 5, 156, 19
		one = Gemstone{Photo: rect(x, atlas.PageTop, 700, 560), What: atlas.Column{X: 790, Room: 770, TitleY: 206}, FormulaPx: atlas.LabelPx,
			Rows:  Figured{Column: atlas.Column{X: x, Room: w, TitleY: 790}, Step: 70, Limit: 1240},
			Words: Passage{Column: atlas.Column{X: x, Room: w}}}
		beside, side, columns = Beside{LabelPx: 36, Lines: 3}, 330, 1
	}
	const lastUp, overLast = 16, 60
	one.Last = atlas.Column{X: x, Room: w, TitleY: g.end() - lastUp}
	one.Words.Foot, one.Words.Px = g.end()-overLast, atlas.LabelPx
	g.Gemstones = Gemstones{Families: g.bands(bands), One: one, Beside: g.sideBySide(beside, side), Ranked: g.ranked(ranks, foot),
		Columns: columned(rect(x, atlas.PageTop, w, 0), columns), Foot: g.end()}
}

// bands are n families that fill the page.
func (g *Geometry) bands(n int) (out []Band) {
	x, w := g.across()
	for _, r := range atlas.Grid(image.Rect(x, atlas.PageTop, x+w, g.end()), 1, n, tileGap) {
		out = append(out, banded(r))
	}
	return out
}

// banded is a name over stones that fill r.
func banded(r image.Rectangle) Band {
	bar, under := r, r
	bar.Max.Y = r.Min.Y + HeadBar
	under.Min.Y = bar.Max.Y
	return Band{Bar: bar, Tiles: atlas.Grid(under, tileAcross, 1, tileGap)}
}

func (g *Geometry) sideBySide(b Beside, side int) Beside {
	const photo, name, rows, stones = 256, 296, 342, 4
	x, w := g.across()
	b.Photo, b.NameY = photo, atlas.PageTop+name
	b.Side = image.Rect(x, atlas.PageTop, x+side, atlas.PageTop+rows)
	b.Heads = atlas.Grid(image.Rect(x+side, atlas.PageTop, x+w, atlas.PageTop+rows), stones, 1, 0)
	b.Rows = image.Rect(x, atlas.PageTop+rows, x+w, g.end())
	return b
}

func (g *Geometry) ranked(n, foot int) Ranked {
	const (
		choicesY, choiceH, choices = 146, 84, 5
		top, ticksUp               = 300, 32
		names, values              = 480, 316 // what stands at each side of the bars
		wordsDown, wordsPx         = 52, 36
	)
	x, w := g.across()
	list := image.Rect(x, top, x+w, g.end()-foot)
	return Ranked{Choices: atlas.Grid(rect(x, choicesY, w, choiceH), choices, 1, buttonGap), Rows: atlas.Grid(list, 1, n, 0),
		Bars: [2]int{x + names, x + w - values}, TicksY: top - ticksUp,
		Words: Passage{Column: atlas.Column{X: x, Room: w, TitleY: list.Max.Y + wordsDown}, Foot: g.end(), Px: wordsPx}}
}

// columned are n columns from the top of r.
func columned(r image.Rectangle, n int) (out []atlas.Column) {
	const apart = 40
	for _, c := range atlas.Grid(r, n, 1, apart) {
		out = append(out, atlas.Column{X: c.Min.X, Room: c.Dx(), TitleY: c.Min.Y})
	}
	return out
}

// foot is the strip of buttons along the foot of a page.
func (g Geometry) foot() image.Rectangle {
	x, w := g.across()
	return rect(x, g.Pager.Earlier.Min.Y, w, buttonH)
}

// Along are n buttons there.
func (g Geometry) Along(n int) []image.Rectangle { return atlas.Grid(g.foot(), n, 1, buttonGap) }

// Between are n buttons there between the arrows to what stands before and after, the last
// one wide enough for what comes of asking for an article.
func (g Geometry) Between(n int) (earlier, later image.Rectangle, strip []image.Rectangle) {
	earlier, later = atlas.Ends(g.foot(), arrowAcross)
	between := image.Rect(earlier.Max.X+buttonGap, earlier.Min.Y, later.Min.X-buttonGap, earlier.Max.Y)
	if g.Wide() {
		return earlier, later, atlas.Grid(between, n, 1, buttonGap)
	}
	says := between
	says.Min.X = says.Max.X - saysAcross
	between.Max.X = says.Min.X - buttonGap
	return earlier, later, append(atlas.Grid(between, n-1, 1, buttonGap), says)
}
