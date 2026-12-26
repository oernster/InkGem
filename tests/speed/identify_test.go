package speed

import (
	"remarkablepro-common/ui/atlas"

	"inkgem/internal/application"
	"inkgem/internal/domain/gems"
	"inkgem/internal/ui/paint"
)

// identifyPages are the pages of what fits, with the list at its shortest and longest rows.
func identifyPages(d *application.Desk) []page {
	fits := func(p *paint.Painter) atlas.Drawn { return p.Fits(d.Head(), d.TheFits(), 0) }
	return []page{
		{"measured", func() { d.Show(application.Identify) }, func(p *paint.Painter) atlas.Drawn { return p.Measures(d.Head(), d.TheMeasures()) }},
		{"typed", func() { d.TypeFigure(0) }, func(p *paint.Painter) atlas.Drawn { return p.Entry(d.Head(), d.TheEntry()) }},
		{"fits a colour", func() { d.SetColour(gems.Red); d.SeeWhatFits() }, fits},
		{"fits everything", func() {
			for f := range application.Figures {
				d.MoveFigure(f, 1)
			}
			d.SetRays(gems.Two)
			d.SeeWhatFits()
		}, fits},
	}
}
