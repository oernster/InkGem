package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/letters"

	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/origins"
)

// Leads is what a row of a list of origins opens.
type Leads int

const (
	ToStone Leads = iota
	ToPlace
	ToCountry
)

// OriginsRow is one line of such a list; At is what it opens: a stone's place among the atlas's,
// a place's or a country's on the map. Short says less than Under, for where that has no room;
// empty where it always has.
type OriginsRow struct {
	Name, Under, Short string
	At                 int
}

// OriginsList is a list of gemstones, of places or of countries. Chosen is the row last looked
// at.
type OriginsList struct {
	View   OriginsView
	To     Leads
	Rows   []OriginsRow
	Chosen int
	// Back is the button to the page the list is of; empty where it is of no one thing.
	Back string
}

// TheOriginsList is the list showing.
func (d *Desk) TheOriginsList() OriginsList {
	at := d.page.Origins
	page := OriginsList{View: at.View}
	last := ""
	switch at.View {
	case OriginsByCountry:
		page.To, page.Rows, last = ToCountry, d.countryRows(), origins.Short(at.Country)
	case OneCountry:
		page.Rows, last = d.countryStones(at.Country), d.originStone().Name
	case EveryPlaceOfStone:
		page.To, page.Rows, page.Back = ToPlace, d.placeRows(d.Origins.PlacesOf(d.Origins.Stone(at.Stone))), d.originStone().Name
	case PlacesNearby:
		const most = 24
		page.To, page.Rows, page.Back = ToPlace, d.placeRows(d.Origins.Near(at.Place, most)), d.originPlace().Name
	case StonesByWay:
		page.Rows, last = d.stoneRows(waysInWords, waysInShort), d.originStone().Name
	case OriginsByStone:
		page.Rows, last = d.stoneRows(d.placesInWords, d.placesInWords), d.originStone().Name
	default:
		page.To = ToPlace
		var all []*origins.Place
		for i := range d.Origins.Places {
			all = append(all, &d.Origins.Places[i])
		}
		page.Rows = inOrder(d.placeRows(all))
		if p := d.originPlace(); p != nil {
			last = p.Name
		}
	}
	page.Chosen = max(0, slices.IndexFunc(page.Rows, func(r OriginsRow) bool { return r.Name == last }))
	return page
}

func inOrder(rows []OriginsRow) []OriginsRow {
	slices.SortStableFunc(rows, func(x, y OriginsRow) int { return strings.Compare(letters.Fold(x.Name), letters.Fold(y.Name)) })
	return rows
}

func (d *Desk) placeRows(of []*origins.Place) (out []OriginsRow) {
	for _, p := range of {
		out = append(out, OriginsRow{Name: p.Name, Under: origins.Short(p.Country) + ", " + several(len(d.Origins.At(p.Key)), "gemstone"), At: d.numberOfPlace(p)})
	}
	return out
}

func (d *Desk) stoneRows(says, short func(*origins.Stone) string) (out []OriginsRow) {
	for i := range d.Origins.Stones {
		s := &d.Origins.Stones[i]
		stone := d.Stones.Stone(s.ID)
		out = append(out, OriginsRow{Name: stone.Name, Under: says(s), Short: short(s), At: d.numbered(stone)})
	}
	return inOrder(out)
}

// placesInWords is how many places a gemstone has, else how many countries, else that neither
// is known.
func (d *Desk) placesInWords(s *origins.Stone) string {
	only := len(d.Origins.OnlyIn(s))
	switch {
	case len(s.Found) > 0:
		return several(len(s.Found), "place")
	case only == 1:
		return "1 country, no place"
	case only > 0:
		return fmt.Sprintf("%d countries, no place", only)
	}
	return atlas.NotKnown
}

// waysInWords are the ways a gemstone forms.
func waysInWords(s *origins.Stone) string {
	var out []string
	for i, w := range s.Ways() {
		name := w.String()
		if i > 0 {
			name = gems.Within(name)
		}
		out = append(out, name)
	}
	if len(out) == 0 {
		return atlas.NotKnown
	}
	return strings.Join(out, ", ")
}

// waysInShort names the first of them and counts the others.
func waysInShort(s *origins.Stone) string {
	ways := s.Ways()
	if len(ways) < 2 {
		return waysInWords(s)
	}
	return ways[0].String() + " and " + several(len(ways)-1, "other way")
}

func (d *Desk) countryRows() (out []OriginsRow) {
	counts, places := d.Origins.Counts(), map[string]int{}
	for _, p := range d.Origins.Places {
		places[p.Country]++
	}
	for i, c := range d.Origins.Map.Countries {
		if counts[c.Name] == 0 {
			continue
		}
		under := several(counts[c.Name], "gemstone") + ", no place"
		if n := places[c.Name]; n > 0 {
			under = several(counts[c.Name], "gemstone") + ", " + several(n, "place")
		}
		out = append(out, OriginsRow{Name: origins.Short(c.Name), Under: under, At: i})
	}
	return inOrder(out)
}

// countryStones are the gemstones named for a country, each with its places there.
func (d *Desk) countryStones(country string) (out []OriginsRow) {
	for _, s := range d.Origins.In(country) {
		var there []string
		for _, p := range d.Origins.PlacesOf(s) {
			if p.Country == country {
				there = append(there, p.Name)
			}
		}
		under := "the country alone is named"
		const all = 2 // as many as there is room to name
		switch {
		case len(there) > all:
			under = fmt.Sprintf("%s and %d more", there[0], len(there)-1)
		case len(there) > 0:
			under = atlas.InARow(there)
		}
		stone := d.Stones.Stone(s.ID)
		out = append(out, OriginsRow{Name: stone.Name, Under: under, Short: several(len(there), "place"), At: d.numbered(stone)})
	}
	return inOrder(out)
}

// OriginsSaid is what the sources say, word for word, each sentence with its article's revision
// and each fact with its item (FR-081, FR-103). Back is the button to the page it is of.
type OriginsSaid struct {
	View   OriginsView
	Groups []atlas.Group
	Back   string
}

// TheOriginsSaid is that page for the gemstone, the place or the way showing.
func (d *Desk) TheOriginsSaid() OriginsSaid {
	at := d.page.Origins
	page := OriginsSaid{View: at.View}
	add := func(title string, of ...origins.Told) {
		group := atlas.Group{Title: title}
		for _, t := range of {
			group.Rows = append(group.Rows, atlas.Plain(fromOf(t), wordsOf(t)))
		}
		page.Groups = append(page.Groups, group)
	}
	unknown := func(title, what string) {
		page.Groups = append(page.Groups, atlas.Group{Title: title, Rows: []atlas.Row{atlas.Plain(what, atlas.NotKnown)}})
	}
	switch at.View {
	case PlaceSaid:
		page.Back = d.originPlace().Name
		for _, s := range d.Origins.At(at.Place) {
			add(d.Stones.Stone(s.ID).Name, s.Of(at.Place)...)
		}
	case StoneSaid:
		page.Back = d.originStone().Name
		s := d.Origins.Stone(at.Stone)
		for _, p := range d.Origins.PlacesOf(s) {
			add(inCountry(p), s.Of(p.Key)...)
		}
		for _, l := range s.Lands {
			add(origins.Short(l.Country), l.Told)
		}
		if len(page.Groups) == 0 {
			unknown(page.Back, "No article names a place or a country.")
		}
	case OneForming:
		for _, s := range d.Origins.Formed(at.Way) {
			add(d.formedName(s), s.By(at.Way)...)
		}
	default:
		for i := range d.Origins.Stones {
			s := &d.Origins.Stones[i]
			if len(s.Forms) == 0 {
				unknown(d.Stones.Stone(s.ID).Name, "No article says how it forms.")
				continue
			}
			var of []origins.Told
			for _, f := range s.Forms {
				of = append(of, f.Told)
			}
			add(d.formedName(s), of...)
			last := &page.Groups[len(page.Groups)-1]
			last.Rows = append([]atlas.Row{{Label: waysInWords(s), Head: true}}, last.Rows...)
		}
	}
	return page
}

// formedName is a gemstone's name with the mineral whose article says how it forms, where that
// is not its own.
func (d *Desk) formedName(s *origins.Stone) string {
	name := d.Stones.Stone(s.ID).Name
	if s.FormsOf != "" {
		name += ", as " + gems.Within(d.Stones.Stone(s.FormsOf).Name)
	}
	return name
}
