package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// TurnedList is the stones that change colour: a name, then so many Cells across in each row,
// each with a swatch so wide.
type TurnedList struct {
	Says   Told
	Rows   []image.Rectangle
	Name   int // the room of a name
	Swatch int
}

// Colours is one stone's page. Under its photograph the parts follow each other from Under down
// to Low; where Side has room the figures stand there.
type Colours struct {
	Photo  image.Rectangle
	Beside atlas.Column
	Foot   int // of what is beside the photograph
	Shown  []image.Rectangle
	Under  atlas.Column
	Left   int          // the room of the parts beside the figures
	Side   atlas.Column // of the figures; of no room where they go under the rest
	Low    int
	Block  int // the side of the block
	Each   int // from a direction to the next
	Swatch int
	Rowed  TurnedList // of the stones of another colour in the list
	NotIn  bool       // which direction is not known is said over the swatches
}

// turnedCells is how many colours a stone has at most.
const turnedCells = 3

func (g *Geometry) colours() {
	const saysPx, saysStep, top, wideTop, gap = 36, 48, 290, 270, 16
	x, w := g.Across()
	rows, from, name, swatch := 9, wideTop, 390, 130
	if !g.Wide() {
		rows, from, name, swatch = 14, top, 340, 96
	}
	list := TurnedList{Says: Told{Column: atlas.Column{X: x, Room: w, TitleY: 192}, Lines: 2, Px: saysPx, Step: saysStep}, Name: name, Swatch: swatch}
	high := (g.End() - from) / rows
	for i := range rows {
		list.Rows = append(list.Rows, rect(x, from+i*high, w, high-gap))
	}
	g.Spectra.Turned = list
	g.Spectra.Along, g.Spectra.Unplaced = g.coloursPage(true), g.coloursPage(false)
}

// coloursPage is the page of a stone whose directions are known or are not.
func (g *Geometry) coloursPage(placed bool) Colours {
	const (
		to, sideFrom             = 40, 1330
		swatchUp, swatchHigh     = 150, 96
		underPhoto, betweenBoxes = 70, 16
		firstDown                = 42
	)
	x, w := g.Across()
	photo := map[bool]map[bool]image.Point{true: {true: {720, 560}, false: {620, 470}}, false: {true: {700, 545}, false: {600, 460}}}[g.Wide()][placed]
	at := Colours{Photo: rect(x, atlas.PageTop, photo.X, photo.Y), Under: atlas.Column{X: x, Room: w, TitleY: atlas.PageTop + photo.Y + underPhoto}, Left: w, Low: g.End(), Block: 300, Each: 126, Swatch: 220}
	at.Beside = atlas.Column{X: at.Photo.Max.X + to, Room: x + w - at.Photo.Max.X - to, TitleY: atlas.PageTop + firstDown}
	at.Rowed = TurnedList{Name: 340, Swatch: 96}
	if placed {
		at.Each = 140
	}
	if g.Wide() {
		at.Left, at.Side = sideFrom-to-x, atlas.Column{X: sideFrom, Room: x + w - sideFrom}
		at.Block, at.Each, at.Swatch, at.NotIn = 250, 100, 260, true
		at.Rowed.Name = 300
		if placed {
			at.Each = 118
		}
	}
	at.Foot = at.Photo.Max.Y
	if !placed {
		boxes := image.Rect(at.Beside.X, at.Photo.Max.Y-swatchUp, x+w, at.Photo.Max.Y-swatchUp+swatchHigh)
		at.Shown = atlas.Grid(boxes, turnedCells, 1, betweenBoxes)
		at.Foot = boxes.Min.Y
	}
	return at
}
