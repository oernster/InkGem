package speed

import (
	"slices"

	"remarkablepro-common/ui/atlas"

	"inkgem/internal/application"
	"inkgem/internal/domain/gems"
	"inkgem/internal/ui/paint"
)

// spectraPages are the pages of the spectra, with the longest of its lists and the curve of the
// most places.
func spectraPages(d *application.Desk) []page {
	named := func(id string) int {
		return slices.IndexFunc(d.Stones.Stones, func(s gems.Stone) bool { return s.ID == id })
	}
	see := func(v application.SpectraView) func() { return func() { d.SeeSpectra(v) } }
	most := 0
	for i, r := range d.Spectra.Records {
		if len(r.Line.At) > len(d.Spectra.Records[most].Line.At) {
			most = i
		}
	}
	reflected := func(p *paint.Painter) atlas.Drawn { return p.Reflected(d.Head(), d.TheReflected(), "") }
	return []page{
		{"spectra", func() { d.Show(application.Spectra) }, func(p *paint.Painter) atlas.Drawn { return p.Spectra(d.Head(), d.TheSpectra()) }},
		{"bands", func() { d.SeeSpectra(application.AllBands); d.SortBands(application.ByItsColour) }, func(p *paint.Painter) atlas.Drawn { return p.Bands(d.Head(), d.TheBands(), 0) }},
		{"absorption", func() { d.OpenRow(0) }, func(p *paint.Painter) atlas.Drawn { return p.Row(d.Head(), d.TheRow(), "") }},
		{"why stones", see(application.WhyStones), func(p *paint.Painter) atlas.Drawn {
			return p.Held(d.Head(), d.TheWhyStones(), 0, paint.OpenWhy, paint.WhyButtons...)
		}},
		{"elements", see(application.ByElement), func(p *paint.Painter) atlas.Drawn {
			return p.Held(d.Head(), d.TheElement(), 0, paint.OpenWhy, paint.ElementButtons...)
		}},
		{"why colour", func() { d.OpenWhy(named("alexandrite")) }, func(p *paint.Painter) atlas.Drawn { return p.Why(d.Head(), d.TheWhy(), "") }},
		{"raman minerals", see(application.RamanMinerals), func(p *paint.Painter) atlas.Drawn {
			return p.Held(d.Head(), d.TheRamanMinerals(), 0, paint.OpenRaman, paint.SpectraButtons...)
		}},
		{"spectrum", func() {
			d.OpenRaman(named(d.Spectra.Records[most].Stone))
			for d.Page().Spectra.Record != d.Spectra.Records[most].Key {
				d.AnotherRecord()
			}
		}, func(p *paint.Painter) atlas.Drawn { return p.Raman(d.Head(), d.TheRaman(), "") }},
		{"reflected minerals", see(application.ReflectedMinerals), func(p *paint.Painter) atlas.Drawn {
			return p.Held(d.Head(), d.TheReflectedMinerals(), 0, paint.OpenReflected, paint.SpectraButtons...)
		}},
		{"reflected", func() { d.OpenReflected(named("malachite")) }, reflected},
		{"colours", func() { d.OpenTurned(named("iolite")) }, func(p *paint.Painter) atlas.Drawn { return p.Colours(d.Head(), d.TheColours(), "") }},
		{"colours list", see(application.TurnedStones), func(p *paint.Painter) atlas.Drawn { return p.Turned(d.Head(), d.TheTurned(), 0) }},
		{"reflected past red", func() { d.SeePastRed(true) }, reflected},
	}
}
