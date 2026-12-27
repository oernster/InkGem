package application_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/geography"

	. "inkgem/internal/application"
	"inkgem/internal/domain/origins"
)

// found is the desk on the page of where a gemstone is found.
func found(t *testing.T, id string) (desk, StoneOrigins) {
	t.Helper()
	d := opened()
	d.OpenOriginOf(d.at(t, id))
	return d, d.TheStoneOrigins()
}

// at is the desk at a place among the origins as a bookmark has it.
func atOrigins(at OriginsAt) desk {
	d := opened(Page{Subject: Origins, Origins: at})
	d.Return(0)
	return d
}

// FR-081: 117 gemstones have a mark, 20 a country and no more, 12 say "not known"; there are
// 529 places in 70 countries and amethyst has 17 of them.
func TestWhereGemstonesAreFound(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Origins)
	world := d.TheWorld()
	same(t, "the places", len(world.Chart.Places), 529)
	holds(t, world.Key, "529")
	holds(t, world.Brief, "20 gemstones have only a country")
	holds(t, strings.Join(world.Care, " "), "117 of the 149 gemstones", "20 more have only a country", "12 have neither")
	countries := map[string]bool{}
	for _, p := range world.Chart.Places {
		countries[p.Country] = true
		if p.At == nil {
			t.Errorf("%s has no position", p.Name)
		}
	}
	same(t, "their countries", len(countries), 70)
	marked, country, none, pairs := 0, 0, 0, 0
	for i := range d.Origins.Stones {
		d.OpenOriginOf(d.at(t, d.Origins.Stones[i].ID))
		page := d.TheStoneOrigins()
		pairs += len(page.Chart.Places)
		switch {
		case page.None != "":
			none++
			same(t, "its words", page.None, atlas.NotKnown)
			same(t, "its credit names no map", strings.Contains(d.Head().Credit, "Map"), false)
			same(t, "its places", len(page.Listed)+len(page.Chart.Shades), 0)
		case len(page.Chart.Places) == 0:
			country++
			same(t, "its title", page.Title, "Only the country is named")
			same(t, "nothing is said twice", len(page.Only), 0)
			same(t, "its countries", len(page.Listed), len(page.Chart.Shades))
		default:
			marked++
			same(t, "each mark in the list", len(page.Listed), len(page.Chart.Places))
		}
		holds(t, d.Head().Credit, "Wikipedia, CC BY-SA 4.0")
	}
	same(t, "with a mark, a country, neither", [3]int{marked, country, none}, [3]int{117, 20, 12})
	same(t, "pairs of a stone and a place", pairs, 659)
	_, page := found(t, "amethyst")
	same(t, "amethyst's title", page.Title, "17 places")
	same(t, "its places", len(page.Chart.Places), 17)
	same(t, "a country with a place", page.Chart.Shades["Brazil"], WithPlace)
	same(t, "one without", page.Chart.Shades["India"], WithoutPlace)
	same(t, "those", strings.Join(page.Only, ", "), "Afghanistan, Argentina, India, Indonesia, Mexico, Morocco, South Korea, Spain, Sri Lanka")
	same(t, "a country is said once", page.Listed[2], PlaceRow{Name: "Pau d'Arco"})
}

// FR-081: every mark and every shade of every gemstone has its sentence with the revision it is
// from or its fact with the item.
func TestWhatEachMarkRestsOn(t *testing.T) {
	t.Parallel()
	d := opened()
	for i := range d.Origins.Stones {
		s := &d.Origins.Stones[i]
		d.OpenOriginOf(d.at(t, s.ID))
		d.SeeOrigins(StoneSaid)
		page := d.TheOriginsSaid()
		same(t, "the way back", len(page.Back) > 0, true)
		if len(s.Found)+len(s.Lands) == 0 {
			same(t, s.ID, page.Groups[0].Rows[0].Value, atlas.NotKnown)
			continue
		}
		same(t, "a part for each", len(page.Groups), len(s.Found)+len(s.Lands))
		for _, g := range page.Groups {
			same(t, g.Title+" rests on something", len(g.Rows) > 0, true)
			for _, r := range g.Rows {
				if r.Value == "" && !r.Head || !strings.Contains(r.Label, ", revision ") && !strings.HasPrefix(r.Label, "Wikidata, item Q") {
					t.Errorf("%s, %s: %q", s.ID, g.Title, r.Label)
				}
			}
		}
	}
	d.OpenPlaceNamed("mogok")
	d.SeeOrigins(PlaceSaid)
	same(t, "a part for each stone of Mogok", len(d.TheOriginsSaid().Groups), 10)
	same(t, "its title", d.Head().Title, "Mogok, Myanmar")
}

// FR-101: every page with a map says that it tells nothing of where one stone came from.
func TestEveryMapSaysWhatItDoesNotTell(t *testing.T) {
	t.Parallel()
	const words = "A map tells nothing of where one stone came from."
	d := opened()
	d.Show(Origins)
	same(t, "the world", d.TheWorld().Chart.Caveat, words)
	d.Closer()
	same(t, "closer", d.TheMap().Chart.Caveat, words)
	for i := range d.Origins.Stones {
		d.OpenOriginOf(d.at(t, d.Origins.Stones[i].ID))
		same(t, "a stone", d.TheStoneOrigins().Chart.Caveat, words)
		d.Closer()
		same(t, "a stone closer", d.TheMap().Chart.Caveat, words)
	}
	for i := range d.Origins.Places {
		d.OpenPlace(i)
		same(t, "a place", d.ThePlace().Chart.Caveat, words)
	}
}

// FR-102: a place has its country and every gemstone named there; Mogok has ten.
func TestAPlace(t *testing.T) {
	t.Parallel()
	d := opened()
	d.OpenPlaceNamed("mogok")
	page := d.ThePlace()
	same(t, "its gemstones", len(page.Of), 10)
	same(t, "the title of them", page.Title, "10 gemstones in InkGem are said to be found here")
	same(t, "its title", d.Head().Title, "Mogok, Myanmar")
	same(t, "what is found", page.First.Title+": "+page.First.From, "What is found here: Mogok, revision 1389478348")
	same(t, "how they formed", page.Second.Title, "How they formed here")
	same(t, "the place in the middle", page.Chart.Of.Key, "mogok")
	same(t, "its country", page.Chart.Shades["Myanmar"], WithPlace)
	same(t, "the others round it", len(page.Chart.Places), 528)
	made, single := 0, false
	for i := range d.Origins.Places {
		d.OpenPlace(i)
		page := d.ThePlace()
		same(t, "every gemstone of "+page.Name, len(page.Of), len(d.Origins.At(d.Origins.Places[i].Key)))
		if strings.HasSuffix(page.Title, "made here") {
			made++
			same(t, "its first title", page.First.Title, "What is made here")
		}
		single = single || strings.HasPrefix(page.Title, "1 gemstone in InkGem is said")
		same(t, "one thing is not said twice", page.First.Text == page.Second.Text, false)
		by := "Position: Wikipedia."
		if d.Origins.Places[i].By == origins.Wikidata {
			by = "Position: Wikidata, CC0."
		}
		holds(t, d.Head().Credit, by, "Natural Earth")
	}
	same(t, "places of what people make", made > 0, true)
	same(t, "a place of one", single, true)
}

// FR-102: a place's map comes closer and goes wider as far as there is more; the places
// nearest to it are listed.
func TestRoundAPlace(t *testing.T) {
	t.Parallel()
	d := opened()
	d.OpenPlaceNamed("mogok")
	const far = 100
	first := d.ThePlace().Chart.View.Zoom
	d.PlaceNearer(1)
	same(t, "closer", d.ThePlace().Chart.View.Zoom, first+1)
	d.PlaceNearer(far)
	same(t, "no closer", d.ThePlace().Closer, false)
	same(t, "but wider", d.ThePlace().Wider, true)
	d.PlaceNearer(-far)
	same(t, "no wider", d.ThePlace().Wider, false)
	same(t, "all of the world", d.ThePlace().Chart.View.Zoom, 0)
	d.OpenPlaceNamed("mogok")
	same(t, "as it was", d.ThePlace().Chart.View.Zoom, first)
	d.SeeOrigins(PlacesNearby)
	list := d.TheOriginsList()
	same(t, "the nearest", list.Rows[0].Name, "Mong Hsu Township")
	same(t, "what a row opens", list.To, ToPlace)
	d.OpenPlace(list.Rows[0].At)
	same(t, "it", d.Head().Title, "Mong Hsu Township, Myanmar")
}

// FR-102: marks too close together are shown larger, until they stand apart; on the closest map
// the first of them opens.
func TestAPartOfTheMap(t *testing.T) {
	t.Parallel()
	const wide, tall = 2000, 1000
	d, page := found(t, "amethyst")
	some := []*origins.Place{page.Chart.Places[1], page.Chart.Places[2]}
	d.Part(some, wide, tall)
	of := d.TheMap()
	same(t, "the page", d.Page().Origins.View, CloserMap)
	same(t, "of the one stone", of.Alone, true)
	same(t, "the way back", of.Back, "Amethyst")
	view := of.Chart.On(wide, tall, 0)
	for _, p := range some {
		if x, y := view.Pixel(*p.At); x < 0 || y < 0 || x > wide || y > tall {
			t.Errorf("%s is off the map", p.Name)
		}
	}
	zoom := of.Chart.View.Zoom
	if zoom == 0 {
		t.Error("it is no larger")
	}
	for d.Page().Origins.View == CloserMap {
		before := d.TheMap().Chart.View.Zoom
		d.Part(some, wide, tall)
		if d.Page().Origins.View == CloserMap && d.TheMap().Chart.View.Zoom <= before {
			t.Fatal("a tap leads no closer")
		}
	}
	same(t, "the first of them", d.Page().Origins.Place, some[0].Key)
	d.Part(some, wide, tall)
	same(t, "from a place's page it is the map of all", d.TheMap().Alone, false)
}

// FR-081: the map opens closer, comes nearer, goes wider and is moved.
func TestTheCloserMap(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Origins)
	d.Closer()
	of := d.TheMap()
	same(t, "one step", of.Chart.View.Zoom, 1)
	same(t, "all the places", len(of.Chart.Places), 529)
	same(t, "the way back", of.Back, "All the world")
	same(t, "both ways", of.Closer && of.Wider, true)
	d.MapNearer(1)
	same(t, "another step", d.TheMap().Chart.View.Zoom, 2)
	d.MapTo(geography.Place{Lon: 10, Lat: 20})
	same(t, "moved", d.TheMap().Chart.View.Middle, geography.Place{Lon: 10, Lat: 20})
	d.MapNearer(-1)
	d.MapNearer(-1)
	same(t, "no wider", d.TheMap().Wider, false)
	d.MapNearer(-1)
	same(t, "it stays", d.TheMap().Chart.View.Zoom, 0)
	d, _ = found(t, "alexandrite") // a country and no place
	d.Closer()
	same(t, "of one stone", d.TheMap().Alone, true)
	same(t, "its title", d.Head().Title, "Where alexandrite is found")
	d.OpenCountry(slices.IndexFunc(d.Origins.Map.Countries, func(c origins.Country) bool { return c.Name == "Brazil" }))
	d.CountryOnMap(1000, 1000)
	same(t, "a country", d.TheMap().Alone, false)
	middle := d.TheMap().Chart.View.Middle
	same(t, "in the middle", middle.Lon < -40 && middle.Lon > -65 && middle.Lat < 0 && middle.Lat > -25, true)
}

// FR-103: nine ways in one drawing marked Schematic, with the gemstones of each and the
// sentence that puts a stone there; 129 have a way and the other 20 say "not known".
func TestTheNineWays(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeOrigins(HowTheyForm)
	same(t, "its kind", d.Head().Kind, "Schematic")
	holds(t, d.Head().Credit, "The drawing is ours and not to scale")
	var counts []string
	for _, row := range d.TheNineWays() {
		counts = append(counts, fmt.Sprint(row.Count))
		same(t, row.Way.String()+" names some", len(row.Some) > 2, true)
		d.OpenForming(row.Way)
		same(t, "its title", d.Head().Title, row.Way.String())
		of := d.TheOriginsSaid()
		same(t, "each with its sentence", len(of.Groups), row.Count)
		for _, g := range of.Groups {
			same(t, g.Title, len(g.Rows) > 0, true)
		}
	}
	same(t, "how many of each", strings.Join(counts, " "), "4 56 43 30 69 26 6 7 5")
	d.SeeOrigins(EveryWaySaid)
	none := 0
	all := d.TheOriginsSaid().Groups
	for _, g := range all {
		if g.Rows[0].Value == atlas.NotKnown {
			none++
		}
	}
	same(t, "with a way and with none", [2]int{len(all) - none, none}, [2]int{129, 20})
	d.SeeOrigins(StonesByWay)
	rows := d.TheOriginsList().Rows
	same(t, "all the gemstones", len(rows), 149)
	same(t, "those that say so", len(slices.DeleteFunc(rows, func(r OriginsRow) bool { return r.Under != atlas.NotKnown })), 20)
}

// FR-103: where the article on a gemstone's mineral says how it forms, the page names the
// mineral; where none says, it is not known.
func TestHowAGemstoneForms(t *testing.T) {
	t.Parallel()
	_, page := found(t, "amethyst")
	same(t, "amethyst", page.How.Title, "How it forms: in igneous rock")
	d := opened()
	of, none := 0, 0
	for i := range d.Origins.Stones {
		s := &d.Origins.Stones[i]
		d.OpenOriginOf(d.at(t, s.ID))
		how := d.TheStoneOrigins().How
		if s.FormsOf != "" {
			of++
			holds(t, how.Title, ", which it is of, forms: ")
		}
		if len(s.Forms) == 0 {
			none++
			same(t, "said", how, Quote{Title: "How it forms", Text: atlas.NotKnown})
		}
	}
	same(t, "of a mineral", of > 0, true)
	same(t, "none", none, 20)
}

// FR-081: the gemstones, the countries and the places are listed by name and each row opens
// what it names; the list opens on the one last looked at.
func TestTheListsOfOrigins(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Origins)
	d.SeeOrigins(OriginsByStone)
	list := d.TheOriginsList()
	same(t, "gemstones", len(list.Rows), 149)
	d.OpenOriginOf(list.Rows[7].At)
	holds(t, strings.ToLower(d.Head().Title), strings.ToLower(list.Rows[7].Name))
	d.SeeOrigins(OriginsByStone)
	same(t, "the one last looked at", d.TheOriginsList().Chosen, 7)

	d.SeeOrigins(OriginsByCountry)
	list = d.TheOriginsList()
	same(t, "countries", len(list.Rows), 102)
	last := len(list.Rows) - 1
	d.OpenCountry(list.Rows[last].At)
	same(t, "a country", d.Head().Title, list.Rows[last].Name)
	for i := range d.Origins.Map.Countries {
		d.OpenCountry(i)
		same(t, "its gemstones", len(d.TheOriginsList().Rows), d.Origins.Counts()[d.Origins.Map.Countries[i].Name])
	}
	d.OpenCountry(list.Rows[last].At)
	d.SeeOrigins(OriginsByCountry)
	same(t, "the country last looked at", d.TheOriginsList().Chosen, last)

	d.SeeOrigins(AnyPlace)
	list = d.TheOriginsList()
	same(t, "places", len(list.Rows), 529)
	d.OpenPlace(list.Rows[40].At)
	holds(t, d.Head().Title, list.Rows[40].Name)
	d.SeeOrigins(AnyPlace)
	same(t, "the place last looked at", d.TheOriginsList().Rows[d.TheOriginsList().Chosen].Name, list.Rows[40].Name)

	d, page := found(t, "amethyst")
	d.SeeOrigins(EveryPlaceOfStone)
	same(t, "every place of a stone", len(d.TheOriginsList().Rows), len(page.Listed))
	d.AboutOriginStone()
	same(t, "its own page", d.Page().Subject, Gemstones)
}
