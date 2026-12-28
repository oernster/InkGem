package origins

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/geography"
)

// square is a land ten degrees wide with its south west corner at a place.
func square(west, south int16) geography.Ring {
	const u, side = geography.UnitsPerDegree, 10
	w, s := west*u, south*u
	return geography.NewRing([]geography.Point{{X: w, Y: s}, {X: w + side*u, Y: s}, {X: w + side*u, Y: s + side*u}, {X: w, Y: s + side*u}})
}

// two is a map of two lands far apart and of one whose name is said in fewer words.
func two() *Map {
	m := &Map{Rings: geography.Rings{square(10, 10), square(50, 10), square(100, -30)}}
	for i, name := range []string{"Westland", "Eastland", "United Republic of Tanzania"} {
		m.Countries = append(m.Countries, Country{Name: name, Land: m.Rings.Land([]int{i})})
	}
	return m
}

func at(lon, lat float64) *geography.Place { return &geography.Place{Lon: lon, Lat: lat} }

func said(text string) Told { return Told{Text: text, Article: "Ruby", Revision: 7} }

// some are three places and four gemstones: ruby at two places and in a country besides,
// spinel at one, opal in a country alone and jet nowhere.
func some() ([]Place, []Stone) {
	return []Place{
			{Key: "hill", Name: "Hill", Country: "Eastland", At: at(55, 15), By: Wikipedia, Page: "Hill"},
			{Key: "mine", Name: "Mine", Country: "Westland", At: at(15, 15), By: Wikidata, Item: "Q1"},
			{Key: "vale", Name: "Vale", Country: "Westland", At: at(16, 15), By: Wikidata, Item: "Q2"},
		}, []Stone{
			{ID: "ruby", Found: []Found{{Place: "hill", Told: []Told{said("On a hill.")}}, {Place: "mine", Told: []Told{said("In a mine.")}}},
				Lands: []Land{{Country: "United Republic of Tanzania", Told: said("In Tanzania.")}, {Country: "Westland", Told: said("In the west.")}},
				Forms: []Formed{{said("In marble."), "T"}, {said("In basalt or in water."), "HM"}}},
			{ID: "spinel", Found: []Found{{Place: "mine", Told: []Told{{Text: "Product: spinel.", Item: "Q1", Property: "P1056", Value: "Q9"}}}, {Place: "vale", Told: []Told{said("In a vale.")}}},
				Forms: []Formed{{said("In marble too."), "T"}}},
			{ID: "opal", Lands: []Land{{Country: "Eastland", Told: said("In the east.")}}},
			{ID: "jet"},
		}
}

func atlas(t *testing.T) *Atlas {
	t.Helper()
	places, stones := some()
	a, err := New(places, stones, two())
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// ids are the stones in a row.
func ids(all []*Stone) string {
	var out []string
	for _, s := range all {
		out = append(out, s.ID)
	}
	return strings.Join(out, " ")
}

func is[T comparable](t *testing.T, what string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s: %v, not %v", what, got, want)
	}
}

// FR-081: a stone has its places by country, the countries named without one and the places
// say which stones are named for them.
func TestWhereStonesAreFound(t *testing.T) {
	t.Parallel()
	a := atlas(t)
	ruby := a.Stone("ruby")
	var keys []string
	for _, p := range a.PlacesOf(ruby) {
		keys = append(keys, p.Key)
	}
	is(t, "its places", strings.Join(keys, " "), "hill mine")
	is(t, "its countries", strings.Join(a.CountriesOf(ruby), ", "), "Eastland, United Republic of Tanzania, Westland")
	is(t, "those without a place", strings.Join(a.OnlyIn(ruby), ", "), "United Republic of Tanzania")
	is(t, "at the mine", ids(a.At("mine")), "ruby spinel")
	is(t, "at no place", len(a.At("nowhere")), 0)
	is(t, "in the west", ids(a.In("Westland")), "ruby spinel")
	is(t, "what is told of it there", ruby.Of("mine")[0].Text, "In a mine.")
	is(t, "and where it is not", len(ruby.Of("vale")), 0)
	counts := a.Counts()
	is(t, "the counts", counts["Westland"]*100+counts["Eastland"]*10+counts["United Republic of Tanzania"], 221)
	placed, country, none := a.Named()
	is(t, "named", [3]int{placed, country, none}, [3]int{2, 1, 1})
	is(t, "in fewer words", Short("United Republic of Tanzania")+", "+Short("Westland"), "Tanzania, Westland")
	is(t, "no such stone", a.Stone("glass"), nil)
	is(t, "no such place", a.Place("nowhere"), nil)
	is(t, "a fact is Wikidata's", a.Stone("spinel").Of("mine")[0].Fact(), true)
}

// FR-102: the places nearest to one come first, as many as are asked for.
func TestThePlacesNearby(t *testing.T) {
	t.Parallel()
	a := atlas(t)
	near := a.Near("mine", 5)
	is(t, "all the others", len(near), 2)
	is(t, "the nearest", near[0].Key, "vale")
	is(t, "one alone", len(a.Near("mine", 1)), 1)
}

// FR-103: a stone may form in several ways, each with the sentences that say so; one may have
// none.
func TestHowStonesForm(t *testing.T) {
	t.Parallel()
	a := atlas(t)
	ruby := a.Stone("ruby")
	if got := ruby.Ways(); !slices.Equal(got, []Way{InIgneous, FromHotWater, InMetamorphic}) {
		t.Errorf("ruby forms %v", got)
	}
	is(t, "what says so", ruby.By(FromHotWater)[0].Text, "In basalt or in water.")
	is(t, "of a way", ids(a.Formed(InMetamorphic)), "ruby spinel")
	is(t, "of another", ids(a.Formed(ByLife)), "")
	is(t, "its name", ByWeather.String(), "By weather and sediment")
}

// FR-081: a place whose source gives no position is refused and so is whatever else would put
// on the map or in a sentence what no source says.
func TestWhatIsRefused(t *testing.T) {
	t.Parallel()
	for name, spoil := range map[string]func(p []Place, s []Stone){
		"no position":                func(p []Place, _ []Stone) { p[0].At = nil },
		"a position of nought":       func(p []Place, _ []Stone) { p[0].At = at(0, 0) },
		"too far east":               func(p []Place, _ []Stone) { p[0].At = at(181, 15) },
		"too far west":               func(p []Place, _ []Stone) { p[0].At = at(-181, 15) },
		"too far north":              func(p []Place, _ []Stone) { p[0].At = at(55, 91) },
		"too far south":              func(p []Place, _ []Stone) { p[0].At = at(55, -91) },
		"no page gives it":           func(p []Place, _ []Stone) { p[0].Page = "" },
		"no item gives it":           func(p []Place, _ []Stone) { p[1].Item = "" },
		"nobody gives it":            func(p []Place, _ []Stone) { p[0].By = "" },
		"in no country":              func(p []Place, _ []Stone) { p[0].Country = "Atlantis" },
		"outside its country":        func(p []Place, _ []Stone) { p[0].At = at(49.2, 15) },
		"two with one key":           func(p []Place, _ []Stone) { p[0].Key = "mine" },
		"nothing told of a place":    func(_ []Place, s []Stone) { s[1].Found = s[1].Found[:1] },
		"a stone at no place":        func(_ []Place, s []Stone) { s[0].Found[0].Place = "nowhere" },
		"a place without a source":   func(_ []Place, s []Stone) { s[0].Found[0].Told = nil },
		"a sentence of no revision":  func(_ []Place, s []Stone) { s[0].Found[0].Told[0].Revision = 0 },
		"no words":                   func(_ []Place, s []Stone) { s[0].Found[0].Told[0].Text = "" },
		"a sentence of two sources":  func(_ []Place, s []Stone) { s[1].Found[0].Told[0].Article, s[1].Found[0].Told[0].Revision = "Ruby", 7 },
		"a country that is not":      func(_ []Place, s []Stone) { s[2].Lands[0].Country = "Atlantis" },
		"a country without a source": func(_ []Place, s []Stone) { s[2].Lands[0].Told = Told{Text: "In the east."} },
		"a way that is none":         func(_ []Place, s []Stone) { s[0].Forms[0].Ways = "TX" },
		"no way":                     func(_ []Place, s []Stone) { s[0].Forms[0].Ways = "" },
		"a way without a source":     func(_ []Place, s []Stone) { s[0].Forms[0].Article = "" },
	} {
		places, stones := some()
		spoil(places, stones)
		if a, err := New(places, stones, two()); !errors.Is(err, ErrOrigins) || a != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	places, stones := some()
	places[0].At = at(49.5, 15) // an island off the coast
	if _, err := New(places, stones, two()); err != nil {
		t.Error(err)
	}
}

// FR-102: marks too near to be tapped apart become one, over and over, till none are; every
// mark is in one of them.
func TestMarksTogether(t *testing.T) {
	t.Parallel()
	all := Together([][2]float64{{0, 0}, {100, 0}, {8, 6}, {13, 0}, {100, 30}}, 10)
	is(t, "groups", len(all), 3)
	is(t, "in the first", len(all[0].Of), 3)
	is(t, "its middle", all[0].X*3+all[0].Y*3, 21+6)
	is(t, "none", len(Together(nil, 10)), 0)
	// A group that has moved may come near another one.
	chain := Together([][2]float64{{0, 0}, {14, 0}, {9, 0}}, 10)
	is(t, "a chain", len(chain), 1)
	is(t, "all of it", len(chain[0].Of), 3)
}

// A stone of which nothing is told has no page on where it is found; one place, one country or one
// way of forming is enough for it.
func TestWhetherAnythingIsTold(t *testing.T) {
	t.Parallel()
	is(t, "nothing", (&Stone{ID: "ruby", FormsOf: "corundum"}).Any(), false)
	is(t, "a place", (&Stone{Found: make([]Found, 1)}).Any(), true)
	is(t, "a country", (&Stone{Lands: make([]Land, 1)}).Any(), true)
	is(t, "how it forms", (&Stone{Forms: make([]Formed, 1)}).Any(), true)
}
