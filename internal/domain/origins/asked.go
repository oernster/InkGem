package origins

import (
	"cmp"
	"math"
	"slices"
	"strings"
)

// At are the gemstones named for a place, in the atlas's order.
func (a *Atlas) At(key string) (out []*Stone) {
	i, has := a.place[key]
	if !has {
		return nil
	}
	for _, s := range a.at[i] {
		out = append(out, &a.Stones[s])
	}
	return out
}

// Of is what is told of a stone at a place; none where it is not named for it.
func (s *Stone) Of(place string) []Told {
	for _, f := range s.Found {
		if f.Place == place {
			return f.Told
		}
	}
	return nil
}

// PlacesOf are the places a stone is named for, by country and then by name.
func (a *Atlas) PlacesOf(s *Stone) (out []*Place) {
	for _, f := range s.Found {
		out = append(out, a.Place(f.Place))
	}
	slices.SortFunc(out, byCountry)
	return out
}

func byCountry(x, y *Place) int {
	return cmp.Or(strings.Compare(Short(x.Country), Short(y.Country)), strings.Compare(x.Name, y.Name))
}

// CountriesOf are the countries a stone is named for, those of its places among them; OnlyIn
// are those named without a place. Both are by name.
func (a *Atlas) CountriesOf(s *Stone) []string {
	var out []string
	for _, p := range a.PlacesOf(s) {
		out = append(out, p.Country)
	}
	for _, l := range s.Lands {
		out = append(out, l.Country)
	}
	slices.SortFunc(out, byShort)
	return slices.Compact(out)
}

func (a *Atlas) OnlyIn(s *Stone) []string {
	placed := map[string]bool{}
	for _, p := range a.PlacesOf(s) {
		placed[p.Country] = true
	}
	return slices.DeleteFunc(a.CountriesOf(s), func(c string) bool { return placed[c] })
}

func byShort(x, y string) int { return strings.Compare(Short(x), Short(y)) }

// In are the gemstones named for a country, in the atlas's order.
func (a *Atlas) In(country string) (out []*Stone) {
	for i := range a.Stones {
		if s := &a.Stones[i]; slices.Contains(a.CountriesOf(s), country) {
			out = append(out, s)
		}
	}
	return out
}

// Counts are how many gemstones are named for each country that has any.
func (a *Atlas) Counts() map[string]int {
	out := map[string]int{}
	for i := range a.Stones {
		for _, c := range a.CountriesOf(&a.Stones[i]) {
			out[c]++
		}
	}
	return out
}

// Named says how many gemstones have a place, how many a country alone and how many neither.
func (a *Atlas) Named() (placed, country, none int) {
	for _, s := range a.Stones {
		switch {
		case len(s.Found) > 0:
			placed++
		case len(s.Lands) > 0:
			country++
		default:
			none++
		}
	}
	return placed, country, none
}

// Near are the places nearest to one, the nearest first, as many as most.
func (a *Atlas) Near(key string, most int) (out []*Place) {
	own := a.Place(key)
	for i := range a.Places {
		if p := &a.Places[i]; p != own {
			out = append(out, p)
		}
	}
	slices.SortStableFunc(out, func(x, y *Place) int { return cmp.Compare(own.apart(x), own.apart(y)) })
	return out[:min(most, len(out))]
}

// apart grows with how far two places are from each other on the globe.
func (p *Place) apart(o *Place) float64 {
	const halfTurn, half = 180, 2
	rad := func(degrees float64) float64 { return degrees * math.Pi / halfTurn }
	up, along := math.Sin(rad(o.At.Lat-p.At.Lat)/half), math.Sin(rad(o.At.Lon-p.At.Lon)/half)
	return up*up + math.Cos(rad(p.At.Lat))*math.Cos(rad(o.At.Lat))*along*along
}

// shorter are the names of countries that people say in fewer words.
var shorter = map[string]string{
	"Democratic Republic of the Congo": "DR Congo", "Republic of Serbia": "Serbia", "United Republic of Tanzania": "Tanzania", "United States of America": "United States",
}

// Short is a country's name as people say it.
func Short(country string) string { return cmp.Or(shorter[country], country) }
