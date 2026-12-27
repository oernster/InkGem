package paint

import (
	"cmp"
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"

	"remarkablepro-common/domain/geography"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/plot"

	"inkgem/internal/application"
	"inkgem/internal/domain/origins"
	"inkgem/internal/ui/theme"
)

// Widths of a map's lines: its frame and the borders in it. tileEdge is the frame of the tile's.
const (
	mapEdge   = 4
	tileEdge  = 3
	border    = 2
	slantGap  = 15.6 // from one slanting line to the next, along a row
	slantWide = 3.6  // of one of them, along a row
)

// shadeOf is what a country is filled with.
func shadeOf(s application.Shade) color.RGBA {
	switch s {
	case application.Unnamed:
		return theme.NoGemstones
	case application.Many:
		return theme.Many
	case application.Most:
		return theme.Most
	}
	return theme.Few
}

// drawnMap is a map in its place: r of the frame shows view.
type drawnMap struct {
	application.OriginsChart
	r    image.Rectangle
	view geography.Frame
	size float64 // of its lines against those of a page's
}

func mapIn(r image.Rectangle, of application.OriginsChart, farther int) drawnMap {
	return drawnMap{of, r, of.On(r.Dx(), r.Dy(), farther), 1}
}

// at is where a spot of the globe is in the frame.
func (m drawnMap) at(p geography.Place) (x, y float64) {
	x, y = m.view.Pixel(p)
	return x + float64(m.r.Min.X), y + float64(m.r.Min.Y)
}

// lands draws the countries, each filled for what it is, over the ground; slanting lines go
// across those named without a place.
func (s *sheet) lands(m drawnMap, ground, lines color.RGBA) {
	s.Fill(m.r, ground)
	seen := m.view.Box()
	type land struct {
		*origins.Country
		shape plot.Shape
	}
	var all []land
	slanted := false
	for i := range m.Countries {
		if c := &m.Countries[i]; seen.Meets(c.Box) {
			all = append(all, land{Country: c})
			slanted = slanted || m.Shades[c.Name] == application.WithoutPlace
		}
	}
	canvas.Together(len(all), func(i int) { all[i].shape = plot.Trace(m.Rings, all[i].Rings, m.view, m.r.Min) })
	var mask *image.RGBA // where the lines go
	if slanted {
		mask = image.NewRGBA(m.r)
	}
	const strips = 16
	parts := canvas.Strips(m.r, strips)
	canvas.Together(len(parts), func(i int) {
		b := plot.NewBand(s.Img, parts[i])
		var over *plot.Band
		if slanted {
			over = plot.NewBand(mask, parts[i])
		}
		for _, l := range all {
			shade := m.Shades[l.Name]
			b.Fill(l.shape, shadeOf(shade), image.Rectangle{})
			b.Outline(l.shape, float32(border*m.size))
			if shade == application.WithoutPlace {
				over.Fill(l.shape, theme.Black, image.Rectangle{})
			}
		}
		if slanted {
			slant(s.Img, mask, parts[i], m.size)
		}
		b.Paint(lines)
	})
}

// slant draws black lines at a slant wherever the mask has ink.
func slant(on, mask *image.RGBA, r image.Rectangle, size float64) {
	gap := slantGap * size
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if mask.Pix[mask.PixOffset(x, y)+3] == 0 {
				continue
			}
			ink := slantWide*size/2 + 1 - math.Abs(math.Mod(float64(x+y), gap)-gap/2)
			if ink = min(1, ink); ink <= 0 {
				continue
			}
			at := on.PixOffset(x, y)
			for c := range 3 { // the ink is black
				on.Pix[at+c] = uint8(float64(on.Pix[at+c]) * (1 - ink))
			}
		}
	}
}

// diamond is the mark of a place: it stands on its spot, black round its fill and white round
// that.
func (s *sheet) diamond(x, y, r float64, fill color.RGBA) {
	const white, black = 5, 2
	for _, of := range []struct {
		r   float64
		col color.RGBA
	}{{r + white, theme.White}, {r + black, theme.Black}, {r - black, fill}} {
		s.Polygon([][2]float64{{x, y - of.r}, {x + of.r, y}, {x, y + of.r}, {x - of.r, y}}, of.col)
	}
}

// counted is several places in one: a white disc with how many.
func (s *sheet) counted(x, y, r float64, n, px int) {
	const edge, up, two = 4, 0.36, 10
	hand := canvas.SansBold
	if n >= two { // two figures touch the ring in the heavier hand
		hand, px = canvas.Sans, atlas.LeastPx
	}
	s.Disc(x, y, r+edge/2, theme.Black)
	s.Disc(x, y, r-edge/2, theme.White)
	s.StyledText(strconv.Itoa(n), int(math.Round(x)), int(math.Round(y+up*float64(px))), px, hand, theme.Black, canvas.Middle)
}

// The sizes of the marks of a map that is tapped.
const (
	placeMark = 13 // half as tall as the mark of a place
	otherMark = 10 // as that of one beside the place a map is about
	ownMark   = 24
	several   = 23 // half as wide as the disc of several places
	severalPx = 32
	// Marks nearer than these along both sides are drawn as one: together on a map of the world,
	// besides on the map round a place, where each has its name.
	together = 46
	besides  = 12
	// apart is how near two marks may stand and each be tapped: a tap on one of two nearer than
	// that shows both larger. It is as wide as what answers a tap on one.
	apart = 56
)

// groups are the places on a map with those nearer than near as one. The place the map is
// about is in none of them.
func (m drawnMap) groups(near float64, mark int) []origins.Group {
	in := m.r.Inset(mark + mapEdge)
	var at [][2]float64
	var of []int
	for i, p := range m.Places {
		if x, y := m.at(*p.At); image.Pt(int(x), int(y)).In(in) {
			at, of = append(at, [2]float64{x, y}), append(of, i)
		}
	}
	out := origins.Together(at, near)
	disc := m.r.Inset(several + mapEdge)
	for i := range out {
		g := &out[i]
		for j, n := range g.Of {
			g.Of[j] = of[n]
		}
		if len(g.Of) > 1 { // its disc is wider than a mark
			g.X = min(max(g.X, float64(disc.Min.X)), float64(disc.Max.X))
			g.Y = min(max(g.Y, float64(disc.Min.Y)), float64(disc.Max.Y))
		}
	}
	return out
}

// marksOf are the groups as the map of a page shows them.
func (m drawnMap) marksOf() []origins.Group {
	if m.Of != nil {
		return m.groups(besides, otherMark)
	}
	return m.groups(together, placeMark)
}

// marks draws the places on a map, those too close together as one with their number. The
// place the map is about goes over them. It answers the groups.
func (s *sheet) marks(m drawnMap) []origins.Group {
	size, fill := float64(placeMark), theme.Mark
	if m.Of != nil {
		size, fill = otherMark, theme.White
	}
	all := m.marksOf()
	for _, g := range all {
		if len(g.Of) == 1 {
			s.diamond(g.X, g.Y, size, fill)
			continue
		}
		s.counted(g.X, g.Y, several, len(g.Of), severalPx)
	}
	if m.Of != nil {
		x, y := m.at(*m.Of.At)
		s.diamond(x, y, ownMark, theme.Mark)
	}
	return all
}

// originsMap is where a page has a map that answers a tap and from how many steps farther off
// it is seen.
func (p *Painter) originsMap(v application.OriginsView) (r image.Rectangle, farther int) {
	switch at := p.g.Origins; v {
	case application.PlacesOfStone:
		return at.Stone.Map, 0
	case application.OnePlace:
		return at.Place.Map, at.Place.Farther
	case application.CloserMap:
		return at.Closer, 0
	}
	return p.g.Origins.World.Map, 0
}

// OriginsTapped is what a tap on the map of a page met: the places of the mark nearest to it
// with those of any mark too near that one to be tapped apart, none where there is no mark;
// and the spot of the globe there (FR-102).
func (p *Painter) OriginsTapped(v application.OriginsView, of application.OriginsChart, tap image.Point) (places []*origins.Place, spot geography.Place) {
	r, farther := p.originsMap(v)
	m := mapIn(r, of, farther)
	in := tap.Sub(r.Min)
	spot = m.view.Place(float64(in.X), float64(in.Y))
	if v == application.WorldOfPlaces { // its marks are too small and too many to tap
		return nil, spot
	}
	type mark struct {
		x, y float64
		of   []*origins.Place
	}
	var all []mark
	if m.Of != nil {
		x, y := m.at(*m.Of.At)
		all = append(all, mark{x, y, []*origins.Place{m.Of}})
	}
	for _, g := range m.marksOf() {
		next := mark{x: g.X, y: g.Y}
		for _, n := range g.Of {
			next.of = append(next.of, m.Places[n])
		}
		all = append(all, next)
	}
	from := func(m mark, x, y float64) float64 { return max(math.Abs(m.x-x), math.Abs(m.y-y)) }
	nearest := func(x, y float64) {
		slices.SortStableFunc(all, func(a, b mark) int { return cmp.Compare(from(a, x, y), from(b, x, y)) })
	}
	if nearest(float64(tap.X), float64(tap.Y)); len(all) == 0 || from(all[0], float64(tap.X), float64(tap.Y)) > apart/2 {
		return nil, spot
	}
	met := all[0]
	nearest(met.x, met.y)
	for _, m := range all {
		if from(m, met.x, met.y) < apart {
			places = append(places, m.of...)
		}
	}
	return places, spot
}
