package application_test

import (
	"testing"

	"remarkablepro-common/domain/geography"

	. "inkgem/internal/application"
)

// FR-016: notes belong to the gemstone whose places are showing, the same as on its own page; a
// page about no one stone has none.
func TestWhatNotesOnOriginsBelongTo(t *testing.T) {
	t.Parallel()
	d := opened()
	d.OpenGemstone("amethyst")
	own := d.Head().Notes
	same(t, "its own page has them", own != "", true)
	of := map[OriginsView]string{PlacesOfStone: own, EveryPlaceOfStone: own, StoneSaid: own}
	for v := range PlaceSaid + 1 {
		d := atOrigins(OriginsAt{View: v, Stone: "amethyst", Place: "mogok", Country: "Brazil"})
		same(t, d.Head().Title+": its notes", d.Head().Notes, of[v])
		same(t, "a name for a bookmark", d.Head().Title != "" && d.Head().Credit != "", true)
	}
}

// FR-006: each page is kept under a name of its own.
func TestTheNamesOfKeptOrigins(t *testing.T) {
	t.Parallel()
	var marks []Page
	for v := range PlaceSaid + 1 {
		marks = append(marks, Page{Subject: Origins, Origins: OriginsAt{View: v, Stone: "amethyst", Place: "mogok", Country: "Brazil", Alone: true}})
	}
	d := opened(marks...)
	rows, _ := d.Bookmarks()
	seen := map[string]bool{}
	for _, r := range rows {
		same(t, r.Name+" is a name twice", seen[r.Name], false)
		seen[r.Name] = true
	}
	same(t, "all", len(seen), len(marks))
}

// FR-006: a kept page whose stone, place or country is gone opens the list it was on; one
// that never was opens the map of the world.
func TestKeptOriginsAreMended(t *testing.T) {
	t.Parallel()
	for name, of := range map[string]struct {
		at   OriginsAt
		want OriginsView
	}{
		"no such page":        {OriginsAt{View: 99}, WorldOfPlaces},
		"nor before":          {OriginsAt{View: -1}, WorldOfPlaces},
		"a stone gone":        {OriginsAt{View: PlacesOfStone, Stone: "gone"}, OriginsByStone},
		"its map":             {OriginsAt{View: CloserMap, Alone: true, Stone: "gone"}, OriginsByStone},
		"a place gone":        {OriginsAt{View: OnePlace, Place: "gone"}, AnyPlace},
		"a country gone":      {OriginsAt{View: OneCountry, Country: "gone"}, OriginsByCountry},
		"a way that is none":  {OriginsAt{View: OneForming, Way: 77}, OneForming},
		"a place that stands": {OriginsAt{View: OnePlace, Place: "mogok", Nearer: 99}, OnePlace},
		"a map too close":     {OriginsAt{View: CloserMap, Map: geography.View{Zoom: 99}}, CloserMap},
	} {
		d := atOrigins(of.at)
		same(t, name, d.Page().Origins.View, of.want)
		same(t, name+" has a title", d.Head().Title != "", true)
	}
}

// FR-014: a place is found by its name and opens.
func TestFindingAPlace(t *testing.T) {
	t.Parallel()
	d := opened()
	rows := d.Find("mogok").Rows
	if len(rows) == 0 {
		t.Fatal("Mogok is not found")
	}
	d.Look(rows[0].At)
	same(t, "opened", d.Head().Title, "Mogok, Myanmar")
}
