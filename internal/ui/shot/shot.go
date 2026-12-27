// Package shot draws the atlas's screens as the tablet shows them, one of each
// in both layouts. They are the pictures in the README and on the project
// site, written by cmd/screenshot; they are also how a change to a screen is
// looked at.
package shot

import (
	"remarkablepro-common/application/logging"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkgem/internal/application"
	"inkgem/internal/ui/layout"
	"inkgem/internal/ui/paint"
)

// adds takes a screen by its name.
type adds func(name string, of atlas.Drawn)

// Draw draws the screens over from with the photographs of pictures.
func Draw(from application.Sources, pictures atlas.Pictures, about screens.About, log logging.Logger) ([]shots.Shot, error) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		return nil, err
	}
	var out []shots.Shot
	for _, g := range []layout.Geometry{layout.Landscape, layout.Portrait} {
		own := &stones{}
		p := paint.New(g, fonts, about).Showing(pictures)
		d := application.Open(from, shots.Nowhere[application.Page]{}, &shots.Notebooks{}, application.Cabinet{Stones: own, Copier: own}, log)
		add := func(name string, of atlas.Drawn) {
			out = append(out, shots.Of("inkgem", name, g.Layout, of.Frame))
		}
		add("front", p.Front(d.TheFront()))
		for _, draw := range []func(adds, *paint.Painter, *application.Desk){gemstones, minerals, light, lightTwo, cut, crystals, identifies, spectra, origins, treatmentPages} {
			draw(add, p, d)
		}
		mine(add, p, d, own)
	}
	return out, nil
}
