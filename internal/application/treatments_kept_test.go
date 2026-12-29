package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"

	. "inkgem/internal/application"
	"inkgem/internal/domain/treatments"
)

// keptAt is the desk on a page kept from before.
func keptAt(p Page) desk {
	d := opened(p)
	d.Return(0)
	return d
}

// FR-082, FR-105 to FR-107: the arrows of each page go to the ones beside it, round the end; List goes to
// the list it is on.
func TestHowTheTreatmentsAreTurned(t *testing.T) {
	t.Parallel()
	d := opened()
	title := func(what, want string) { t.Helper(); same(t, what, d.Head().Title, want) }
	d.OpenTreatment(0)
	d.Move(-1)
	title("before the first", "Doublets and triplets")
	d.Move(1)
	title("after the last", "Heating")
	d.ItsStones()
	same(t, "all of them", d.TheStonesList().Kind+": "+d.TheStonesList().Of[0].Name != "Heating: ", true)
	d.First()
	title("back to it", "Heating")
	d.First()
	title("back to the list", "Treatments")
	d.OpenWay(0)
	d.ItsStones()
	same(t, "of the way", len(d.TheStonesList().Of), 6)
	d.OpenInclusion(0)
	d.First()
	same(t, "the first list", d.Page().Treatments.View, AllInclusions)
	d.Move(1)
	same(t, "the second", d.Page().Treatments.View, MoreInclusions)
	d.Move(-1)
	same(t, "the first again", d.Page().Treatments.View, AllInclusions)
	d.OpenInclusion(treatments.Find(d.Treated.Inclusions, "silk"))
	d.First()
	same(t, "the list it is on", d.Page().Treatments.View, MoreInclusions)
	d.SeeTreatments(GrownOrImitated)
	d.Move(-1)
	title("what is grown", "Skull melting")
	d.SeeTreatments(GrownOrImitated)
	d.Move(1)
	title("what is imitated", "What stands in for diamond")
	d.Move(1)
	title("the next stone", "What stands in for ruby")
	d.OpenTreated(d.at(t, "agate"))
	d.Move(1)
	title("the next that anything is told of", "Alexandrite: what is known")
	d.SeeTreatments(ByStone)
	same(t, "it is the one chosen", d.TheStonesList().Chosen, 1)
	d.Move(1)
	title("a list has nothing beside it", "By stone")
}

// FR-016, FR-022: a stone's page leads to its own; its notes are those of that page, for a
// gemstone as for a mineral.
func TestAStonesOwnPageAndNotes(t *testing.T) {
	t.Parallel()
	d := opened()
	for id, want := range map[string]Subject{"ruby": Gemstones, "serpentine": Minerals} {
		d.OpenTreated(d.at(t, id))
		here, _ := d.Matter()
		d.ItsOwnPage()
		there, _ := d.Matter()
		same(t, id, d.Page().Subject, want)
		same(t, "its notes", here, there)
	}
	d.OpenImitated(d.at(t, "ruby"))
	of, _ := d.Matter()
	same(t, "the notes of its imitations", of.Name, "Ruby")
}

// FR-014: every treatment, way and inclusion is found by its name; so is what stands in for a
// stone without being one of the stones.
func TestTheTreatmentsAreFound(t *testing.T) {
	t.Parallel()
	d := opened()
	for typed, want := range map[string]string{"Laser drilling": "Laser drilling", "Skull melting": "Skull melting", "Lily pads": "Lily pads", "Strontium titanate": "What stands in for diamond"} {
		d.Look(slices.IndexFunc(d.Things(), func(f atlas.Findable[Page]) bool { return f.Name == typed }))
		same(t, typed, d.Head().Title, want)
	}
}

// FR-006: a page kept of what is no longer there opens on the list it was on.
func TestAKeptPageOfTheTreatmentsIsMended(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		kept TreatmentsAt
		want TreatmentsView
	}{
		{TreatmentsAt{View: -1}, WhatHappened},
		{TreatmentsAt{View: 99}, WhatHappened},
		{TreatmentsAt{View: OneTreatment, Treatment: "gone"}, AllTreatments},
		{TreatmentsAt{View: WayStones, Way: "gone"}, AllWays},
		{TreatmentsAt{View: OneInclusion, Inclusion: "gone"}, AllInclusions},
		{TreatmentsAt{View: OneInclusion, Inclusion: "silk", Picture: 7}, OneInclusion},
		{TreatmentsAt{View: OneTreated, Stone: "gone"}, ByStone},
		{TreatmentsAt{View: OneTreated, Stone: "musgravite"}, ByStone},
		{TreatmentsAt{View: StandIns, Imitated: "gone"}, StandIns},
	} {
		at := keptAt(Page{Subject: Treatments, Treatments: c.kept}).Page().Treatments
		same(t, "the page", at.View, c.want)
		same(t, "its photograph", at.Picture, 0)
		same(t, "a stone that is imitated", at.Imitated, "diamond")
	}
}

// FR-006: each page has its own name among the bookmarks and its own title.
func TestWhatTheTreatmentsAreCalled(t *testing.T) {
	t.Parallel()
	d := opened()
	keeps := []func(){
		func() { d.SeeTreatments(AllTreatments) }, func() { d.OpenTreatment(0) }, func() { d.ItsStones() },
		func() { d.SeeTreatments(AllWays) }, func() { d.OpenWay(0) }, func() { d.OpenImitated(d.at(t, "ruby")) },
		func() { d.SeeTreatments(ArticlesSay) }, func() { d.OpenImitated(d.at(t, "cymophane")) }, func() { d.SeeTreatments(GrownOrImitated) },
		func() { d.SeeTreatments(AllInclusions) }, func() { d.SeeTreatments(MoreInclusions) }, func() { d.OpenInclusion(0) },
		func() { d.OpenTreated(d.at(t, "ruby")) }, func() { d.OpenTreated(d.at(t, "lab-diamond")) }, func() { d.SeeTreatments(ByStone) }, func() { d.SeeTreatments(ImitatedStones) },
	}
	var titles []string
	for _, to := range keeps {
		to()
		titles = append(titles, d.Head().Title)
		d.Keep()
	}
	rows, _ := d.Bookmarks()
	seen := map[string]bool{}
	for _, r := range rows {
		same(t, r.Name+" once", seen[r.Name], false)
		seen[r.Name] = true
	}
	same(t, "all kept", len(rows), len(keeps))
	same(t, "the titles", strings.Join(titles, "; "), "Treatments; Heating; Heating; Grown stones; Flame fusion; What stands in for ruby; What stands in for ruby; What stands in for it; Grown or imitated?; Inclusions; Inclusions; Liquid, gas and solid; Ruby: what is known; Laboratory-grown diamond; By stone; Imitated stones")
}
