package shot

import (
	"inkgem/internal/application"
	"inkgem/internal/ui/paint"
)

// crystals are the pages of the crystals: the four of the approved drawings, a structure
// from a corner with a long key and a mineral of which no structure is held.
func crystals(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Crystals)
	title, all := d.TheSystems()
	add("crystals", p.Systems(d.Head(), title, all))
	d.TheFourteenLattices()
	add("lattices", p.Lattices(d.Head(), d.TheLattices()))
	d.EveryStructure()
	add("structures", p.Structures(d.Head(), d.TheStructures(), 0))
	d.OpenCrystalOf("Beryl", "")
	add("structure", p.Crystal(d.Head(), d.TheCrystal(), ""))
	d.OpenCrystalOf("Elbaite", "")
	d.SeeFromCorner(true)
	add("structure-corner", p.Crystal(d.Head(), d.TheCrystal(), ""))
	d.SeeFromCorner(false)
	d.OpenCrystalOf("Turquoise", "Triclinic")
	add("structure-none", p.Crystal(d.Head(), d.TheCrystal(), ""))
}
