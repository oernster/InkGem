package paint

import (
	"fmt"
	"image"
	"strconv"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkgem/internal/application"
	"inkgem/internal/ui/theme"
)

// What a tap on a page about origins asks for.
const (
	TapOriginsMap atlas.Act = OriginsActs + iota // what is there on the map
	SeeOrigins                                   // the page At
	OriginsCloser                                // the map of the page showing, a page of its own
	MapNearer                                    // the map that is one, so many steps
	PlaceNearer                                  // the map round a place, so many steps
	OpenOriginOf                                 // the one in place At of the atlas's stones
	OpenPlace                                    // the place At
	OpenCountry                                  // the country At
	OpenForming                                  // the way At
	AboutOriginStone
	CountryOnMap
)

// The buttons that several pages have.
const (
	closer      = "Closer"
	wider       = "Wider"
	anyPlace    = "Any place"
	howTheyForm = "How they form"
	worldMap    = "Map of the world"
	sourcesSay  = "Sources"
	readCare    = "Read the map with care"
)

func originsTo(label string, v application.OriginsView) atlas.Button {
	return atlas.Button{Label: label, Act: SeeOrigins, At: int(v)}
}

// OriginsWorld draws the map of every place (FR-081).
func (p *Painter) OriginsWorld(h worded.Head, of application.WorldPage) atlas.Drawn {
	const dot, small, edge = 5, 4, 1
	s, at := p.head(h), p.g.Origins.World
	m := mapIn(at.Map, of.Chart, 0)
	s.lands(m, theme.NoGemstones, theme.Border)
	half := dot
	if !p.g.Wide() {
		half = small
	}
	for _, place := range of.Chart.Places {
		x, y := m.at(*place.At)
		s.dot(image.Pt(int(x), int(y)), half, edge)
	}
	for _, n := range of.Numbers {
		x, y := m.at(n.At)
		s.numberOn(strconv.Itoa(n.Count), image.Pt(int(x), int(y)))
	}
	s.Outline(m.r, mapEdge, theme.Black)
	s.Spot(m.r, TapOriginsMap, 0)
	s.worldKey(of, half, edge)
	countries, ways := "Countries with most gemstones", howTheyForm
	if !p.g.Wide() {
		countries = "Countries with most"
	}
	s.tally(at.Countries, countries, of.Countries[:at.Rows], at.Step, originsTo("", application.OriginsByCountry))
	s.tally(at.Ways, ways, of.Ways[:at.Rows], at.Step, originsTo("", application.HowTheyForm))
	care := append([]string{of.Chart.Caveat}, of.Care...)
	if p.g.Wide() {
		care = []string{of.Chart.Caveat, of.Brief}
	}
	s.care(at.Care, care, at.CarePx, at.CareStep)
	buttons := []atlas.Button{originsTo("By gemstone", application.OriginsByStone), originsTo("By country", application.OriginsByCountry), originsTo(howTheyForm, application.HowTheyForm), {Label: closer, Act: OriginsCloser}}
	if p.g.Wide() {
		buttons = append(buttons, originsTo(anyPlace, application.AnyPlace))
	}
	s.Pressed(p.g.Along(len(buttons)), buttons...)
	return s.Finish(h)
}

// dot is a place on the map of the world: a black square with a white edge.
func (s *sheet) dot(at image.Point, half, edge int) {
	r := image.Rectangle{Min: at, Max: at}.Inset(-half)
	s.Fill(r.Inset(-edge), theme.White)
	s.Fill(r.Inset(edge), theme.Black)
}

// numberOn is a number on a country.
func (s *sheet) numberOn(number string, mid image.Point) {
	const px, side, half, down = atlas.AxisPx, 9, 22, 13
	w := s.WidthOf(number, px, canvas.SansBold)/2 + side
	s.Panel(image.Rect(mid.X-w, mid.Y-half, mid.X+w, mid.Y+half), 0, tileEdge, theme.White, theme.Black)
	s.Label(number, image.Pt(mid.X, mid.Y+down), w+w, px, canvas.SansBold, canvas.Middle)
}

// worldKey says what the marks and the fills of the map of the world stand for.
func (s *sheet) worldKey(of application.WorldPage, half, edge int) {
	const px, inside, up, toWords, apart, swatch, tall, over = atlas.AxisPx, 12, 10, 30, 30, 46, 32, 27
	at := s.g.Origins.World
	x, end := at.Map.Min.X, at.Map.Max.X
	mark, last := of.Key, "gemstones said to be found there"
	if !s.g.Wide() {
		mark, last = "a named place", "gemstones found there"
	}
	s.dot(image.Pt(x+inside, at.KeyY-up), half, edge)
	x = s.Label(mark, image.Pt(x+toWords, at.KeyY), end-x, px, canvas.Sans, canvas.Start) + apart
	for _, k := range []struct {
		shade application.Shade
		words string
	}{{application.Few, "1 to 9"}, {application.Many, "10 to 24"}, {application.Most, "25 or more"}} {
		s.Panel(image.Rect(x, at.KeyY-over, x+swatch, at.KeyY-over+tall), 0, tileEdge, shadeOf(k.shade), theme.Black)
		x = s.Label(k.words, image.Pt(x+swatch+up, at.KeyY), end-x, px, canvas.Sans, canvas.Start) + apart
	}
	s.Label(last, image.Pt(x, at.KeyY), end-x, px, canvas.Sans, canvas.Start)
}

// tally draws how many gemstones each of several has, with a bar as long as that; a tap on it
// asks for what to does.
func (s *sheet) tally(r image.Rectangle, title string, of []application.Tally, step int, to atlas.Button) {
	const px, numberPx, inside, toBar, toNumber, thick, line = atlas.AxisPx, 36, 10, 30, 90, 13, 2
	y, name, most := s.bar(r, title), 0, 0
	for _, t := range of {
		name, most = max(name, s.WidthOf(t.Name, px, canvas.Sans)), max(most, t.Count)
	}
	name += toBar
	for _, t := range of {
		mid := y + step/2
		s.Label(t.Name, image.Pt(r.Min.X+inside, mid+inside+line), name, px, canvas.Sans, canvas.Start)
		fill := shadeOf(t.Shade)
		if t.Shade == application.Unnamed {
			fill = theme.OfWay
		}
		long := (r.Dx() - name - toNumber) * t.Count / most
		s.Panel(image.Rect(r.Min.X+name, mid-thick, r.Min.X+name+long, mid+thick), 0, line, fill, theme.Black)
		s.Label(strconv.Itoa(t.Count), image.Pt(r.Max.X-inside, mid+thick), toNumber, numberPx, canvas.SansBold, canvas.End)
		y += step
		s.Ruled(r.Min.X, r.Max.X, y)
	}
	s.Spot(image.Rect(r.Min.X, r.Min.Y, r.Max.X, y), to.Act, to.At)
}

// bar draws a heading at the top of r; it answers where that ends.
func (s *sheet) bar(r image.Rectangle, title string) int {
	r.Max.Y = r.Min.Y + atlas.HeadBar
	s.Barred(r, title)
	return r.Max.Y
}

// care draws how to read a map, a gap between its passages.
func (s *sheet) care(r image.Rectangle, of []string, px, step int) {
	const inside, gap = 10, 12
	y := s.bar(r, readCare) + step
	for _, words := range of {
		most := (r.Max.Y - y + step) / step
		y = s.Para(words, image.Pt(r.Min.X+inside, y), r.Dx()-inside-inside, most, px, step) + gap
	}
}

// caveat draws what every page with a map says, across the page.
func (s *sheet) caveat(words string, y int) {
	x, w := s.g.Across()
	s.Shrunk(words, image.Pt(x+w/2, y), w, canvas.SansBold, canvas.Middle, atlas.SmallPx, atlas.AxisPx)
}

// OriginsStone draws where one gemstone is found (FR-081).
func (p *Painter) OriginsStone(h worded.Head, of application.StoneOrigins) atlas.Drawn {
	s, at := p.head(h), p.g.Origins.Stone
	buttons := []atlas.Button{{Label: closer, Act: OriginsCloser}, originsTo(howTheyForm, application.HowTheyForm), originsTo(sourcesSay, application.StoneSaid), originsTo("Other gemstones", application.OriginsByStone), {Label: "About " + of.Name, Act: AboutOriginStone}}
	if of.None != "" {
		p.unplaced(s, of)
		s.Pressed(p.g.Along(len(buttons)-1), buttons[1:]...)
		return s.Finish(h)
	}
	m := mapIn(at.Map, of.Chart, 0)
	s.lands(m, theme.NoGemstones, theme.Border)
	s.marks(m)
	s.Outline(m.r, mapEdge, theme.Black)
	s.Spot(m.r, TapOriginsMap, 0)
	s.stoneKey()
	s.places(of)
	s.Photographs(p.photographs, false, false, s.likeness(of.Likeness, at.Photo))
	how, only := at.How, at.Only
	px := quotePx
	for foot := how.Max.Y; ; px-- {
		how.Max.Y = how.Min.Y + s.tallOf(of.How, how.Dx(), px)
		only.Min.Y = max(only.Min.Y, how.Max.Y+onlyOver)
		if px == quoteLeast || max(how.Max.Y, only.Min.Y+s.onlyTall(of.Only, only.Dx())) <= foot {
			break
		}
		only.Min.Y = at.Only.Min.Y
	}
	s.quoted(how, of.How, px)
	if wide, lines := only.Dx()-quoteIn-quoteIn, (only.Max.Y-only.Min.Y-atlas.HeadBar)/onlyStep; len(of.Only) > 0 && lines > 0 {
		y := s.bar(only, "Only the country is named") + onlyDown
		s.Para(s.onlyWords(of.Only, wide, lines), image.Pt(only.Min.X+quoteIn, y), wide, lines, onlyPx, onlyStep)
	} else if len(of.Only) > 0 { // the sentence over it has left room for its bar alone
		title := fmt.Sprintf("%d more countries: see %s", len(of.Only), sourcesSay)
		if len(of.Only) == 1 {
			title = "Also in " + of.Only[0]
		}
		if y := s.bar(only, title); y > at.Only.Max.Y {
			s.Cut = append(s.Cut, title)
		}
	}
	if at.CareY != 0 {
		s.caveat(of.Chart.Caveat, at.CareY)
	} else {
		s.care(at.Care, []string{of.Chart.Caveat}, onlyPx, onlyStep)
	}
	s.Pressed(p.g.Along(len(buttons)), buttons...)
	return s.Finish(h)
}

// How the countries named without a place are written.
const (
	onlyPx, onlyStep = 36, 46
	onlyDown         = 46
	onlyOver         = 26 // from what is over them
)

func (s *sheet) onlyTall(of []string, wide int) int {
	if len(of) == 0 {
		return 0
	}
	return atlas.HeadBar + len(s.Broken(strings.Join(of, ", ")+".", wide-quoteIn-quoteIn, onlyPx, canvas.Sans))*onlyStep
}

// unplaced draws a gemstone that no place and no country is named for: it has no map.
func (p *Painter) unplaced(s *sheet, of application.StoneOrigins) {
	at := p.g.Origins.Stone
	s.Photographs(p.photographs, false, false, s.likeness(of.Likeness, at.Bare))
	y := s.quoted(at.Known, application.Quote{Title: of.Title, Text: of.None}, atlas.FigurePx)
	s.Para("The articles name no place and no country for it.", image.Pt(at.Known.Min.X+quoteIn, y), at.Known.Dx()-quoteIn-quoteIn, 2, onlyPx, onlyStep)
	s.quoted(at.Told, of.How, quotePx)
}

// stoneKey says what the marks of a gemstone's map stand for.
func (s *sheet) stoneKey() {
	const px, up, first, toWords, apart, box, tall, over = atlas.AxisPx, 12, 18, 44, 50, 60, 34, 28
	at := s.g.Origins.Stone
	x, end := at.Map.Min.X, at.Map.Max.X
	together, only := "places close together", "a country named without a place"
	if !s.g.Wide() {
		together, only = "places together", "country without a place"
	}
	s.diamond(float64(x+first), float64(at.KeyY-up), placeMark, theme.Mark)
	x = s.Label("a place", image.Pt(x+toWords, at.KeyY), end-x, px, canvas.Sans, canvas.Start) + apart
	s.counted(float64(x), float64(at.KeyY-up), several, 2, severalPx)
	x = s.Label(together, image.Pt(x+toWords-up, at.KeyY), end-x, px, canvas.Sans, canvas.Start) + apart/2
	r := image.Rect(x, at.KeyY-over, x+box, at.KeyY-over+tall)
	s.Fill(r, shadeOf(application.WithoutPlace))
	mask := image.NewRGBA(r)
	for i := range mask.Pix {
		mask.Pix[i] = theme.Black.A
	}
	slant(s.Img, mask, r, 1)
	s.Outline(r, tileEdge, theme.Black)
	s.Label(only, image.Pt(x+box+up, at.KeyY), end-x-box-up, px, canvas.Sans, canvas.Start)
}

// places lists where a gemstone is found, as many as have room; a tap opens them all.
func (s *sheet) places(of application.StoneOrigins) {
	const px, countryPx, inside, up, apart = 36, atlas.AppNamePx, 8, 15, 30
	at := s.g.Origins.Stone
	r, y := at.Places, s.bar(at.Places, of.Title)
	rows, room := of.Listed, (at.Places.Max.Y-y)/at.Step
	if len(rows) > room {
		rows = rows[:room-1]
	}
	for _, row := range rows {
		y += at.Step
		small := countryPx
		room := r.Dx() - inside - inside - apart - s.WidthOf(row.Country, small, canvas.Sans)
		if s.WidthOf(row.Name, atlas.LeastPx, canvas.Sans) > room {
			small, room = atlas.LeastPx, r.Dx()-inside-inside-apart/2-s.WidthOf(row.Country, atlas.LeastPx, canvas.Sans)
		}
		s.Shrunk(row.Name, image.Pt(r.Min.X+inside, y-up), room, canvas.Sans, canvas.Start, px, atlas.LeastPx)
		s.Label(row.Country, image.Pt(r.Max.X-inside, y-up), r.Dx(), small, canvas.Sans, canvas.End)
		s.Ruled(r.Min.X, r.Max.X, y)
	}
	if n := len(of.Listed) - len(rows); n > 0 {
		y += at.Step
		s.Shrunk(fmt.Sprintf("and %d more: tap to see them all", n), image.Pt(r.Min.X+inside, y-up), r.Dx()-inside-inside, canvas.SansBold, canvas.Start, px, atlas.LeastPx)
	}
	all := application.EveryPlaceOfStone
	if len(of.Chart.Places) == 0 { // the countries are where the sources are
		all = application.StoneSaid
	}
	s.Spot(image.Rect(r.Min.X, r.Min.Y, r.Max.X, y), SeeOrigins, int(all))
}
