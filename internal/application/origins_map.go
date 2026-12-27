package application

import (
	"remarkablepro-common/domain/geography"

	"inkgem/internal/domain/origins"
)

// world is the part of the globe the maps show: gemstones are named for no place south of it.
var world = geography.Extent{West: -180, South: -56, East: 180, North: 77, Squeeze: 1, MostZoom: 10}

// placeZoom is how close the map of a place opens.
const placeZoom = 4

// Caveat is what every page with a map says (FR-101).
const Caveat = "A map tells nothing of where one stone came from."

// Shade is what a country on a map is filled for.
type Shade int

const (
	Unnamed Shade = iota
	// Few, Many and Most are how many gemstones are named for it.
	Few
	Many
	Most
	// WithPlace has a place on the map; WithoutPlace is named and no place in it is.
	WithPlace
	WithoutPlace
)

// From how many gemstones on a country has the shade.
const (
	fromMany = 10
	fromMost = 25
)

func shadeOf(gemstones int) Shade {
	switch {
	case gemstones >= fromMost:
		return Most
	case gemstones >= fromMany:
		return Many
	}
	return Few
}

// OriginsChart is a map with places on it. Every place has a position: the atlas holds no
// other.
type OriginsChart struct {
	*origins.Map
	Shades map[string]Shade
	Places []*origins.Place
	// Of is the place the map is about; nil for none.
	Of   *origins.Place
	View geography.View
	// Caveat stands on the page of every map.
	Caveat string
}

// On is the map drawn so large, seen from so many steps farther off.
func (c OriginsChart) On(wide, tall, farther int) geography.Frame {
	v := c.View
	v.Zoom = max(0, v.Zoom-farther)
	return world.On(v, wide, tall)
}

// chartOfAll has every place and each country by how many gemstones are named for it.
func (d *Desk) chartOfAll() OriginsChart {
	c := OriginsChart{Map: d.Origins.Map, Shades: map[string]Shade{}, View: world.Whole(), Caveat: Caveat}
	for name, n := range d.Origins.Counts() {
		c.Shades[name] = shadeOf(n)
	}
	for i := range d.Origins.Places {
		c.Places = append(c.Places, &d.Origins.Places[i])
	}
	return c
}

// chartOf has the places and the countries of one gemstone.
func (d *Desk) chartOf(s *origins.Stone) OriginsChart {
	c := OriginsChart{Map: d.Origins.Map, Shades: map[string]Shade{}, View: world.Whole(), Caveat: Caveat, Places: d.Origins.PlacesOf(s)}
	for _, name := range d.Origins.CountriesOf(s) {
		c.Shades[name] = WithPlace
	}
	for _, name := range d.Origins.OnlyIn(s) {
		c.Shades[name] = WithoutPlace
	}
	return c
}

// chartRound has a place in its middle among all the others.
func (d *Desk) chartRound(p *origins.Place) OriginsChart {
	c := OriginsChart{Map: d.Origins.Map, Shades: map[string]Shade{p.Country: WithPlace}, Of: p, Caveat: Caveat}
	c.View = geography.View{Middle: *p.At, Zoom: placeZoom + d.page.Origins.Nearer}
	for i := range d.Origins.Places {
		if o := &d.Origins.Places[i]; o != p {
			c.Places = append(c.Places, o)
		}
	}
	return c
}

// MapPage is a map alone, as close as the reader has gone (FR-102). Back is the button to the
// page it is of.
type MapPage struct {
	Chart         OriginsChart
	Back          string
	Alone         bool
	Closer, Wider bool // that there is more to go
}

// TheMap is that page.
func (d *Desk) TheMap() MapPage {
	at := d.page.Origins
	page := MapPage{Chart: d.chartOfAll(), Back: "All the world", Alone: at.Alone, Closer: at.Map.Zoom < world.MostZoom, Wider: at.Map.Zoom > 0}
	if at.Alone {
		page.Chart, page.Back = d.chartOf(d.Origins.Stone(at.Stone)), d.originStone().Name
	}
	page.Chart.View = at.Map
	return page
}

// SeeCloser opens the map of the page showing one step closer about a spot.
func (d *Desk) SeeCloser(about geography.Place) {
	d.page.Origins.Alone = d.page.Origins.View == PlacesOfStone
	d.page.Origins.Map = world.Usable(geography.View{Middle: about, Zoom: 1})
	d.SeeOrigins(CloserMap)
}

// Closer opens it about the middle of the places on the page showing.
func (d *Desk) Closer() {
	c := d.chartOfAll()
	if d.page.Origins.View == PlacesOfStone {
		c = d.chartOf(d.Origins.Stone(d.page.Origins.Stone))
	}
	if len(c.Places) == 0 {
		d.SeeCloser(world.Whole().Middle)
		return
	}
	d.SeeCloser(middleOf(c.Places))
}

func middleOf(all []*origins.Place) (mid geography.Place) {
	n := float64(len(all))
	for _, p := range all {
		mid.Lon, mid.Lat = mid.Lon+p.At.Lon/n, mid.Lat+p.At.Lat/n
	}
	return mid
}

// MapNearer goes so many steps closer, wider where by is less than nought; MapTo has a spot
// in the middle.
func (d *Desk) MapNearer(by int) {
	d.page.Origins.Map, _ = world.Zoomed(d.page.Origins.Map, by, d.page.Origins.Map.Middle)
}

func (d *Desk) MapTo(spot geography.Place) { d.page.Origins.Map.Middle = spot }

// Part shows some places of a map so large that they stand apart, on a map so wide and tall
// (FR-102). On a map that is as close as can be it opens the first of them.
func (d *Desk) Part(of []*origins.Place, wide, tall int) {
	if at := d.page.Origins; at.View == CloserMap && at.Map.Zoom == world.MostZoom {
		d.OpenPlaceNamed(of[0].Key)
		return
	}
	const edge = 0.25 // of the way across, left free round them
	mid := middleOf(of)
	west, east, south, north := mid.Lon, mid.Lon, mid.Lat, mid.Lat
	for _, p := range of {
		west, east, south, north = min(west, p.At.Lon), max(east, p.At.Lon), min(south, p.At.Lat), max(north, p.At.Lat)
	}
	x, y := (east-west)*edge, (north-south)*edge
	w, s := geography.Place{Lon: west - x, Lat: south - y}.Units()
	e, n := geography.Place{Lon: east + x, Lat: north + y}.Units()
	closer := world.Round(geography.Box{West: w, South: s, East: e, North: n}, wide, tall)
	switch d.page.Origins.View {
	case OnePlace:
		d.page.Origins.Alone = false
	case PlacesOfStone:
		d.page.Origins.Alone = true
	case CloserMap:
		closer.Zoom = max(closer.Zoom, d.page.Origins.Map.Zoom+1)
	}
	d.page.Origins.Map = closer
	d.SeeOrigins(CloserMap)
}

// PlaceNearer brings the map round a place so many steps closer.
func (d *Desk) PlaceNearer(by int) {
	at := &d.page.Origins
	at.Nearer = max(-placeZoom, min(at.Nearer+by, world.MostZoom-placeZoom))
}

// CountryOnMap shows all of the country showing on the map.
func (d *Desk) CountryOnMap(wide, tall int) {
	d.page.Origins.Alone = false
	d.page.Origins.Map = world.Round(d.Origins.Map.Country(d.page.Origins.Country).Box, wide, tall)
	d.SeeOrigins(CloserMap)
}
