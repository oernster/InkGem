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
}

func (a *pages) cut(p Painter, _ string) atlas.Drawn {
	if a.desk.Page().Cut.View == application.CutStones {
		return p.CutStones(a.desk.Head(), a.desk.TheCutStones())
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
	}
}
