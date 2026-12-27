package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Origins is where the parts of the pages about origins sit.
type Origins struct {
	World   OriginsWorld
	Stone   OriginsStone
	Place   OriginsPlace
	Forming OriginsForming
	// Closer is the map that is a page of its own over the baseline CareY.
	Closer image.Rectangle
	CareY  int
	// Cells are the rows of a list, down one column and then the next.
	Cells []image.Rectangle
}

// OriginsWorld is the page of the world: the map over its key, two tallies of so many rows and
// how to read it. Each starts with a bar.
type OriginsWorld struct {
	Map                   image.Rectangle
	KeyY                  int
	Countries, Ways, Care image.Rectangle
	Rows, Step            int
	CarePx, CareStep      int
}

// OriginsStone is one gemstone's: its map over its key, its places, its photograph, how it forms
// and the countries named without a place. Those two start where their boxes do or under what is
// over them. CareY is the baseline of the caveat where it stands in the middle under all.
type OriginsStone struct {
	Map         image.Rectangle
	KeyY        int
	Places      image.Rectangle
	Step        int
	Care        image.Rectangle
	CareY       int
	Photo       image.Rectangle
	How, Only   image.Rectangle
	Bare        image.Rectangle // the photograph where there is no map
	Known, Told image.Rectangle // what stands beside or under that
}

// OriginsPlace is one place's: its map, seen from Farther steps off, what is said and the
// gemstones named for it under Bar.
type OriginsPlace struct {
	Map     image.Rectangle
	Farther int
	Said    image.Rectangle
	Bar     image.Rectangle
	Tiles   []image.Rectangle
	Few     []image.Rectangle // wider ones, for no more than there are of them
	CareY   int
}

// OriginsForming is the drawing of how gemstones form over the nine ways.
type OriginsForming struct {
	Drawing image.Rectangle
	Ways    []image.Rectangle
}

func (g *Geometry) origins() {
	const (
		round           = 360.0 // degrees across the map of the world, which is as tall as high
		high            = 133.0
		overKey, header = 42, atlas.HeadBar
		down, columns   = 79, 3 // how tall a row of a list is
	)
	tall := func(w int) int { return int(float64(w) * high / round) }
	x, w := g.Across()
	at := Origins{World: OriginsWorld{Map: rect(x, atlas.PageTop, w, tall(w))}, CareY: g.End() - 14}
	at.World.KeyY = at.World.Map.Max.Y + overKey
	at.Closer = image.Rect(x, atlas.PageTop, x+w, g.End()-64)
	top := at.World.KeyY + 24
	list := image.Rect(x, atlas.PageTop, x+w, g.End())
	if g.Wide() {
		at.World.Rows, at.World.Step = 5, 43
		at.World.Countries, at.World.Ways, at.World.Care = image.Rect(40, top, 760, g.End()), image.Rect(780, top, 1400, g.End()), image.Rect(1420, top, 2120, g.End())
		at.World.CarePx, at.World.CareStep = 34, 42
		stone := rect(x, atlas.PageTop, 1400, tall(1400))
		under := stone.Max.Y + 72
		at.Stone = OriginsStone{
			Map: stone, KeyY: stone.Max.Y + 44, Places: image.Rect(1470, atlas.PageTop, 2120, 1060), Step: 50,
			Care: image.Rect(1470, 1076, 2120, g.End()), Photo: rect(x, under, 420, 300),
			How: image.Rect(490, under, 1440, g.End()), Only: image.Rect(x, under+326, 1440, g.End()),
			Bare: rect(x, atlas.PageTop, 1000, 800), Known: rect(1080, atlas.PageTop, 1040, 220), Told: image.Rect(1080, 400, 2120, g.End()),
		}
		at.Place = OriginsPlace{Map: rect(x, atlas.PageTop, 780, 690), Said: image.Rect(850, atlas.PageTop, 2120, 850), Bar: rect(x, 862, w, header), CareY: 1248}
		at.Place.Tiles, at.Place.Few = atlas.Grid(rect(x, 924, w, 280), 10, 1, 10), atlas.Grid(rect(x, 924, w, 280), 8, 1, 10)
		at.Forming.Drawing = rect(x, atlas.PageTop, w, 740)
		at.Cells = downward(list, columns, down)
	} else {
		const step, over, under = 78, 36, 34
		at.World.Rows, at.World.Step = 7, step
		rows := header + at.World.Rows*step
		at.World.Countries, at.World.Ways = rect(60, top, 735, rows), rect(825, top, 735, rows)
		at.World.Care = image.Rect(x, top+rows+over, x+w, g.End())
		at.World.CarePx, at.World.CareStep = 40, 52
		stone := rect(x, atlas.PageTop, w, tall(w))
		y := stone.Max.Y + 44 + under
		at.Stone = OriginsStone{
			Map: stone, KeyY: stone.Max.Y + 44, Places: image.Rect(x, y, 820, 1750), Step: 50, CareY: 1800,
			Photo: rect(850, y, 710, 360), How: image.Rect(850, y+380, 1560, 1750), Only: image.Rect(850, y+380, 1560, 1750),
			Bare: rect(x, atlas.PageTop, w, 800), Known: rect(x, 980, w, 220), Told: image.Rect(x, 1220, x+w, g.End()),
		}
		at.Place = OriginsPlace{Map: rect(x, atlas.PageTop, w, 540), Farther: 1, Said: image.Rect(x, 712, x+w, 1270), Bar: rect(x, 1284, w, header), CareY: 1812}
		at.Place.Tiles = atlas.Grid(rect(x, 1346, w, 416), 5, 2, 10)
		at.Forming.Drawing = rect(x, atlas.PageTop, w, 800)
		at.Cells = downward(list, columns-1, down)
	}
	at.Forming.Ways = waysUnder(at.Forming.Drawing, g.End(), g.Wide())
	g.Origins = at
}

// downward are boxes tall high that fill r, down one column and then the next.
func downward(r image.Rectangle, columns, tall int) (out []image.Rectangle) {
	const apart = 30
	each := r.Dy() / tall
	for _, c := range atlas.Grid(r, columns, 1, apart) {
		for i := range each {
			out = append(out, rect(c.Min.X, c.Min.Y+i*tall, c.Dx(), tall))
		}
	}
	return out
}

// waysUnder are the places of the nine ways between the drawing over them and foot.
func waysUnder(over image.Rectangle, foot int, wide bool) []image.Rectangle {
	const nine, across, near, apart = 9, 3, 12, 20
	columns := 1
	if wide {
		columns = across
	}
	r := image.Rect(over.Min.X, over.Max.Y+near, over.Max.X, foot)
	h := r.Dy() / (nine / columns)
	var out []image.Rectangle
	for row := range nine / columns {
		out = append(out, atlas.Grid(rect(r.Min.X, r.Min.Y+row*h, r.Dx(), h), columns, 1, apart)...)
	}
	return out
}
