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
}
