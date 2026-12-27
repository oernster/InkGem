package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"inkgem/internal/application"
	"inkgem/internal/domain/gems"
	"inkgem/internal/ui/paint"
)

// gemstonesPainter draws the pages of the gemstones.
type gemstonesPainter interface {
	Families(h worded.Head, of application.FamiliesPage, page int) atlas.Drawn
	Gemstone(h worded.Head, of application.GemstonePage, says string) atlas.Drawn
	Beside(h worded.Head, of application.BesidePage) atlas.Drawn
	Ranked(h worded.Head, of application.RankedPage, page int) atlas.Drawn
	Everything(h worded.Head, of application.SheetPage, page int, own paint.SheetActs) atlas.Drawn
}

func (a *pages) gemstones(p Painter, says string) atlas.Drawn {
	h := a.desk.Head()
	switch a.desk.Page().Gemstones.View {
	case application.OneGemstone:
		return p.Gemstone(h, a.desk.TheGemstone(), says)
	case application.GemstoneFigures:
		return p.Everything(h, a.desk.TheGemstoneFigures(), a.view.page, paint.GemstoneSheet)
	case application.SideBySide, application.WhichChanges, application.WhichGoes:
		return p.Beside(h, a.desk.TheBeside())
	case application.RankedGemstones:
		return p.Ranked(h, a.desk.TheRanked(), a.view.page)
	}
	return p.Families(h, a.desk.TheFamilies(), a.view.page)
}

// gemstonesTap answers a tap on one of them. Each opens at its first page.
func (a *pages) gemstonesTap(_ Painter, s atlas.Spot, _ image.Point) {
	a.Leave()
	switch s.Act {
	case paint.OpenGemstone:
		a.desk.OpenStone(s.At)
	case paint.PickGemstone:
		a.desk.Pick(s.At)
	case paint.AllFigures:
		a.desk.SeeGemstones(application.GemstoneFigures)
	case paint.ItsMineral:
		a.desk.ItsMineral()
	case paint.ItsLight:
		a.desk.ItsLight()
	case paint.Compare:
		a.desk.BesideOthers()
	case paint.SeeRanking:
		a.desk.SeeGemstones(application.RankedGemstones)
	case paint.RankBy:
		a.desk.RankBy(gems.Field(s.At))
	case paint.TurnRanking:
		a.desk.TurnRanking()
	case paint.TapBeside:
		a.desk.TapBeside(s.At)
	case paint.AddBeside:
		a.desk.AddBeside()
	case paint.ChangeOne:
		a.desk.SeeGemstones(application.WhichChanges)
	case paint.TakeOneAway:
		a.desk.SeeGemstones(application.WhichGoes)
	case paint.BackToBeside:
		a.desk.SeeGemstones(application.SideBySide)
	case paint.FollowLink:
		a.desk.Follow(application.StoneLink(s.At))
	case paint.BackToGemstone:
		a.desk.SeeGemstones(application.OneGemstone)
	}
}
