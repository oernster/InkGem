package shot

import (
	"slices"

	"inkgem/internal/application"
	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/treatments"
	"inkgem/internal/ui/paint"
)

// treatmentPages are the subject's pages, those of the approved drawings.
func treatmentPages(add adds, p *paint.Painter, d *application.Desk) {
	stone := func(id string) int {
		return slices.IndexFunc(d.Stones.Stones, func(s gems.Stone) bool { return s.ID == id })
	}
	d.Show(application.Treatments)
	add("treatments", p.WhatHappened(d.Head(), d.WhatHappenedPage()))
	d.SeeTreatments(application.AllTreatments)
	add("treatment-list", p.Treatments(d.Head(), d.TheTreatments()))
	d.OpenTreatment(treatments.Find(d.Treated.Treatments, "dyeing"))
	add("treatment", p.Treatment(d.Head(), d.TheKind(), ""))
	d.OpenTreatment(treatments.Find(d.Treated.Treatments, "filling"))
	add("treatment-plain", p.Treatment(d.Head(), d.TheKind(), ""))
	d.SeeTreatments(application.AllWays)
	add("grown-ways", p.Ways(d.Head(), d.TheWays()))
	d.OpenWay(treatments.Find(d.Treated.Ways, "flame"))
	add("grown", p.Way(d.Head(), d.TheKind(), ""))
	d.OpenImitated(stone("diamond"))
	add("imitations", p.StandIns(d.Head(), d.TheStandIns()))
	d.SeeTreatments(application.GrownOrImitated)
	add("grown-or-imitated", p.Apart(d.Head(), d.TheApart()))
	d.SeeTreatments(application.AllInclusions)
	add("inclusions", p.Inclusions(d.Head(), d.TheInclusions()))
	d.SeeTreatments(application.MoreInclusions)
	add("inclusions-more", p.MoreInclusions(d.Head(), d.TheInclusions()))
	d.OpenInclusion(treatments.Find(d.Treated.Inclusions, "fluids"))
	add("inclusion", p.Inclusion(d.Head(), d.TheKind(), ""))
	d.OpenTreated(stone("ruby"))
	add("stone-treated", p.Treated(d.Head(), d.TheTreated()))
	d.SeeTreatments(application.ByStone)
	add("by-stone", p.StonesList(d.Head(), d.TheStonesList(), 0, paint.OpenTreated))
}
