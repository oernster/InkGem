package sources

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"remarkablepro-common/domain/geography"
	"remarkablepro-common/domain/passage"
	"remarkablepro-common/infrastructure/pinned"
	"remarkablepro-common/infrastructure/rings"

	"inkgem/internal/domain/origins"
)

// ErrOrigin is something written down of a place or a stone that its source does not say.
var ErrOrigin = errors.New("not what the source of it has")

// WrittenOrigins is what is kept by hand of where the gemstones are found and how they form,
// with the file the map is made from.
type WrittenOrigins struct {
	Borders pinned.Source
	Places  []origins.Place
	Stones  []origins.Stone
}

// Told is everything the sources are said to say.
func (in WrittenOrigins) Told() (out []origins.Told) {
	for _, s := range in.Stones {
		for _, f := range s.Found {
			out = append(out, f.Told...)
		}
		for _, l := range s.Lands {
			out = append(out, l.Told)
		}
		for _, f := range s.Forms {
			out = append(out, f.Told)
		}
	}
	return out
}

// Passages are the sentences by the article and the revision they are from.
func (in WrittenOrigins) Passages() map[string]passage.Passage {
	out := map[string]passage.Passage{}
	for _, t := range in.Told() {
		if t.Fact() {
			continue
		}
		key := fmt.Sprintf("%s at %d", t.Article, t.Revision)
		p := out[key]
		p.Article, p.Revision = t.Article, t.Revision
		if !slices.Contains(p.Sentences, t.Text) {
			p.Sentences = append(p.Sentences, t.Text)
		}
		out[key] = p
	}
	return out
}

// Pages are the titles whose positions Wikipedia gives; Items are those of Wikidata that a
// position, a country or a fact is read from. Each is in there once, in order.
func (in WrittenOrigins) Pages() (out []string) {
	for _, p := range in.Places {
		if p.By == origins.Wikipedia {
			out = append(out, p.Page)
		}
	}
	return once(out)
}

func (in WrittenOrigins) Items() (out []string) {
	for _, p := range in.Places {
		if p.Item != "" {
			out = append(out, p.Item)
		}
	}
	for _, t := range in.Told() {
		if t.Fact() {
			out = append(out, t.Item)
		}
	}
	return once(out)
}

func once(all []string) []string {
	slices.Sort(all)
	return slices.Compact(all)
}

// Entity is an item of Wikidata as its service answers: what is claimed of it, by property.
type Entity struct {
	Claims map[string][]struct {
		Mainsnak struct {
			Datavalue struct{ Value json.RawMessage }
		}
	}
}

// The properties of Wikidata that are read here.
const (
	position   = "P625"
	itsCountry = "P17"
)

// values are what a property of the entity says, those that say nothing left out.
func values[T any](e Entity, property string) (out []T) {
	for _, c := range e.Claims[property] {
		var v T
		if len(c.Mainsnak.Datavalue.Value) > 0 && json.Unmarshal(c.Mainsnak.Datavalue.Value, &v) == nil {
			out = append(out, v)
		}
	}
	return out
}

// items are the items that a property of the entity names.
func (e Entity) items(property string) (out []string) {
	for _, v := range values[struct{ ID string }](e, property) {
		out = append(out, v.ID)
	}
	return out
}

// Positions are where Wikipedia has the subjects of its articles, by title.
type Positions map[string]geography.Place

// Located is its answer when it is asked for those of some titles.
type Located struct {
	Query struct {
		Normalized, Redirects []struct{ From, To string }
		Pages                 []struct {
			Title       string
			Coordinates []struct{ Lat, Lon float64 }
		}
	}
}

// Into puts the position of each of the titles asked for that has one into all.
func (l Located) Into(all Positions, titles []string) {
	at := Positions{}
	for _, p := range l.Query.Pages {
		if len(p.Coordinates) > 0 {
			at[p.Title] = geography.Place{Lon: p.Coordinates[0].Lon, Lat: p.Coordinates[0].Lat}
		}
	}
	for _, t := range titles {
		title := t
		for _, r := range slices.Concat(l.Query.Normalized, l.Query.Redirects) {
			if r.From == title {
				title = r.To
			}
		}
		if p, has := at[title]; has {
			all[t] = p
		}
	}
}

// Given is what the services gave of the places and the facts: the positions by the title
// asked for, the items by their number and the countries' items by their names.
type Given struct {
	Positions Positions
	Items     map[string]Entity
	Countries map[string]string
}

// asFar is how many degrees a place may stand from where its source has it: two entries this
// near are one place. realms are the countries of which others on the map are parts.
const asFar = 0.02

var realms = map[string]string{"Greenland": "Denmark", "French Polynesia": "France", "Faroe Islands": "Denmark", "Cook Islands": "New Zealand"}

// Held holds every place to the position its source gives, to its country and every fact to
// its item. It answers every fault there is.
func (in WrittenOrigins) Held(by Given) (faults error) {
	fail := func(form string, of ...any) {
		faults = errors.Join(faults, fmt.Errorf("%w: "+form, append([]any{ErrOrigin}, of...)...))
	}
	for _, p := range in.Places {
		at, has := by.Positions[p.Page]
		if p.By == origins.Wikidata {
			has = false
			for _, v := range values[struct{ Longitude, Latitude float64 }](by.Items[p.Item], position) {
				if at = (geography.Place{Lon: v.Longitude, Lat: v.Latitude}); near(p, at) {
					has = true
					break
				}
			}
		}
		if !has || !near(p, at) {
			fail("%s has %v, its source %v", p.Name, p.At, at)
		}
		if of := by.Items[p.Item].items(itsCountry); len(of) > 0 && !slices.Contains(of, by.Countries[p.Country]) && !slices.Contains(of, by.Countries[realms[p.Country]]) {
			fail("%s is in %s; its item names %s", p.Name, p.Country, strings.Join(of, ", "))
		}
	}
	for _, t := range in.Told() {
		if t.Fact() && !slices.Contains(by.Items[t.Item].items(t.Property), t.Value) {
			fail("%s of %s is not %s: %q", t.Property, t.Item, t.Value, t.Text)
		}
	}
	return faults
}

func near(p origins.Place, at geography.Place) bool {
	return p.At != nil && math.Abs(p.At.Lon-at.Lon) < asFar && math.Abs(p.At.Lat-at.Lat) < asFar
}

// Borders makes the map from Natural Earth's countries; items are the countries' items of
// Wikidata by their names.
func Borders(from rings.File) (on *origins.Map, items map[string]string, err error) {
	features, err := rings.Features[struct{ Admin, WikidataID string }](from)
	if err != nil {
		return nil, nil, err
	}
	on, items = &origins.Map{}, map[string]string{}
	var table rings.Table
	pieces := make([][]int, len(features))
	for i, f := range features {
		if pieces[i], err = table.Add(f.Geometry); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", f.Properties.Admin, err)
		}
		items[f.Properties.Admin] = f.Properties.WikidataID
	}
	on.Rings = table.Rings()
	for i, f := range features {
		on.Countries = append(on.Countries, origins.Country{Name: f.Properties.Admin, Land: on.Rings.Land(pieces[i])})
	}
	return on, items, nil
}
