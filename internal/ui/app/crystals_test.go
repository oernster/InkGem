package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"inkgem/internal/application"
	"inkgem/internal/ui/paint"
)

func (p drawn) Systems(h worded.Head, title string, of []application.SystemCard) atlas.Drawn {
	return p.Said(p.Painter.Systems(h, title, of), "systems %d", len(of))
}

func (p drawn) Lattices(h worded.Head, of application.LatticesPage) atlas.Drawn {
	return p.Said(p.Painter.Lattices(h, of), "lattices %d", len(of.Of))
}

func (p drawn) Structures(h worded.Head, of application.StructuresPage, page int) atlas.Drawn {
	return p.Said(p.Painter.Structures(h, of, page), "structures, page %d, chosen %d", page, of.Chosen)
}

func (p drawn) Crystal(h worded.Head, of application.CrystalPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Crystal(h, of, says), "crystal %s, %s: %s", of.Name, of.Seen, says)
}

// FR-001, FR-008, FR-060, FR-061: the subject opens on the seven systems, turns with the
// tablet, leads to the lattices and back to the front page.
func TestTheCrystalsOpen(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Crystals)
	r.Sees("systems 7")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("systems 7")
	r.Does(paint.OpenLattices, 0)
	r.Sees("lattices 14")
	r.Does(paint.OpenSystems, 0)
	r.Sees("systems 7")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-062: a structure opens from its card on any page of the list; it is seen from either
// side, one cell or several, with the next beside it; List goes back to its page.
func TestAStructureOpens(t *testing.T) {
	t.Parallel()
	const second, fluorite = 1, 5
	r := opened(t, application.Crystals)
	r.Sees("systems 7")
	r.Does(paint.OpenStructures, 0)
	r.Sees("structures, page 0")
	r.Does(atlas.Turn, second)
	r.Sees("structures, page 1")
	r.Does(atlas.Turn, second+1)
	r.Sees("structures, page 2")
	r.Does(atlas.Turn, 0) // after the last comes the first
	r.Sees("structures, page 0")
	r.Does(paint.OpenStructure, fluorite-1)
	r.Sees("crystal Beryl, seen from above, four cells")
	r.Does(paint.SeeFrom, 1)
	r.Sees("crystal Beryl, seen from a corner, four cells")
	r.Does(paint.AnotherSize, 0)
	r.Sees("crystal Beryl, seen from a corner, one cell")
	r.Does(paint.SeeFrom, 0)
	r.Sees("crystal Beryl, seen from above, one cell")
	r.Does(atlas.Move, 1)
	r.Sees("crystal Fluorite, seen from above, one cell")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("structures, page -1, chosen 5")
}
