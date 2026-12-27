// Package paint draws the atlas's own frames in one layout, each with the places
// on it that answer a tap, so that what is drawn and what answers cannot differ.
// The frames every atlas has are the shared painter's, which this one embeds. It
// places what the application worded; it words nothing itself but its own
// buttons and the labels of its drawings.
package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkgem/internal/ui/layout"
)

// Credits are what About says the atlas ships from others (FR-003).
var Credits = []screens.Credit{
	{Project: "Stones, crystals, limits of light, those of its colours by D. Malacara: Wikipedia", Terms: "CC BY-SA 4.0"},
	{Project: "Photographs: Wikimedia Commons and the Smithsonian", Terms: "Credited under each"},
	{Project: "Dispersion: G. F. Herbert Smith, Gem-Stones, 1919", Terms: "Out of copyright in the USA"},
	{Project: "Crystals: Crystallography Open Database", Terms: "Public domain files"},
	{Project: "Refractive indices: refractiveindex.info. Places: Wikidata. Map: Natural Earth", Terms: "CC0 1.0; the map public domain"},
	{Project: "Spectra: E. T. Wherry, 1915; USGS; Raman Open Database; Zenodo", Terms: "Public domain; the last CC BY 4.0"},
}

// Painter draws frames in one layout's geometry.
type Painter struct {
	*atlas.Painter
	g           layout.Geometry
	fonts       *canvas.Fonts
	photographs *atlas.Photographs // nil before Showing
}

// New is a painter drawing in g with fonts for the app about describes.
func New(g layout.Geometry, fonts *canvas.Fonts, about screens.About) *Painter {
	return &Painter{Painter: atlas.New(g.Geometry, fonts, about, firsts), g: g, fonts: fonts}
}

// Geometry is where everything sits.
func (p *Painter) Geometry() layout.Geometry { return p.g }

// sheet is a frame being drawn.
type sheet struct {
	*atlas.Sheet
	g layout.Geometry
}

func (p *Painter) over(s *atlas.Sheet) *sheet { return &sheet{Sheet: s, g: p.g} }

// head is a page with its icon, its title over the app's name and the word for its
// kind of figure (FR-002).
func (p *Painter) head(of worded.Head) *sheet { return p.over(p.Head(of)) }

// tall and wide are how large a tile's drawing is in the units it is drawn in.
const tall, wide = 440, 600

// about is the sheet drawing about the middle of r, as large as r has room for.
func (s *sheet) about(r image.Rectangle) *sheet {
	on, over := *s.Sheet, r.Dy()-min(r.Dy(), r.Dx()*tall/wide)
	r.Min.Y, r.Max.Y = r.Min.Y+over/2, r.Max.Y-over/2
	on.Canvas = s.Centred(r, tall)
	return &sheet{Sheet: &on, g: s.g}
}
