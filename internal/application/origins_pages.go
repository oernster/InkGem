package application

import (
	"cmp"
	"fmt"
	"slices"

	"remarkablepro-common/application/atlas"
	wiki "remarkablepro-common/domain/article"
	"remarkablepro-common/domain/geography"

	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/origins"
)

// Tally is how many gemstones there are of one of several.
type Tally struct {
	Name  string
	Count int
	Shade Shade
}

// CountryNumber is a number that stands on a country of the map of the world.
type CountryNumber struct {
	Count int
	At    geography.Place
}

// numberedCountries have the number of their gemstones on the map, where each has room for it.
var numberedCountries = []struct {
	name string
	at   geography.Place
}{
	{"United States of America", geography.Place{Lon: -99, Lat: 40}}, {"Canada", geography.Place{Lon: -105, Lat: 57}},
	{"Brazil", geography.Place{Lon: -54, Lat: -9}}, {"Russia", geography.Place{Lon: 95, Lat: 63}},
	{"Australia", geography.Place{Lon: 128, Lat: -24.5}}, {"China", geography.Place{Lon: 102, Lat: 35}},
	{"Madagascar", geography.Place{Lon: 60, Lat: -20}}, {"India", geography.Place{Lon: 78, Lat: 22}},
}

// WorldPage is the map of every place (FR-081). Key says what a mark is; Countries and Ways
// are those with the most gemstones, the most first. Care are the passages on how to read it
// after its caveat, of which Brief is all where there is little room.
type WorldPage struct {
	Chart           OriginsChart
	Numbers         []CountryNumber
	Key             string
	Countries, Ways []Tally
	Care            []string
	Brief           string
}

// TheWorld is that page.
func (d *Desk) TheWorld() WorldPage {
	counts := d.Origins.Counts()
	placed, country, none := d.Origins.Named()
	page := WorldPage{
		Chart: d.chartOfAll(), Key: fmt.Sprintf("a named place: %d of them", len(d.Origins.Places)),
		Brief: fmt.Sprintf("A mark is the spot of the place named. %d gemstones have only a country.", country),
		Care: []string{
			"A mark is the spot of the place that is named, not of the stone. Found there does not mean fine enough to cut.",
			fmt.Sprintf("%d of the %d gemstones have a named place; %d more have only a country and %d have neither, because the article names none.", placed, len(d.Origins.Stones), country, none),
		},
	}
	for _, c := range numberedCountries {
		page.Numbers = append(page.Numbers, CountryNumber{Count: counts[c.name], At: c.at})
	}
	for name, n := range counts {
		page.Countries = append(page.Countries, Tally{origins.Short(name), n, shadeOf(n)})
	}
	for w := range origins.Ways {
		page.Ways = append(page.Ways, Tally{Name: w.String(), Count: len(d.Origins.Formed(w))})
	}
	for _, of := range [][]Tally{page.Countries, page.Ways} {
		slices.SortStableFunc(of, func(x, y Tally) int { return cmp.Compare(y.Count, x.Count) })
	}
	return page
}

// Quote is what a source says under a title, with the source under it.
type Quote struct{ Title, Text, From string }

// PlaceRow is a place in a list; Country is empty where it is that of the row before.
type PlaceRow struct{ Name, Country string }

// StoneOrigins is where one gemstone is found (FR-081). Listed are its places, else its
// countries where no place is named; None is "not known" for one with neither, which has no map.
type StoneOrigins struct {
	Name     string // as it is in a sentence
	Chart    OriginsChart
	Title    string
	Listed   []PlaceRow
	None     string
	Likeness Likeness
	How      Quote
	// Only are the countries named without a place, where there are places too.
	Only []string
}

// TheStoneOrigins is that page.
func (d *Desk) TheStoneOrigins() StoneOrigins {
	stone := d.originStone()
	s := d.Origins.Stone(stone.ID)
	page := StoneOrigins{Name: gems.Within(stone.Name), Likeness: d.gemstoneShown(stone), How: d.howItForms(s), Chart: d.chartOf(s)}
	last := ""
	for _, p := range page.Chart.Places {
		row := PlaceRow{Name: p.Name, Country: origins.Short(p.Country)}
		if row.Country == last {
			row.Country = ""
		}
		last = origins.Short(p.Country)
		page.Listed = append(page.Listed, row)
	}
	var only []string
	for _, c := range d.Origins.OnlyIn(s) {
		only = append(only, origins.Short(c))
	}
	switch page.Title = several(len(page.Listed), "place"); {
	case len(page.Listed) > 0 && len(only) > 0:
		page.Only = only
	case len(page.Listed) == 0 && len(only) > 0:
		page.Title = onlyCountry
		for _, c := range only {
			page.Listed = append(page.Listed, PlaceRow{Name: c})
		}
	case len(page.Listed) == 0:
		page.Title, page.None = "Where it is found", atlas.NotKnown
	}
	return page
}

const onlyCountry = "Only the country is named"

// howItForms is the first sentence on how a gemstone forms under every way it does; "not known"
// where no source says (FR-103).
func (d *Desk) howItForms(s *origins.Stone) Quote {
	if len(s.Forms) == 0 {
		return Quote{Title: "How it forms", Text: atlas.NotKnown}
	}
	of := "How it forms"
	if s.FormsOf != "" {
		of = "How " + gems.Within(d.Stones.Stone(s.FormsOf).Name) + ", which it is of, forms"
	}
	var ways []string
	for _, w := range s.Ways() {
		ways = append(ways, gems.Within(w.String()))
	}
	const named = 2 // as many as the title has room for
	if len(ways) > named || s.FormsOf != "" && len(ways) == named {
		of += fmt.Sprintf(": %d ways", len(ways))
	} else {
		of += ": " + atlas.InARow(ways)
	}
	return Quote{of, wordsOf(s.Forms[0].Told), fromOf(s.Forms[0].Told)}
}

// wordsOf is what is told without the letters written from right to left, which are left out of
// the articles too.
func wordsOf(t origins.Told) string {
	return wiki.Drawable(t.Text, func(rune) bool { return true })
}

// fromOf names the source of what is told.
func fromOf(t origins.Told) string {
	if t.Fact() {
		return "Wikidata, item " + t.Item
	}
	return fmt.Sprintf("%s, revision %d", t.Article, t.Revision)
}

// PlacePage is one place with the gemstones that are named for it (FR-102). Second is empty
// where one thing alone is told.
type PlacePage struct {
	Chart         OriginsChart
	Name          string
	First, Second Quote
	Title         string
	Of            []GemstoneTile
	Closer, Wider bool // that there is more to go
}

// ThePlace is that page.
func (d *Desk) ThePlace() PlacePage {
	p, zoom := d.originPlace(), placeZoom+d.page.Origins.Nearer
	page := PlacePage{Chart: d.chartRound(p), Name: p.Name, Closer: zoom < world.MostZoom, Wider: zoom > 0}
	var told []origins.Told
	made := true
	for _, s := range d.Origins.At(p.Key) {
		page.Of = append(page.Of, d.gemstoneTile(d.Stones.Stone(s.ID)))
		told = append(told, s.Of(p.Key)...)
		made = made && slices.Equal(s.Ways(), []origins.Way{origins.ByPeople})
	}
	is, done := "are", "found"
	if len(page.Of) == 1 {
		is = "is"
	}
	if made {
		done = "made"
	}
	page.Title = fmt.Sprintf("%s in InkGem %s said to be %s here", several(len(page.Of), "gemstone"), is, done)
	// What its own article says goes first and what an item says last.
	rank := func(t origins.Told) int {
		switch {
		case t.Fact():
			return 2
		case t.Article != p.Page:
			return 1
		}
		return 0
	}
	slices.SortStableFunc(told, func(x, y origins.Told) int { return cmp.Compare(rank(x), rank(y)) })
	first := told[0]
	page.First = Quote{"What is " + done + " here", wordsOf(first), fromOf(first)}
	others := slices.DeleteFunc(told, func(t origins.Told) bool { return t.Text == first.Text })
	if i := slices.IndexFunc(others, func(t origins.Told) bool { return t.Formed }); i >= 0 {
		page.Second = Quote{"How they formed here", wordsOf(others[i]), fromOf(others[i])}
	} else if len(others) > 0 {
		page.Second = Quote{"What else is said", wordsOf(others[0]), fromOf(others[0])}
	}
	return page
}

// WayRow is one of the ways in the drawing: some gemstones of it and how many there are.
type WayRow struct {
	Way   origins.Way
	Some  []string
	Count int
}

// shownOf are the gemstones named beside each way.
var shownOf = [origins.Ways][]string{
	origins.InMantle: {"diamond", "peridot", "pyrope"}, origins.InIgneous: {"obsidian", "labradorite", "topaz", "zircon"},
	origins.InPegmatite: {"aquamarine", "kunzite", "elbaite", "topaz"}, origins.FromHotWater: {"fluorite", "fire-agate", "rhodochrosite", "moonstone"},
	origins.InMetamorphic: {"jadeite", "kyanite", "lapis-lazuli", "tanzanite"}, origins.ByWeather: {"turquoise", "malachite", "chrysoprase", "azurite"},
	origins.ByLife: {"pearl", "amber", "coral", "jet"}, origins.ByMeteorite: {"moldavite", "peridot", "hibonite"},
	origins.ByPeople: {"cubic-zirconia", "moissanite", "glass"},
}

// TheNineWays are the nine in their order (FR-103). One of a way that the sources do not put there
// is not named beside it.
func (d *Desk) TheNineWays() (out []WayRow) {
	for w := range origins.Ways {
		of := d.Origins.Formed(w)
		row := WayRow{Way: w, Count: len(of)}
		for _, id := range shownOf[w] {
			if slices.ContainsFunc(of, func(s *origins.Stone) bool { return s.ID == id }) {
				row.Some = append(row.Some, gems.Within(d.Stones.Stone(id).Name))
			}
		}
		out = append(out, row)
	}
	return out
}
