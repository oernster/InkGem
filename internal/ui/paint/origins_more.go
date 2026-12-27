package paint

import (
	"fmt"
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkgem/internal/application"
	"inkgem/internal/ui/theme"
)

// OriginsPlace draws one place with the gemstones named for it (FR-102).
func (p *Painter) OriginsPlace(h worded.Head, of application.PlacePage) atlas.Drawn {
	const between = 22
	s, at := p.head(h), p.g.Origins.Place
	m := mapIn(at.Map, of.Chart, at.Farther)
	s.lands(m, theme.Sea, theme.Black)
	s.callOut(m, s.marks(m))
	s.Outline(m.r, mapEdge, theme.Black)
	s.Spot(m.r, TapOriginsMap, 0)

	both, px := of.Second.Text != "", quotePx
	tall := func() int {
		out := s.tallOf(of.First, at.Said.Dx(), px)
		if both {
			out += between + s.tallOf(of.Second, at.Said.Dx(), px)
		}
		return out
	}
	for ; tall() > at.Said.Dy() && (both || px > quoteLeast); px-- {
		if px == quoteLeast { // the second is on the page of what the sources say
			both, px = false, quotePx+1
		}
	}
	r := at.Said
	r.Max.Y = r.Min.Y + s.tallOf(of.First, r.Dx(), px)
	y := s.quoted(r, of.First, px)
	if both {
		s.quoted(image.Rect(r.Min.X, y+between, r.Max.X, at.Said.Max.Y+px), of.Second, px)
	}
	s.Barred(at.Bar, of.Title)
	tiles := at.Tiles
	if len(of.Of) <= len(at.Few) {
		tiles = at.Few
	}
	p.originStones(s, of.Of, tiles)
	s.caveat(of.Chart.Caveat, at.CareY)
	buttons := []atlas.Button{{Label: closer, Act: PlaceNearer, At: 1, Idle: !of.Closer}, {Label: wider, Act: PlaceNearer, At: -1, Idle: !of.Wider},
		originsTo("Places nearby", application.PlacesNearby), originsTo(anyPlace, application.AnyPlace), originsTo(sourcesSay, application.PlaceSaid)}
	s.Pressed(p.g.Along(len(buttons)), buttons...)
	return s.Finish(h)
}

// originStones draws the whole photograph of each gemstone over its name; a tap opens where it is
// found.
func (p *Painter) originStones(s *sheet, of []application.GemstoneTile, boxes []image.Rectangle) {
	const words, inside = 72, 6
	shown := make([]atlas.Shown, len(of))
	for i, tile := range of {
		r := boxes[i].Inset(inside)
		r.Min.Y, r.Max.Y = boxes[i].Min.Y, boxes[i].Max.Y-words
		shown[i] = s.likeness(tile.Likeness, r)
	}
	s.Photographs(p.photographs, true, false, shown...)
	for i, tile := range of {
		r := boxes[i]
		s.InTwo(tile.Name, image.Pt(r.Min.X+r.Dx()/2, r.Max.Y-words/2), r.Dx(), atlas.LeastPx, canvas.Sans, canvas.Middle)
		s.Spot(r, OpenOriginOf, tile.At)
	}
}

// OriginsMap draws a map alone, as close as the reader has gone (FR-102).
func (p *Painter) OriginsMap(h worded.Head, of application.MapPage) atlas.Drawn {
	const namedFrom = 3 // the names of the places have room from this close
	s, at := p.head(h), p.g.Origins
	m := mapIn(at.Closer, of.Chart, 0)
	s.lands(m, theme.NoGemstones, theme.Border)
	if marks := s.marks(m); of.Alone || of.Chart.View.Zoom >= namedFrom {
		s.callOut(m, marks)
	}
	s.Outline(m.r, mapEdge, theme.Black)
	s.Spot(m.r, TapOriginsMap, 0)
	s.caveat(of.Chart.Caveat, at.CareY)
	back := application.WorldOfPlaces
	if of.Alone {
		back = application.PlacesOfStone
	}
	buttons := []atlas.Button{{Label: closer, Act: MapNearer, At: 1, Idle: !of.Closer}, {Label: wider, Act: MapNearer, At: -1, Idle: !of.Wider}, originsTo(of.Back, back), originsTo(anyPlace, application.AnyPlace)}
	s.Pressed(p.g.Along(len(buttons)), buttons...)
	return s.Finish(h)
}

// opens are what a row of each sort of list asks for.
var opens = map[application.Leads]atlas.Act{application.ToStone: OpenOriginOf, application.ToPlace: OpenPlace, application.ToCountry: OpenCountry}

// OriginsList draws a page of a list of gemstones, of places or of countries, the one that has
// the row last looked at where page is less than nought.
func (p *Painter) OriginsList(h worded.Head, of application.OriginsList, page int) atlas.Drawn {
	const px, underPx, nameDown, underDown, ruleUp = 36, atlas.LeastPx, 34, 67, 3
	s, cells := p.head(h), p.g.Origins.Cells
	turn := atlas.PlaceIn(len(of.Rows), len(cells), page, of.Chosen)
	for i, row := range of.Rows[turn.From:turn.To] {
		r := cells[i]
		hand, under := canvas.SansBold, row.Under
		if s.WidthOf(row.Name, atlas.LeastPx, hand) > r.Dx() {
			hand = canvas.Sans
		}
		if row.Short != "" && s.WidthOf(under, underPx, canvas.Sans) > r.Dx() {
			under = row.Short
		}
		s.Shrunk(row.Name, image.Pt(r.Min.X, r.Min.Y+nameDown), r.Dx(), hand, canvas.Start, px, atlas.LeastPx)
		s.Label(under, image.Pt(r.Min.X, r.Min.Y+underDown), r.Dx(), underPx, canvas.Sans, canvas.Start)
		s.Ruled(r.Min.X, r.Max.X, r.Max.Y-ruleUp)
		s.Spot(r, opens[of.To], row.At)
	}
	s.Turning(turn, leading(of)...)
	return s.Finish(h)
}

// leading are the buttons of a list, those that lead to where it is from or to another.
func leading(of application.OriginsList) []atlas.Button {
	stones, countries, places := originsTo("By gemstone", application.OriginsByStone), originsTo("By country", application.OriginsByCountry), originsTo(anyPlace, application.AnyPlace)
	switch of.View {
	case application.OriginsByStone:
		return []atlas.Button{countries, places}
	case application.OriginsByCountry:
		return []atlas.Button{stones, places}
	case application.OneCountry:
		return []atlas.Button{countries, {Label: "On the map", Act: CountryOnMap}}
	case application.EveryPlaceOfStone:
		return []atlas.Button{originsTo(of.Back, application.PlacesOfStone), originsTo(sourcesSay, application.StoneSaid)}
	case application.PlacesNearby:
		return []atlas.Button{originsTo(of.Back, application.OnePlace), places}
	case application.StonesByWay:
		return []atlas.Button{originsTo("The nine ways", application.HowTheyForm), originsTo("What the articles say", application.EveryWaySaid)}
	}
	return []atlas.Button{stones, countries}
}

// OriginsWays draws the nine ways gemstones form (FR-103).
func (p *Painter) OriginsWays(h worded.Head, of []application.WayRow) atlas.Drawn {
	s, at := p.head(h), p.g.Origins.Forming
	s.ground(at.Drawing)
	for i, row := range of {
		s.way(at.Ways[i], i, row)
	}
	buttons := []atlas.Button{originsTo("The gemstones", application.StonesByWay), originsTo("What the articles say", application.EveryWaySaid), originsTo(worldMap, application.WorldOfPlaces)}
	s.Pressed(p.g.Along(len(buttons)), buttons...)
	return s.Finish(h)
}

// way draws one of them beside its number: its name, some gemstones of it and how many there
// are.
func (s *sheet) way(r image.Rectangle, i int, of application.WayRow) {
	const px, somePx, countPx, disc, discX, words, inside = 36, atlas.AxisPx, atlas.KeyPx, 28, 32, 76, 10
	mid := r.Min.Y + r.Dy()/2
	s.numbered(float64(r.Min.X+discX), float64(mid), disc, i, theme.Ways[i])
	name, some, count := image.Pt(r.Min.X+words, mid-8), image.Pt(r.Min.X+words, mid+36), image.Pt(r.Max.X-inside, mid-8)
	room, most := r.Dx()-words-inside, 3
	if !s.g.Wide() {
		const second, down = 660, 13
		name.Y, count.Y, some = mid+down, mid+down, image.Pt(r.Min.X+second, mid+down)
		room, most = r.Dx()-second-words, len(of.Some)
	}
	s.Label(of.Way.String(), name, r.Dx(), px, canvas.SansBold, canvas.Start)
	s.Label(s.fewer(of.Some[:min(most, len(of.Some))], room, somePx), some, room, somePx, canvas.Sans, canvas.Start)
	s.Label(fmt.Sprint(of.Count), count, r.Dx(), countPx, canvas.SansBold, canvas.End)
	s.Ruled(r.Min.X, r.Max.X, r.Max.Y-2)
	s.Spot(r, OpenForming, int(of.Way))
}

// fewer are as many names in a row as room holds.
func (s *sheet) fewer(names []string, room, px int) string {
	out := ""
	for i, n := range names {
		if i > 0 {
			n = out + ", " + n
		}
		if s.WidthOf(n, px, canvas.Sans) > room {
			break
		}
		out = n
	}
	return out
}

// originsTile draws the subject's tile: where one gemstone is found, small. Each place has its
// own mark, with no number: there is no room for one that could be read.
func (p *Painter) originsTile(s *sheet, r image.Rectangle, of application.OriginsTile) {
	const mark, size = 6, 0.4
	m := mapIn(tileMap(r), of.Chart, 0)
	m.size = size
	s.lands(m, theme.NoGemstones, theme.Border)
	for _, place := range m.Places {
		x, y := m.at(*place.At)
		s.Polygon([][2]float64{{x, y - mark}, {x + mark, y}, {x, y + mark}, {x - mark, y}}, theme.Mark)
	}
	s.Outline(m.r, tileEdge, theme.Black)
}

// tileMap is the part of r that a map of the world fills, in its middle.
func tileMap(r image.Rectangle) image.Rectangle {
	const across, high = 360, 133
	if tall := r.Dx() * high / across; tall < r.Dy() {
		r.Min.Y += (r.Dy() - tall) / 2
		r.Max.Y = r.Min.Y + tall
		return r
	}
	wide := r.Dy() * across / high
	r.Min.X += (r.Dx() - wide) / 2
	r.Max.X = r.Min.X + wide
	return r
}
