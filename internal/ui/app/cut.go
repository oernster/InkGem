package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"inkgem/internal/application"
	"inkgem/internal/ui/paint"
)

// cutPainter draws the pages of the cut stones.
type cutPainter interface {
	Cut(h worded.Head, of application.CutPage) atlas.Drawn
	CutStones(h worded.Head, of application.Stones) atlas.Drawn
	Solid(h worded.Head, of application.SolidPage) atlas.Drawn
	SolidLit(h worded.Head, of application.SolidLightPage) atlas.Drawn
	Cuts(h worded.Head, of application.CutsPage) atlas.Drawn
}

func (a *pages) cut(p Painter, _ string) atlas.Drawn {
	switch a.desk.Page().Cut.View {
	case application.CutStones:
		return p.CutStones(a.desk.Head(), a.desk.TheCutStones())
	case application.SolidCut:
		return p.Solid(a.desk.Head(), a.desk.TheSolid())
	case application.SolidLit:
		return p.SolidLit(a.desk.Head(), paint.Worked(a.desk.TheSolidLight()))
	case application.AllCuts:
		return p.Cuts(a.desk.Head(), a.desk.TheCuts())
	}
	return p.Cut(a.desk.Head(), a.desk.TheCut())
}

// cutTap answers a tap on one of them.
func (a *pages) cutTap(_ Painter, s atlas.Spot, _ image.Point) {
	switch s.Act {
	case paint.SeeCut:
		a.desk.SeeCut(application.CutView(s.At))
	case paint.LessCut:
		a.desk.MoveCut(s.At, -1)
	case paint.MoreCut:
		a.desk.MoveCut(s.At, 1)
	case paint.ResetCut:
		a.desk.ResetCut()
	case paint.RayOfCut:
		a.desk.RayOfCut()
	case paint.PickCut:
		a.desk.PickCut(s.At)
	case paint.LessSolid:
		a.desk.MoveSolid(s.At, -1)
	case paint.MoreSolid:
		a.desk.MoveSolid(s.At, 1)
	case paint.ResetSolid:
		a.desk.ResetSolid()
	case paint.SeeSky:
		a.desk.SeeSky(application.SkyView(s.At))
	case paint.PickSolid:
		a.desk.PickSolid(s.At)
	}
}
