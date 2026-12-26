package speed

import (
	"remarkablepro-common/ui/atlas"

	"inkgem/internal/application"
	"inkgem/internal/ui/paint"
)

// gemPages are the pages of the gemstones and of the minerals over the real photographs.
func gemPages(d *application.Desk) []page {
	families := func(p *paint.Painter) atlas.Drawn { return p.Families(d.Head(), d.TheFamilies(), 1) }
	return []page{
		{"families", func() { d.Show(application.Gemstones) }, families},
		{"families-afresh", func() { d.Show(application.Gemstones) }, func(p *paint.Painter) atlas.Drawn { return families(afresh(p)) }},
		{"gemstone", func() { d.OpenGemstone("emerald") }, func(p *paint.Painter) atlas.Drawn { return p.Gemstone(d.Head(), d.TheGemstone(), "") }},
		{"gemstone-afresh", func() { d.OpenGemstone("emerald") }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Gemstone(d.Head(), d.TheGemstone(), "") }},
		{"gemstone-figures", func() { d.SeeGemstones(application.GemstoneFigures) }, func(p *paint.Painter) atlas.Drawn {
			return p.Everything(d.Head(), d.TheGemstoneFigures(), 0, paint.GemstoneSheet)
		}},
		{"side-by-side-afresh", func() { d.SeeGemstones(application.SideBySide) }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Beside(d.Head(), d.TheBeside()) }},
		{"ranked", func() { d.SeeGemstones(application.RankedGemstones) }, func(p *paint.Painter) atlas.Drawn { return p.Ranked(d.Head(), d.TheRanked(), 0) }},
		{"minerals", func() { d.Show(application.Minerals) }, func(p *paint.Painter) atlas.Drawn { return p.Minerals(d.Head(), d.TheMinerals(), 0) }},
		{"mineral-afresh", func() { d.SeeMineral("almandine") }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Mineral(d.Head(), d.TheMineral(), "") }},
		{"front-afresh", func() {}, func(p *paint.Painter) atlas.Drawn { return afresh(p).Front(d.TheFront()) }},
	}
}

// afresh is p with no photograph read yet, as it is the first time a page is shown.
func afresh(p *paint.Painter) *paint.Painter { return p.Showing(pictures) }
