package speed

import (
	"slices"

	"remarkablepro-common/ui/atlas"

	"inkgem/internal/application"
	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/treatments"
	"inkgem/internal/ui/paint"
)

// treatmentPages are the pages of the treatments, their photographs read afresh.
func treatmentPages(d *application.Desk) []page {
	stone := func(id string) int {
		return slices.IndexFunc(d.Stones.Stones, func(s gems.Stone) bool { return s.ID == id })
	}
	see := func(v application.TreatmentsView) func() { return func() { d.SeeTreatments(v) } }
	return []page{
		{"treatments-afresh", see(application.WhatHappened), func(p *paint.Painter) atlas.Drawn { return afresh(p).WhatHappened(d.Head(), d.WhatHappenedPage()) }},
		{"treatment-list-afresh", see(application.AllTreatments), func(p *paint.Painter) atlas.Drawn { return afresh(p).Treatments(d.Head(), d.TheTreatments()) }},
		{"treatment-afresh", func() { d.OpenTreatment(treatments.Find(d.Treated.Treatments, "dyeing")) }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Treatment(d.Head(), d.TheKind(), "") }},
		{"treatment-plain-afresh", func() { d.OpenTreatment(treatments.Find(d.Treated.Treatments, "filling")) }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Treatment(d.Head(), d.TheKind(), "") }},
		{"grown-ways-afresh", see(application.AllWays), func(p *paint.Painter) atlas.Drawn { return afresh(p).Ways(d.Head(), d.TheWays()) }},
		{"grown-afresh", func() { d.OpenWay(0) }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Way(d.Head(), d.TheKind(), "") }},
		{"imitations-afresh", func() { d.OpenImitated(stone("diamond")) }, func(p *paint.Painter) atlas.Drawn { return afresh(p).StandIns(d.Head(), d.TheStandIns()) }},
		{"articles-say", see(application.ArticlesSay), func(p *paint.Painter) atlas.Drawn { return p.ArticlesSay(d.Head(), d.WhatArticlesSay(), 0) }},
		{"grown-or-imitated-afresh", see(application.GrownOrImitated), func(p *paint.Painter) atlas.Drawn { return afresh(p).Apart(d.Head(), d.TheApart()) }},
		{"inclusions-afresh", see(application.AllInclusions), func(p *paint.Painter) atlas.Drawn { return afresh(p).Inclusions(d.Head(), d.TheInclusions()) }},
		{"inclusions-more-afresh", see(application.MoreInclusions), func(p *paint.Painter) atlas.Drawn { return afresh(p).MoreInclusions(d.Head(), d.TheInclusions()) }},
		{"inclusion-afresh", func() { d.OpenInclusion(treatments.Find(d.Treated.Inclusions, "fluids")) }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Inclusion(d.Head(), d.TheKind(), "") }},
		{"stone-treated-afresh", func() { d.OpenTreated(stone("ruby")) }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Treated(d.Head(), d.TheTreated()) }},
		{"by-stone-afresh", see(application.ByStone), func(p *paint.Painter) atlas.Drawn {
			return afresh(p).StonesList(d.Head(), d.TheStonesList(), 0, paint.OpenTreated)
		}},
	}
}
