// Package layout is where everything sits on the atlas's screens, in pixels, in
// each layout: the places of the approved drawings. It draws nothing.
package layout

import (
	"image"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"
)

func rect(x, y, w, h int) image.Rectangle { return screens.Rect(x, y, w, h) }

// Geometry is one layout: what every atlas shares, then each of this one's pages.
type Geometry struct {
	atlas.Geometry

	Front      []Tile
	Gemstones  Gemstones
	Minerals   Minerals
	Light      Light
	TwoRays    TwoRays
	Doubled    Doubled
	Polarisers Polarisers
	Cut        Cut
	Solid      Solid
	SolidLit   SolidLit
	Cuts       Cuts
	Crystals   Crystals
	Identify   Identify
	Spectra    Spectra
	Origins    Origins
	Treatments Treatments
	Collection Collection
}

// The two layouts.
var (
	Landscape = of(surface.Landscape)
	Portrait  = of(surface.Portrait)
)

// For is the geometry of layout l.
func For(l surface.Layout) Geometry {
	if l == surface.Portrait {
		return Portrait
	}
	return Landscape
}

func of(l surface.Layout) Geometry {
	g := Geometry{Geometry: atlas.For(l)}
	g.front()
	g.gemstones()
	g.minerals()
	g.light()
	g.twoRays()
	g.doubled()
	g.polarisers()
	g.cut()
	g.solid()
	g.solidLit()
	g.cuts()
	g.crystals()
	g.identify()
	g.spectra()
	g.colours()
	g.origins()
	g.treatments()
	g.collection()
	return g
}

// Tile is a subject's on the front page, with a line under its name.
type Tile struct {
	atlas.Tile
	UnderY int
}

func (g *Geometry) front() {
	const (
		top, apart           = 156, 20
		inside, aside, words = 20, 24, 136 // what is round a drawing
		nameUp, underUp      = 70, 24
		long, short          = 5, 2 // how many tiles stand along each side
		wideTall, tallTall   = 1284, 1824
	)
	boxes := atlas.Grid(rect(atlas.Margin, top, g.Room(), wideTall), long, short, apart)
	if !g.Wide() {
		boxes = atlas.Grid(rect(atlas.Side, top, atlas.SideRoom, tallTall), short, long, apart)
	}
	for _, t := range atlas.Tiles(boxes, inside, words, nameUp) {
		t.Art.Min.X, t.Art.Max.X = t.Box.Min.X+aside, t.Box.Max.X-aside
		g.Front = append(g.Front, Tile{Tile: t, UnderY: t.Box.Max.Y - underUp})
	}
}
