package app

import (
	"slices"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"inkgem/internal/application"
	"inkgem/internal/domain/treatments"
	"inkgem/internal/ui/paint"
	"inkgem/testkit"
)

func (p drawn) WhatHappened(h worded.Head, of application.HappenedPage) atlas.Drawn {
	return p.Said(p.Painter.WhatHappened(h, of), "what happened")
}

func (p drawn) Treatments(h worded.Head, of []application.KindCard) atlas.Drawn {
	return p.Said(p.Painter.Treatments(h, of), "treatments: %d", len(of))
}

func (p drawn) Treatment(h worded.Head, of application.KindPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Treatment(h, of, says), "treatment: %s", of.Name)
}

func (p drawn) Ways(h worded.Head, of application.WaysPage) atlas.Drawn {
	return p.Said(p.Painter.Ways(h, of), "ways: %d", len(of.Ways))
}

func (p drawn) Way(h worded.Head, of application.KindPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Way(h, of, says), "way: %s, photograph %d", of.Name, of.Shots[0].At)
}

func (p drawn) StandIns(h worded.Head, of application.StandInsPage) atlas.Drawn {
	return p.Said(p.Painter.StandIns(h, of), "stand-ins: %s", of.Of.Name)
}

func (p drawn) ArticlesSay(h worded.Head, of []worded.Group, page int) atlas.Drawn {
	return p.Said(p.Painter.ArticlesSay(h, of, page), "the articles: %s, page %d", h.Title, page)
}

func (p drawn) Apart(h worded.Head, of application.ApartPage) atlas.Drawn {
	return p.Said(p.Painter.Apart(h, of), "grown or imitated")
}

func (p drawn) Inclusions(h worded.Head, of []application.KindCard) atlas.Drawn {
	return p.Said(p.Painter.Inclusions(h, of), "inclusions: %d", len(of))
}

func (p drawn) MoreInclusions(h worded.Head, of []application.KindCard) atlas.Drawn {
	return p.Said(p.Painter.MoreInclusions(h, of), "more inclusions: %d", len(of))
}

func (p drawn) Inclusion(h worded.Head, of application.KindPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Inclusion(h, of, says), "inclusion: %s", of.Name)
}

func (p drawn) Treated(h worded.Head, of application.TreatedPage) atlas.Drawn {
	return p.Said(p.Painter.Treated(h, of), "known: %s", of.Name)
}

func (p drawn) StonesList(h worded.Head, of application.StonesList, page int, act atlas.Act) atlas.Drawn {
	return p.Said(p.Painter.StonesList(h, of, page, act), "stones: %s, page %d", h.Title, page)
}

// kindPlace is the place of a kind among some of the atlas's.
func kindPlace(of func(*treatments.Atlas) []treatments.Kind, id string) int {
	return treatments.Find(of(testkit.Sources().Treated), id)
}

// FR-082, FR-001: the subject opens from its tile; a treatment leads to its stones, a stone
// to its own page; the ways back lead there.
func TestTheTreatmentsLeadToTheStones(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Treatments)
	r.Sees("what happened")
	r.Does(paint.SeeTreatments, int(application.AllTreatments))
	r.Sees("treatments: 12")
	r.Does(paint.OpenTreatment, kindPlace(func(a *treatments.Atlas) []treatments.Kind { return a.Treatments }, "dyeing"))
	r.Sees("treatment: Dyeing")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("treatment: Dyeing")
	r.Does(paint.OpenTreated, stoneAt("agate"))
	r.Sees("known: Agate")
	r.Does(atlas.Move, 1)
	r.Sees("known: Alexandrite")
	r.Does(atlas.Move, -1)
	r.Sees("known: Agate")
	r.Does(paint.ItsOwnPage, 0)
	r.Sees("gemstone: Agate")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
	r.Does(atlas.Open, slices.Index(application.Subjects, application.Treatments))
	r.Sees("what happened")
	r.Does(paint.SeeTreatments, int(application.ByStone))
	r.Sees("stones: By stone, page 0")
	r.Does(atlas.Turn, 1)
	r.Sees("stones: By stone, page 1")
}

// FR-082: a treatment said of more stones than its page has room for leads to all of them
// and they lead back to it.
func TestAllTheStonesOfATreatment(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Treatments)
	r.Sees("what happened")
	r.Does(paint.SeeTreatments, int(application.AllTreatments))
	r.Sees("treatments: 12")
	r.Does(paint.OpenTreatment, kindPlace(func(a *treatments.Atlas) []treatments.Kind { return a.Treatments }, "heating"))
	r.Sees("treatment: Heating")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("treatment: Heating")
	r.Does(paint.ItsStones, 0)
	r.Sees("stones: Heating, page ")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("treatment: Heating")
}

// FR-105, FR-106: a way shows its photographs in turn; what stands in for a stone leads to
// what the articles say and to the other stones.
func TestGrownAndImitated(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Treatments)
	r.Sees("what happened")
	r.Does(paint.SeeTreatments, int(application.AllWays))
	r.Sees("ways: 7")
	r.Does(paint.OpenWay, kindPlace(func(a *treatments.Atlas) []treatments.Kind { return a.Ways }, "flame"))
	r.Sees("way: Flame fusion, photograph 0")
	r.Does(paint.ShowPicture, 1)
	r.Sees("way: Flame fusion, photograph 1")
	r.Does(paint.SeeTreatments, int(application.AllWays))
	r.Sees("ways: 7")
	r.Does(paint.SeeTreatments, int(application.GrownOrImitated))
	r.Sees("grown or imitated")
	r.Does(paint.SeeTreatments, int(application.StandIns))
	r.Sees("stand-ins: Diamond")
	r.Does(paint.SeeTreatments, int(application.ArticlesSay))
	r.Sees("the articles: What stands in for diamond, page 0")
	r.Does(paint.SeeTreatments, int(application.StandIns))
	r.Sees("stand-ins: Diamond")
	r.Does(paint.SeeTreatments, int(application.ImitatedStones))
	r.Sees("stones: Imitated stones")
	r.Does(paint.OpenStandIns, stoneAt("ruby"))
	r.Sees("stand-ins: Ruby")
}

// FR-107: the two lists of inclusions lead to one another and to each kind.
func TestTheInclusionsOpen(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Treatments)
	r.Sees("what happened")
	r.Does(paint.SeeTreatments, int(application.AllInclusions))
	r.Sees("inclusions: 12")
	r.Does(atlas.Move, 1)
	r.Sees("more inclusions: 7")
	r.Does(paint.OpenInclusion, kindPlace(func(a *treatments.Atlas) []treatments.Kind { return a.Inclusions }, "silk"))
	r.Sees("inclusion: Silk")
	r.Does(paint.OpenTreated, stoneAt("ruby"))
	r.Sees("known: Ruby")
}
