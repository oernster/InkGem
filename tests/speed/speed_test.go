// Package speed times the pages; it holds no checks (TESTING.md says how to run
// it on the tablet).
package speed

import (
	"fmt"
	"image"
	"log"
	"testing"

	"remarkablepro-common/infrastructure/qtfb"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkgem/internal/application"
	"inkgem/internal/infrastructure/packed"
	"inkgem/internal/ui/layout"
	"inkgem/internal/ui/paint"
	"inkgem/testkit"
)

// page is one screen: how it is come to and how it is drawn.
type page struct {
	name string
	to   func()
	draw func(*paint.Painter) atlas.Drawn
}

// NFR-SPEED-001: from a tap to the frame handed to AppLoad.
func BenchmarkPages(b *testing.B) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		b.Fatal(err)
	}
	d := application.Open(testkit.Sources(), shots.Nowhere[application.Page]{}, &shots.Notebooks{}, new(testkit.Stones).Cabinet(), log.Default())
	pages := []page{
		{"front", func() {}, func(p *paint.Painter) atlas.Drawn { return p.Front(d.TheFront()) }},
		{"light", func() { d.Show(application.Light) }, func(p *paint.Painter) atlas.Drawn { return p.Light(d.Head(), d.TheLight()) }},
		{"thrown back", func() { d.SeeLight(application.ThrownBack) }, func(p *paint.Painter) atlas.Drawn { return p.ThrownBack(d.Head(), d.TheThrownBack()) }},
		{"by colour", func() { d.SeeLight(application.ByColour) }, func(p *paint.Painter) atlas.Drawn { return p.ByColour(d.Head(), d.TheByColour()) }},
		{"light's stones", func() { d.SeeLight(application.ColourStones) }, func(p *paint.Painter) atlas.Drawn { return p.LightStones(d.Head(), d.TheLightStones()) }},
		{"cut", func() { d.Show(application.Cut) }, func(p *paint.Painter) atlas.Drawn { return p.Cut(d.Head(), d.TheCut()) }},
		{"each colour", func() { d.SeeCut(application.EachColour) }, func(p *paint.Painter) atlas.Drawn { return p.Cut(d.Head(), d.TheCut()) }},
	}
	pages = append(append(append(pages, crystalPages(d)...), gemPages(d)...), identifyPages(d)...)
	pages = append(append(append(append(pages, minePages(d)...), spectraPages(d)...), originPages(d)...), treatmentPages(d)...)
	size := image.Pt(layout.Portrait.Width, layout.Portrait.Height)
	surface := make([]byte, qtfb.Bytes(size))
	for _, page := range pages {
		page.to()
		for turn, g := range map[qtfb.Turn]layout.Geometry{qtfb.TurnNone: layout.Portrait, qtfb.TurnLeft: layout.Landscape} {
			p := paint.New(g, fonts, screens.About{}).Showing(pictures)
			b.Run(fmt.Sprintf("%s/%s", page.name, g.Layout), func(b *testing.B) {
				for b.Loop() {
					if err := qtfb.Pack(surface, page.draw(p).Frame, size, turn); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}

// pictures are the real photographs.
var pictures = atlas.Pictures{Read: packed.Picture, Log: log.Default()}
