package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"inkgem/internal/application"
	"inkgem/internal/ui/paint"
)

// treatmentsPainter draws the subject's pages.
type treatmentsPainter interface {
	WhatHappened(h worded.Head, of application.HappenedPage) atlas.Drawn
	Treatments(h worded.Head, of []application.KindCard) atlas.Drawn
	Treatment(h worded.Head, of application.KindPage, says string) atlas.Drawn
	Ways(h worded.Head, of application.WaysPage) atlas.Drawn
	Way(h worded.Head, of application.KindPage, says string) atlas.Drawn
	StandIns(h worded.Head, of application.StandInsPage) atlas.Drawn
	ArticlesSay(h worded.Head, of []worded.Group, page int) atlas.Drawn
	Apart(h worded.Head, of application.ApartPage) atlas.Drawn
	Inclusions(h worded.Head, of []application.KindCard) atlas.Drawn
	MoreInclusions(h worded.Head, of []application.KindCard) atlas.Drawn
	Inclusion(h worded.Head, of application.KindPage, says string) atlas.Drawn
	Treated(h worded.Head, of application.TreatedPage) atlas.Drawn
	StonesList(h worded.Head, of application.StonesList, page int, act atlas.Act) atlas.Drawn
}

func (a *pages) treatments(p Painter, says string) atlas.Drawn {
	h := a.desk.Head()
	switch a.desk.Page().Treatments.View {
	case application.AllTreatments:
		return p.Treatments(h, a.desk.TheTreatments())
	case application.OneTreatment:
		return p.Treatment(h, a.desk.TheKind(), says)
	case application.AllWays:
		return p.Ways(h, a.desk.TheWays())
	case application.OneWay:
		return p.Way(h, a.desk.TheKind(), says)
	case application.StandIns:
		return p.StandIns(h, a.desk.TheStandIns())
	case application.ArticlesSay:
		return p.ArticlesSay(h, a.desk.WhatArticlesSay(), a.view.page)
	case application.GrownOrImitated:
		return p.Apart(h, a.desk.TheApart())
	case application.AllInclusions:
		return p.Inclusions(h, a.desk.TheInclusions())
	case application.MoreInclusions:
		return p.MoreInclusions(h, a.desk.TheInclusions())
	case application.OneInclusion:
		return p.Inclusion(h, a.desk.TheKind(), says)
	case application.OneTreated:
		return p.Treated(h, a.desk.TheTreated())
	case application.ImitatedStones:
		return p.StonesList(h, a.desk.TheStonesList(), a.view.page, paint.OpenStandIns)
	case application.ByStone, application.TreatmentStones, application.WayStones, application.InclusionStones:
		return p.StonesList(h, a.desk.TheStonesList(), a.view.page, paint.OpenTreated)
	}
	return p.WhatHappened(h, a.desk.WhatHappenedPage())
}

// treatmentsTap answers a tap on one of them. Each opens at its first page.
func (a *pages) treatmentsTap(_ Painter, s atlas.Spot, _ image.Point) {
	a.Leave()
	switch s.Act {
	case paint.SeeTreatments:
		a.desk.SeeTreatments(application.TreatmentsView(s.At))
	case paint.OpenTreatment:
		a.desk.OpenTreatment(s.At)
	case paint.OpenWay:
		a.desk.OpenWay(s.At)
	case paint.OpenInclusion:
		a.desk.OpenInclusion(s.At)
	case paint.OpenTreated:
		a.desk.OpenTreated(s.At)
	case paint.OpenStandIns:
		a.desk.OpenImitated(s.At)
	case paint.ShowPicture:
		a.desk.ShowPicture(s.At)
	case paint.ItsStones:
		a.desk.ItsStones()
	case paint.ItsOwnPage:
		a.desk.ItsOwnPage()
	}
}
