package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/keys"

	"inkgem/internal/application"
	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/identify"
	"inkgem/internal/ui/paint"
)

// identifyPainter draws the pages of what fits a reader's measurements.
type identifyPainter interface {
	Measures(h worded.Head, of application.MeasuresPage) atlas.Drawn
	Entry(h worded.Head, of application.EntryPage) atlas.Drawn
	Fits(h worded.Head, of application.FitsPage, page int) atlas.Drawn
}

func (a *pages) identify(p Painter, _ string) atlas.Drawn {
	switch a.desk.Page().Identify.View {
	case application.WhatFits:
		return p.Fits(a.desk.Head(), a.desk.TheFits(), a.view.page)
	case application.TypingFigure:
		return p.Entry(a.desk.Head(), a.desk.TheEntry())
	}
	return p.Measures(a.desk.Head(), a.desk.TheMeasures())
}

// identifyTap answers a tap on one of them. A list then starts at its first page.
func (a *pages) identifyTap(p Painter, s atlas.Spot, _ image.Point) {
	desk := a.desk
	a.view = view{}
	switch s.Act {
	case paint.TypeFigure:
		desk.TypeFigure(application.Figure(s.At))
	case paint.LessFigure:
		desk.MoveFigure(application.Figure(s.At), -1)
	case paint.MoreFigure:
		desk.MoveFigure(application.Figure(s.At), 1)
	case paint.ClearReading:
		desk.ClearReading(identify.Test(s.At))
	case paint.SetRays:
		desk.SetRays(gems.Rays(s.At))
	case paint.SetColour:
		desk.SetColour(gems.Colour(s.At))
	case paint.ClearMeasured:
		desk.ClearMeasured()
	case paint.SeeWhatFits:
		desk.SeeWhatFits()
	case paint.ChangeMeasured, paint.LeaveTyped:
		desk.First()
	case paint.OpenCandidate:
		desk.OpenCandidate(s.At)
	case paint.FigureKey:
		k := p.Geometry().Identify.Pad.Keys()[s.At]
		desk.TypeKey(k.Types, k.Does == keys.Delete)
	case paint.PutTyped:
		desk.PutTyped()
	case paint.WithoutTyped:
		desk.WithoutTyped()
	case paint.TakeBack:
		desk.TakeBack()
	}
}
