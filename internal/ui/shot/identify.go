package shot

import (
	"inkgem/internal/application"
	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/identify"
	"inkgem/internal/ui/paint"
)

// identifies are the pages of what fits a reader's measurements: the page with nothing set
// that asks for a measurement (FR-075), the two of the approved drawings, a figure being
// typed and one refused, then a list with everything set and one that nothing fits.
func identifies(add adds, p *paint.Painter, d *application.Desk) {
	measures := func(name string) { add(name, p.Measures(d.Head(), d.TheMeasures())) }
	fits := func(name string) { add(name, p.Fits(d.Head(), d.TheFits(), 0)) }
	typed := func(t identify.Test, figure string) {
		d.TypeFigure(application.FigureOf(t, false))
		for _, f := range figure {
			d.TypeKey(string(f), false)
		}
	}
	d.Show(application.Identify)
	d.SeeWhatFits()
	measures("identify-asks")

	typed(identify.Index, "1.580")
	add("identify-typing", p.Entry(d.Head(), d.TheEntry()))
	d.PutTyped()
	typed(identify.Gravity, "2.72")
	d.PutTyped()
	d.SetColour(gems.Green)
	measures("identify")
	d.SeeWhatFits()
	fits("identify-fits")

	d.First()
	typed(identify.Second, "1.586")
	d.PutTyped()
	typed(identify.Birefringence, "0.006")
	d.PutTyped()
	d.SetRays(gems.Two)
	d.SeeWhatFits()
	fits("identify-everything")

	d.First()
	d.ClearMeasured()
	typed(identify.Index, "15.80")
	d.PutTyped()
	add("identify-refused", p.Entry(d.Head(), d.TheEntry()))
	typed(identify.Index, "3.5")
	d.PutTyped()
	d.SeeWhatFits()
	fits("identify-nothing-fits")
	d.First()
	d.ClearMeasured()
}
