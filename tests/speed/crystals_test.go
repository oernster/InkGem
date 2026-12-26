package speed

import (
	"remarkablepro-common/ui/atlas"

	"inkgem/internal/application"
	"inkgem/internal/ui/paint"
)

// crystalPages are the pages of the crystals with the structures of the most atoms.
func crystalPages(d *application.Desk) []page {
	one := func(p *paint.Painter) atlas.Drawn { return p.Crystal(d.Head(), d.TheCrystal(), "") }
	structures := func(at int) func(*paint.Painter) atlas.Drawn {
		return func(p *paint.Painter) atlas.Drawn { return p.Structures(d.Head(), d.TheStructures(), at) }
	}
	return []page{
		{"systems", func() { d.Show(application.Crystals) }, func(p *paint.Painter) atlas.Drawn {
			title, all := d.TheSystems()
			return p.Systems(d.Head(), title, all)
		}},
		{"lattices", d.TheFourteenLattices, func(p *paint.Painter) atlas.Drawn { return p.Lattices(d.Head(), d.TheLattices()) }},
		{"structures", d.EveryStructure, structures(0)},
		{"structures-second", d.EveryStructure, structures(1)},
		{"structures-third", d.EveryStructure, structures(2)},
		{"grossular", func() { d.OpenCrystalOf("Grossular", "") }, one},
		{"almandine", func() { d.OpenCrystalOf("Almandine", "") }, one},
		{"elbaite", func() { d.OpenCrystalOf("Elbaite", "") }, one},
		{"dravite-corner", func() { d.OpenCrystalOf("Dravite", ""); d.SeeFromCorner(true) }, one},
		{"no-structure", func() { d.OpenCrystalOf("Turquoise", "Triclinic") }, one},
	}
}
