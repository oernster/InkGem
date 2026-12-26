package application_test

import (
	"slices"
	"testing"

	. "inkgem/internal/application"
)

// FR-006, FR-009: given a place that is there no longer, the nearest that is there is shown.
func TestAPlaceAmongTheGemstonesIsMended(t *testing.T) {
	t.Parallel()
	four := [4]string{"diamond", "ruby", "emerald", "tanzanite"}
	for _, c := range []struct{ kept, want GemstonesAt }{
		{GemstonesAt{View: 99}, GemstonesAt{Beside: four}},
		{GemstonesAt{View: -1, Stone: "ruby", By: 99, Place: 9}, GemstonesAt{Stone: "ruby", Beside: four, Place: 4}},
		{GemstonesAt{View: OneGemstone, Stone: "gone", Place: -1}, GemstonesAt{Beside: four}},
		{GemstonesAt{View: GemstoneFigures, Stone: "graphite"}, GemstonesAt{Beside: four}},
		{GemstonesAt{View: SideBySide, Beside: [4]string{"opal", "gone", "opal", "beryl"}}, GemstonesAt{View: SideBySide, Beside: [4]string{"opal", "diamond", "ruby", "emerald"}}},
		{GemstonesAt{View: SideBySide, Beside: [4]string{"opal", "", "ruby"}}, GemstonesAt{View: SideBySide, Beside: [4]string{"opal", "ruby"}}},
	} {
		d := opened(Page{Subject: Gemstones, Gemstones: c.kept})
		d.Return(0)
		same(t, "mended", d.Page().Gemstones, c.want)
	}
}

// FR-002, FR-005, FR-006: each of the pages has a name of its own in the bookmarks, a
// source and the title of its approved drawing; the list has no notes.
func TestWhatEachGemstonesPageIsCalled(t *testing.T) {
	t.Parallel()
	d := opened()
	d.OpenGemstone("ruby")
	for _, c := range []struct {
		to          GemstonesView
		title, name string
		notes       bool
	}{
		{AllFamilies, "Gemstones", "Gemstones by family", false}, {OneGemstone, "Ruby", "Ruby", true}, {GemstoneFigures, "Ruby", "All figures: Ruby", true},
		{SideBySide, "Gemstones", "Side by side: Diamond, Ruby, Emerald, Tanzanite", false}, {PickGemstone, "Choose a gemstone", "Choose a gemstone", false},
		{RankedGemstones, "Gemstones", "Ranked: hardness", false},
	} {
		d.SeeGemstones(c.to)
		h := d.Head()
		same(t, "its title", h.Title, c.title)
		same(t, "a source", h.Credit != "", true)
		same(t, "notes", h.Notes != "", c.notes)
		same(t, "an article", d.Article() != "", c.to == OneGemstone)
		d.Keep()
		rows, _ := d.Bookmarks()
		same(t, "the bookmark", rows[0].Name, c.name)
	}
	d.First()
	same(t, "the list", d.Page().Gemstones.View, AllFamilies)
	chosen := d.TheFamilies()
	same(t, "it turns to the one last seen", slices.ContainsFunc(chosen.Rows[chosen.Chosen], func(p FamilyPart) bool {
		return slices.ContainsFunc(p.Of, func(g GemstoneTile) bool { return g.Key == "ruby" })
	}), true)
}

// FR-022, FR-081: a gemstone is opened by its ID or its place; what is none is not.
func TestOpeningAGemstone(t *testing.T) {
	t.Parallel()
	d := opened()
	d.OpenGemstone("gone")
	d.OpenGemstone("graphite")
	same(t, "what is no gemstone", d.Page().Subject, Front)
	d.OpenStone(d.at(t, "opal"))
	same(t, "one in its place", d.TheGemstone().Name, "Opal")
	d.ItsMineral()
	same(t, "a mineral of opal", d.Page().Subject, Gemstones)
	d.OpenGemstone("ruby")
	d.ItsMineral()
	same(t, "ruby's mineral", d.TheMineral().Name, "Corundum")
}
