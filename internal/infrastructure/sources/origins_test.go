package sources

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/geography"
	"remarkablepro-common/infrastructure/pinned"
	"remarkablepro-common/infrastructure/rings"

	"inkgem/internal/domain/origins"
)

const (
	twoLands = `{"features": [
{"properties": {"ADMIN": "Eastland", "WIKIDATAID": "Q10"}, "geometry": {"type": "Polygon", "coordinates": [[[50, 10], [60, 10], [60, 20], [50, 20], [50, 10]]]}},
{"properties": {"ADMIN": "Greenland", "WIKIDATAID": "Q11"}, "geometry": {"type": "MultiPolygon", "coordinates": [[[[10, 10], [20, 10], [20, 20], [10, 20], [10, 10]]]]}}]}`
	itsItem = `{"Claims": {"P625": [{"Mainsnak": {}}, {"Mainsnak": {"Datavalue": {"Value": {"longitude": 1, "latitude": 1}}}}, {"Mainsnak": {"Datavalue": {"Value": {"longitude": 15.01, "latitude": 15}}}}],
"P17": [{"Mainsnak": {"Datavalue": {"Value": {"id": "Q12"}}}}], "P1056": [{"Mainsnak": {"Datavalue": {"Value": {"id": "Q9"}}}}]}}`
)

// asWritten is a place that Wikipedia gives and one that Wikidata does, with what is told there.
func asWritten() WrittenOrigins {
	said := origins.Told{Text: "On a hill.", Article: "Ruby", Revision: 7}
	return WrittenOrigins{
		Places: []origins.Place{
			{Key: "hill", Name: "Hill", Country: "Eastland", At: &geography.Place{Lon: 55, Lat: 15}, By: origins.Wikipedia, Page: "Hill"},
			{Key: "mine", Name: "Mine", Country: "Greenland", At: &geography.Place{Lon: 15, Lat: 15}, By: origins.Wikidata, Item: "Q1"},
		},
		Stones: []origins.Stone{{
			ID: "ruby", Found: []origins.Found{{Place: "hill", Told: []origins.Told{said}}, {Place: "mine", Told: []origins.Told{{Text: "Product: ruby.", Item: "Q1", Property: "P1056", Value: "Q9"}}}},
			Lands: []origins.Land{{Country: "Eastland", Told: said}},
			Forms: []origins.Formed{{Told: origins.Told{Text: "In marble.", Article: "Ruby", Revision: 7}, Ways: "T"}, {Told: origins.Told{Text: "In marble.", Article: "Ruby", Revision: 8}, Ways: "T"}},
		}},
	}
}

func asGiven(t *testing.T) Given {
	t.Helper()
	var e Entity
	if err := json.Unmarshal([]byte(itsItem), &e); err != nil {
		t.Fatal(err)
	}
	return Given{
		Positions: Positions{"Hill": {Lon: 55.01, Lat: 15}}, Items: map[string]Entity{"Q1": e},
		Countries: map[string]string{"Eastland": "Q10", "Greenland": "Q11", "Denmark": "Q12"},
	}
}

// FR-081, FR-103: every sentence is looked for once in the revision it is from; the pages and the
// items asked for are those that a place, a country or a fact rests on.
func TestWhatIsAskedOfTheOrigins(t *testing.T) {
	t.Parallel()
	in := asWritten()
	all := in.Passages()
	if p := all["Ruby at 7"]; len(all) != 2 || p.Article != "Ruby" || p.Revision != 7 || !slices.Equal(p.Sentences, []string{"On a hill.", "In marble."}) {
		t.Errorf("%+v", all)
	}
	if got := in.Pages(); !slices.Equal(got, []string{"Hill"}) {
		t.Errorf("pages %v", got)
	}
	if got := in.Items(); !slices.Equal(got, []string{"Q1"}) {
		t.Errorf("items %v", got)
	}
}

// FR-081: a place stands where its source has it and in the country its item names; a fact is
// what its item says. What is otherwise is refused, each fault by name.
func TestOriginsAreHeldToTheirSources(t *testing.T) {
	t.Parallel()
	if err := asWritten().Held(asGiven(t)); err != nil {
		t.Error(err)
	}
	for says, spoil := range map[string]func(in *WrittenOrigins, by *Given){
		"Hill has":       func(_ *WrittenOrigins, by *Given) { delete(by.Positions, "Hill") },
		"Hill has &{55":  func(_ *WrittenOrigins, by *Given) { by.Positions["Hill"] = geography.Place{Lon: 55, Lat: 16} },
		"Hill has <nil>": func(in *WrittenOrigins, _ *Given) { in.Places[0].At = nil },
		"Mine has &{15":  func(in *WrittenOrigins, _ *Given) { in.Places[1].At = &geography.Place{Lon: 15, Lat: 16} },
		"Mine has":       func(_ *WrittenOrigins, by *Given) { delete(by.Items, "Q1") },
		"its item names": func(in *WrittenOrigins, _ *Given) { in.Places[1].Country = "Eastland" },
		"P1056 of Q1":    func(in *WrittenOrigins, _ *Given) { in.Stones[0].Found[1].Told[0].Value = "Q8" },
	} {
		in, by := asWritten(), asGiven(t)
		spoil(&in, &by)
		if err := in.Held(by); !errors.Is(err, ErrOrigin) || !strings.Contains(err.Error(), says) {
			t.Errorf("%s: %v", says, err)
		}
	}
}

// FR-081: a title that leads to another has the position of that one; one without a position is
// left out.
func TestWherePagesAre(t *testing.T) {
	t.Parallel()
	var got Located
	err := json.Unmarshal([]byte(`{"query": {"normalized": [{"from": "a_town", "to": "A town"}], "redirects": [{"from": "A town", "to": "Town"}],
"pages": [{"title": "Town", "coordinates": [{"lat": 2, "lon": 3}]}, {"title": "Nowhere"}]}}`), &got)
	if err != nil {
		t.Fatal(err)
	}
	all := Positions{}
	got.Into(all, []string{"a_town", "Nowhere", "Unasked"})
	if len(all) != 1 || all["a_town"] != (geography.Place{Lon: 3, Lat: 2}) {
		t.Errorf("%v", all)
	}
}

// FR-081: the map is Natural Earth's file and no other version of it.
func TestTheBordersOfTheMap(t *testing.T) {
	t.Parallel()
	file := func(words string) rings.File {
		return rings.File{Name: "borders", Sum: pinned.Sum([]byte(words)), Body: []byte(words)}
	}
	on, items, err := Borders(file(twoLands))
	if err != nil || len(on.Rings) != 2 || len(on.Countries) != 2 || on.Countries[1].Name != "Greenland" || items["Eastland"] != "Q10" {
		t.Fatalf("%+v, %v, %v", on, items, err)
	}
	if box := on.Countries[0].Box; box.West != 50*geography.UnitsPerDegree || box.North != 20*geography.UnitsPerDegree {
		t.Errorf("Eastland is in %v", box)
	}
	other := file(twoLands)
	other.Body = append(other.Body, ' ')
	broken := strings.Replace(twoLands, "[[[50, 10]", `[[["x", 10]`, 1)
	for name, f := range map[string]rings.File{"another version": other, "no borders": file(broken)} {
		if _, _, err := Borders(f); err == nil {
			t.Errorf("%s is taken", name)
		}
	}
}
