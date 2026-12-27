package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"inkgem/internal/application"
	"inkgem/internal/ui/paint"
)

// lightPainter draws the pages of what a stone does to light.
type lightPainter interface {
	Light(h worded.Head, of application.RayPage) atlas.Drawn
	ThrownBack(h worded.Head, of application.ThrownPage) atlas.Drawn
	ByColour(h worded.Head, of application.ColourPage) atlas.Drawn
	LightStones(h worded.Head, of application.Stones) atlas.Drawn
	TwoRays(h worded.Head, of application.TwoRaysPage) atlas.Drawn
	Doubled(h worded.Head, of application.DoubledPage) atlas.Drawn
	Polarisers(h worded.Head, of application.PolarisersPage) atlas.Drawn
}

func (a *pages) light(p Painter, _ string) atlas.Drawn {
	h := a.desk.Head()
	switch a.desk.Page().Light.View {
	case application.ThrownBack:
		return p.ThrownBack(h, a.desk.TheThrownBack())
	case application.ByColour:
		return p.ByColour(h, a.desk.TheByColour())
	case application.LightStones, application.ColourStones:
		return p.LightStones(h, a.desk.TheLightStones())
	case application.TwoRays:
		return p.TwoRays(h, a.desk.TheTwoRays())
	case application.SeenDouble:
		return p.Doubled(h, a.desk.TheDoubled())
	case application.Polarisers:
		return p.Polarisers(h, a.desk.ThePolarisers())
	case application.TwoStones:
		return p.Held(h, a.desk.TheTwoStones(), a.view.page, paint.PickTwo, paint.TwoButtons...)
	}
	return p.Light(h, a.desk.TheLight())
}

// lightTap answers a tap on one of them.
func (a *pages) lightTap(_ Painter, s atlas.Spot, _ image.Point) {
	a.Leave()
	switch s.Act {
	case paint.SeeLight:
		a.desk.SeeLight(application.LightView(s.At))
	case paint.SendLight:
		a.desk.SendLight(s.At > 0)
	case paint.TurnLight:
		a.desk.TurnLight(s.At)
	case paint.ShiftLight:
		a.desk.ShiftLight(s.At)
	case paint.ResetLight:
		a.desk.ResetLight()
	case paint.CutLight:
		a.desk.CutLight()
	case paint.PickLight:
		a.desk.PickLight(s.At)
	case paint.SplitLight:
		a.desk.SplitLight()
	case paint.LessTwo:
		a.desk.MoveTwo(s.At, -1)
	case paint.MoreTwo:
		a.desk.MoveTwo(s.At, 1)
	case paint.PickTwo:
		a.desk.PickTwo(s.At)
	case paint.SeePlain:
		a.desk.SeePlain(s.At > 0)
	case paint.ResetTwo:
		a.desk.ResetTwo()
	}
}
