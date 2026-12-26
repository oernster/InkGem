package shot

import (
	"inkgem/internal/application"
	"inkgem/internal/ui/paint"
)

// minerals are the pages of the minerals: the two of the approved drawings and everything
// held of one.
func minerals(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Minerals)
	add("minerals", p.Minerals(d.Head(), d.TheMinerals(), 0))
	d.SeeMineral("corundum")
	add("mineral", p.Mineral(d.Head(), d.TheMineral(), ""))
	d.SeeMinerals(application.MineralFigures)
	add("mineral-figures", p.Everything(d.Head(), d.TheMineralFigures(), 0, paint.MineralSheet))
}
