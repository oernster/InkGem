package application

import (
	"fmt"
	"slices"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/geography"

	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/origins"
)

// OriginsView is a page about origins. What is kept has its number, so a new one goes at the
// end.
type OriginsView int

const (
	WorldOfPlaces OriginsView = iota
	PlacesOfStone
	OnePlace
	HowTheyForm
	OriginsByStone
	OriginsByCountry
	OneCountry
	AnyPlace
	EveryPlaceOfStone
	PlacesNearby
	CloserMap
	StonesByWay
	OneForming
	EveryWaySaid
	StoneSaid // what the sources say of where a stone is found
	PlaceSaid // and of a place
	originsViews
)

// OriginsAt is where the reader is in the subject. What is kept has the names of its
// fields, so a new one is added and none is renamed.
type OriginsAt struct {
	View OriginsView
	// Stone is the ID of the gemstone last looked at, Place the key of the place, Country the
	// name the map has for the country and Way the way.
	Stone, Place, Country string
	Way                   origins.Way
	// Nearer is how many steps closer the map of a place is than it opens, Map what the closer
	// map shows and Alone that it has the places of Stone and no others.
	Nearer int
	Map    geography.View
	Alone  bool
}

// OriginsTile is what the subject's tile shows.
type OriginsTile struct{ Chart OriginsChart }

// tileOrigins is the gemstone whose places the tile and the subject show first.
const tileOrigins = "amethyst"

func (d *Desk) originsTile() OriginsTile { return OriginsTile{d.chartOf(d.Origins.Stone(tileOrigins))} }

// originsTopic is the desk as this subject uses it.
type originsTopic struct{ subject }

const formingTitle = "How gemstones form"

func (t originsTopic) Heading() string {
	at := t.page.Origins
	switch at.View {
	case PlacesOfStone, EveryPlaceOfStone, StoneSaid:
		return "Where " + gems.Within(t.originStone().Name) + " is found"
	case OnePlace, PlaceSaid:
		return inCountry(t.originPlace())
	case PlacesNearby:
		return "Near " + t.originPlace().Name
	case HowTheyForm, StonesByWay, EveryWaySaid:
		return formingTitle
	case OneForming:
		return at.Way.String()
	case OneCountry:
		return origins.Short(at.Country)
	case CloserMap:
		if at.Alone {
			return "Where " + gems.Within(t.originStone().Name) + " is found"
		}
	}
	return "Where gemstones are found"
}

func (t originsTopic) Basis() string {
	if t.page.Origins.View == HowTheyForm {
		return schematic
	}
	return quoted
}

const (
	wikipediaTerms = "Wikipedia, CC BY-SA 4.0."
	placesCredit   = wikipediaTerms + " Positions: Wikipedia and Wikidata, CC0. Map: Natural Earth."
	saidCredit     = "Sentences: " + wikipediaTerms + " Facts: Wikidata, CC0."
	namedCredit    = "Places: Wikipedia, CC BY-SA 4.0; Wikidata, CC0. Countries: Natural Earth."
)

func (t originsTopic) Credits() string {
	switch v := t.page.Origins.View; v {
	case WorldOfPlaces, PlacesOfStone, CloserMap:
		if s := t.Origins.Stone(t.page.Origins.Stone); v == PlacesOfStone && len(s.Found)+len(s.Lands) == 0 {
			return wikipediaTerms // there is no map
		}
		return placesCredit
	case OnePlace:
		by := origins.Wikipedia
		if t.originPlace().By == origins.Wikidata {
			by = "Wikidata, CC0"
		}
		return wikipediaTerms + " Position: " + by + ". Map: Natural Earth. Photographs: see each gemstone."
	case HowTheyForm:
		return "The drawing is ours and not to scale. Ways and gemstones: " + wikipediaTerms
	case StonesByWay:
		return "Ways and gemstones: " + wikipediaTerms
	case OneForming, EveryWaySaid, StoneSaid, PlaceSaid:
		return saidCredit
	}
	return namedCredit
}

func (t originsTopic) Mend(p *Page) {
	at := &p.Origins
	if at.View < 0 || at.View >= originsViews {
		at.View = WorldOfPlaces
	}
	if t.Origins.Stone(at.Stone) == nil {
		at.Stone = tileOrigins
		if at.View == PlacesOfStone || at.View == EveryPlaceOfStone || at.View == StoneSaid || at.Alone {
			at.View = OriginsByStone
		}
	}
	if t.Origins.Place(at.Place) == nil {
		at.Place = ""
		if at.View == OnePlace || at.View == PlacesNearby || at.View == PlaceSaid {
			at.View = AnyPlace
		}
	}
	if t.Origins.Map.Country(at.Country) == nil {
		at.Country = ""
		if at.View == OneCountry {
			at.View = OriginsByCountry
		}
	}
	at.Way = min(at.Way, origins.Ways-1)
	at.Nearer = max(-placeZoom, min(at.Nearer, world.MostZoom-placeZoom))
	at.Map = world.Usable(at.Map)
}

func (t originsTopic) Enter() { t.page.Origins.View = WorldOfPlaces }
func (t originsTopic) Lead()  { t.page.Origins.View = WorldOfPlaces }

func (t originsTopic) Called() string {
	at := t.page.Origins
	switch at.View {
	case EveryPlaceOfStone:
		return t.Heading() + ": every place"
	case StoneSaid, PlaceSaid:
		return t.Heading() + ": what the sources say"
	case OriginsByStone:
		return "Places by gemstone"
	case OriginsByCountry:
		return "Places by country"
	case AnyPlace:
		return "Every place"
	case CloserMap:
		return t.Heading() + ": closer"
	case StonesByWay:
		return formingTitle + ": the gemstones"
	case EveryWaySaid:
		return formingTitle + ": what the articles say"
	}
	return t.Heading()
}

// Matter is the gemstone whose places are showing. A place, a country and a way are about no
// one stone.
func (t originsTopic) Matter() (atlas.Thing, bool) {
	at := t.page.Origins
	if at.View != PlacesOfStone && at.View != EveryPlaceOfStone && at.View != StoneSaid {
		return atlas.Thing{}, false
	}
	s := t.originStone()
	return atlas.Thing{Key: "gemstone/" + s.ID, Name: s.Name, Sort: "Gemstone"}, true
}

// Entries are the places and the countries that gemstones are named for.
func (t originsTopic) Entries() (all []atlas.Findable[Page]) {
	for _, p := range t.Origins.Places {
		all = append(all, atlas.Findable[Page]{
			Name: p.Name, Under: "Origins: a place in " + origins.Short(p.Country),
			Page: Page{Subject: Origins, Origins: OriginsAt{View: OnePlace, Place: p.Key}},
		})
	}
	counts := t.Origins.Counts()
	for _, c := range t.Origins.Map.Countries {
		if n := counts[c.Name]; n > 0 {
			all = append(all, atlas.Findable[Page]{
				Name: origins.Short(c.Name), Under: "Origins: " + several(n, "gemstone"),
				Page: Page{Subject: Origins, Origins: OriginsAt{View: OneCountry, Country: c.Name}},
			})
		}
	}
	return all
}

func (t originsTopic) Behind() (heading string, words []string) {
	placed, country, none := t.Origins.Named()
	return Origins.String(), []string{
		"A place is on the map where a sentence of Wikipedia or an item of Wikidata names it for a gemstone and one of them gives its position. A place with no position is left out.",
		fmt.Sprintf("%d gemstones have a place, %d have only a country and for %d no place and no country is named. The map shows what the articles name, not everywhere a gemstone is found.", placed, country, none),
		"A country is shaded where a gemstone is named for it. Slanting lines say that no place in it is named. The number in a country counts the gemstones in InkGem that are named for it.",
		"A mark is the spot of the place that is named, not of the stone. Found there does not mean fine enough to cut. Where Wikidata says that a works or a mine produces something, that is what is shown.",
		"The sentences are Wikipedia's under CC BY-SA 4.0, each at the revision beside it. Positions are from Wikipedia and from Wikidata, which is CC0. The borders are Natural Earth's at 1:50 million, in the public domain; how they are drawn takes no side.",
		"A gemstone is under a way of forming where a sentence says so. Where its own article says nothing of it, the sentence may be that on the mineral it is of; the page then names that mineral.",
	}
}

// originStone and originPlace are those last looked at.
func (d *Desk) originStone() *gems.Stone    { return d.Stones.Stone(d.page.Origins.Stone) }
func (d *Desk) originPlace() *origins.Place { return d.Origins.Place(d.page.Origins.Place) }

// SeeOrigins goes to one of the pages about origins.
func (d *Desk) SeeOrigins(v OriginsView) { d.page.Subject, d.page.Origins.View = Origins, v }

// OpenOriginOf shows where the gemstone in place i of the atlas's stones is found; OpenPlace the
// place i of the atlas's, OpenCountry the country i of the map and OpenForming a way.
func (d *Desk) OpenOriginOf(i int) {
	d.page.Origins.Stone = d.Stones.Stones[i].ID
	d.SeeOrigins(PlacesOfStone)
}

func (d *Desk) OpenPlace(i int) { d.OpenPlaceNamed(d.Origins.Places[i].Key) }

// OpenPlaceNamed is OpenPlace by the key of the place.
func (d *Desk) OpenPlaceNamed(key string) {
	d.page.Origins.Place, d.page.Origins.Nearer = key, 0
	d.SeeOrigins(OnePlace)
}

func (d *Desk) OpenCountry(i int) {
	d.page.Origins.Country = d.Origins.Map.Countries[i].Name
	d.SeeOrigins(OneCountry)
}

func (d *Desk) OpenForming(w origins.Way) {
	d.page.Origins.Way = w
	d.SeeOrigins(OneForming)
}

// AboutOriginStone goes to the page of the gemstone whose places are showing.
func (d *Desk) AboutOriginStone() { d.OpenGemstone(d.page.Origins.Stone) }

// numberOfPlace is where a place stands among the atlas's own.
func (d *Desk) numberOfPlace(p *origins.Place) int {
	return slices.IndexFunc(d.Origins.Places, func(o origins.Place) bool { return o.Key == p.Key })
}

// inCountry is a place with its country.
func inCountry(p *origins.Place) string { return p.Name + ", " + origins.Short(p.Country) }

// several is so many of a thing in words.
func several(n int, thing string) string {
	if n != 1 {
		thing += "s"
	}
	return fmt.Sprintf("%d %s", n, thing)
}
