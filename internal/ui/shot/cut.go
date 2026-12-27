package shot

import (
	"inkgem/internal/application"
	"inkgem/internal/ui/paint"
)

// cut are the pages of the cut stones.
func cut(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Cut)
	add("cut", p.Cut(d.Head(), d.TheCut()))
	d.SeeCut(application.EachColour)
	add("cut-each-colour", p.Cut(d.Head(), d.TheCut()))
	d.SeeCut(application.CutStones)
	add("cut-stones", p.CutStones(d.Head(), d.TheCutStones()))
	d.SeeCut(application.AllCuts)
	add("all-cuts", p.Cuts(d.Head(), d.TheCuts()))
	d.SeeCut(application.SolidCut)
	add("cut-solid", p.Solid(d.Head(), d.TheSolid()))
	d.SeeCut(application.SolidLit)
	add("cut-solid-light", p.SolidLit(d.Head(), paint.Worked(d.TheSolidLight())))
	d.SeeSky(application.WhereFrom)
	add("cut-solid-where-from", p.SolidLit(d.Head(), paint.Worked(d.TheSolidLight())))
	d.SeeSky(application.SmallLamps)
}
