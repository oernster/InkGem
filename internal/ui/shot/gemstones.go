package shot

import (
	"inkgem/internal/application"
	"inkgem/internal/ui/paint"
)

// gemstones are the pages of the gemstones: the five of the approved drawings and one with
// no photograph.
func gemstones(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Gemstones)
	add("gemstones", p.Families(d.Head(), d.TheFamilies(), 0))
	d.OpenGemstone("emerald")
	add("gemstone", p.Gemstone(d.Head(), d.TheGemstone(), ""))
	d.SeeGemstones(application.GemstoneFigures)
	add("gemstone-figures", p.Everything(d.Head(), d.TheGemstoneFigures(), 0, paint.GemstoneSheet))
	d.SeeGemstones(application.SideBySide)
	add("side-by-side", p.Beside(d.Head(), d.TheBeside()))
	d.SeeGemstones(application.RankedGemstones)
	add("ranked", p.Ranked(d.Head(), d.TheRanked(), 0))
	d.OpenGemstone("taaffeite")
	add("gemstone-drawn", p.Gemstone(d.Head(), d.TheGemstone(), ""))
}
