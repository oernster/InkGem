package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"inkgem/internal/application"
	"inkgem/internal/ui/paint"
)

// mineralsPainter draws the pages of the minerals; the one of every figure is drawn as a
// gemstone's is.
type mineralsPainter interface {
	Minerals(h worded.Head, of application.MineralsPage, page int) atlas.Drawn
	Mineral(h worded.Head, of application.MineralPage, says string) atlas.Drawn
}

func (a *pages) minerals(p Painter, says string) atlas.Drawn {
	h := a.desk.Head()
	switch a.desk.Page().Minerals.View {
	case application.OneMineral:
		return p.Mineral(h, a.desk.TheMineral(), says)
	case application.MineralFigures:
		return p.Everything(h, a.desk.TheMineralFigures(), a.view.page, paint.MineralSheet)
	}
	return p.Minerals(h, a.desk.TheMinerals(), a.view.page)
}

// mineralsTap answers a tap on one of them. Each opens at its first page.
func (a *pages) mineralsTap(_ Painter, s atlas.Spot, _ image.Point) {
	a.Leave()
	switch s.Act {
	case paint.OpenMineralAt:
		a.desk.SeeMineralAt(s.At)
	case paint.SortMinerals:
		a.desk.SortMinerals()
	case paint.MineralFigures:
		a.desk.SeeMinerals(application.MineralFigures)
	case paint.ItsAtoms:
		a.desk.ItsAtoms()
	case paint.RayInMineral:
		a.desk.RayInMineral()
	case paint.MoreGemstones:
		a.desk.MoreGemstones()
	case paint.BackToMineral:
		a.desk.SeeMinerals(application.OneMineral)
	}
}
