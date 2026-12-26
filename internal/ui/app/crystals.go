package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"inkgem/internal/application"
	"inkgem/internal/ui/paint"
)

// crystalsPainter draws the pages of the crystals.
type crystalsPainter interface {
	Systems(h worded.Head, title string, of []application.SystemCard) atlas.Drawn
	Lattices(h worded.Head, of application.LatticesPage) atlas.Drawn
	Structures(h worded.Head, of application.StructuresPage, page int) atlas.Drawn
	Crystal(h worded.Head, of application.CrystalPage, says string) atlas.Drawn
}

func (a *pages) crystals(p Painter, says string) atlas.Drawn {
	desk := a.desk
	switch desk.Page().Crystals.View {
	case application.FourteenLattices:
		return p.Lattices(desk.Head(), desk.TheLattices())
	case application.AllStructures:
		return p.Structures(desk.Head(), desk.TheStructures(), a.view.page)
	case application.OneStructure, application.OneCell:
		return p.Crystal(desk.Head(), desk.TheCrystal(), says)
	}
	title, all := desk.TheSystems()
	return p.Systems(desk.Head(), title, all)
}

// crystalsTap answers a tap on one of them.
func (a *pages) crystalsTap(_ Painter, s atlas.Spot, _ image.Point) {
	desk := a.desk
	a.view = view{}
	switch s.Act {
	case paint.OpenSystems:
		desk.TheSevenSystems()
	case paint.OpenLattices:
		desk.TheFourteenLattices()
	case paint.OpenStructures:
		desk.EveryStructure()
	case paint.OpenStructure:
		desk.OpenStructure(s.At)
	case paint.SeeFrom:
		desk.SeeFromCorner(s.At == 1)
	case paint.AnotherSize:
		desk.AnotherSize()
	case paint.OpenMineral:
		desk.OpenMineral()
	}
}
