package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"inkgem/internal/application"
	"inkgem/internal/ui/paint"
)

// spectraPainter draws the subject's pages.
type spectraPainter interface {
	Spectra(h worded.Head, of application.SpectraPage) atlas.Drawn
	Bands(h worded.Head, of application.BandsPage, page int) atlas.Drawn
	Row(h worded.Head, of application.RowPage, says string) atlas.Drawn
	Held(h worded.Head, of application.HeldPage, page int, open atlas.Act, own ...atlas.Button) atlas.Drawn
	Why(h worded.Head, of application.WhyPage, says string) atlas.Drawn
	Raman(h worded.Head, of application.RamanPage, says string) atlas.Drawn
	Reflected(h worded.Head, of application.ReflectedPage, says string) atlas.Drawn
	Turned(h worded.Head, of application.TurnedPage, page int) atlas.Drawn
	Colours(h worded.Head, of application.ColoursPage, says string) atlas.Drawn
}

func (a *pages) spectra(p Painter, says string) atlas.Drawn {
	desk, h, page := a.desk, a.desk.Head(), a.view.page
	switch desk.Page().Spectra.View {
	case application.AllBands, application.RowBeside:
		return p.Bands(h, desk.TheBands(), page)
	case application.OneRow:
		return p.Row(h, desk.TheRow(), says)
	case application.WhyStones:
		return p.Held(h, desk.TheWhyStones(), page, paint.OpenWhy, paint.WhyButtons...)
	case application.ByElement:
		return p.Held(h, desk.TheElement(), page, paint.OpenWhy, paint.ElementButtons...)
	case application.OneWhy:
		return p.Why(h, desk.TheWhy(), says)
	case application.RamanMinerals:
		return p.Held(h, desk.TheRamanMinerals(), page, paint.OpenRaman, paint.SpectraButtons...)
	case application.OneRaman:
		return p.Raman(h, desk.TheRaman(), says)
	case application.ReflectedMinerals:
		return p.Held(h, desk.TheReflectedMinerals(), page, paint.OpenReflected, paint.SpectraButtons...)
	case application.OneReflected:
		return p.Reflected(h, desk.TheReflected(), says)
	case application.TurnedStones:
		if of := desk.TheTurned(); of.Order != application.NoChange {
			return p.Turned(h, of, page)
		}
		return p.Held(h, desk.TheUnturned(), page, paint.OpenGemstone, paint.TurnedButtons(application.NoChange)...)
	case application.OneTurned:
		return p.Colours(h, desk.TheColours(), says)
	}
	return p.Spectra(h, desk.TheSpectra())
}

// spectraTap answers a tap on one of them. Each opens at its first page or at that of what was
// last looked at.
func (a *pages) spectraTap(_ Painter, s atlas.Spot, _ image.Point) {
	desk := a.desk
	a.Leave()
	switch s.Act {
	case paint.SeeSpectra:
		desk.SeeSpectra(application.SpectraView(s.At))
	case paint.SortBands:
		desk.SortBands(application.BandOrder(s.At))
	case paint.OpenRow:
		desk.OpenRow(s.At)
	case paint.OpenWhy:
		desk.OpenWhy(s.At)
	case paint.OpenRaman:
		desk.OpenRaman(s.At)
	case paint.OpenReflected:
		desk.OpenReflected(s.At)
	case paint.WhyThisStone:
		desk.WhyThisStone()
	case paint.ItsBands:
		desk.ItsBands()
	case paint.ElementAt:
		desk.ElementAt(s.At)
	case paint.ElementOf:
		desk.ElementOf()
	case paint.AnotherRecord:
		desk.AnotherRecord()
	case paint.SeePeaks:
		desk.SeePeaks()
	case paint.SeePastRed:
		desk.SeePastRed(s.At == 1)
	case paint.SortTurned:
		desk.SortTurned(application.TurnOrder(s.At))
	case paint.OpenTurned:
		desk.OpenTurned(s.At)
	case paint.ToTheStone:
		desk.ToTheStone()
	case paint.TwoRaysOf:
		desk.TwoRaysOf(s.At)
	}
}
