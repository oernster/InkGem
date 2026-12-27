package paint

import (
	"image"
	"slices"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkgem/internal/application"
	"inkgem/internal/ui/theme"
)

// What a tap on a page of spectra asks for.
const (
	SeeSpectra    atlas.Act = SpectraActs + iota // the page At
	SortBands                                    // the order At
	OpenRow                                      // the one in place At of the paper's rows
	OpenWhy                                      // the one in place At of the atlas's stones
	OpenRaman                                    // the same
	OpenReflected                                // the same
	WhyThisStone
	ItsBands
	ElementAt // the one in place At
	ElementOf
	AnotherRecord
	SeePeaks
	SeePastRed // 1 for the light past red, 0 for the light we see
	SortTurned // the order At of the stones that change colour
	OpenTurned // the one in place At of the atlas's stones
	TwoRaysOf  // the same
	ToTheStone // the page of the one that shows
)

// theStone is the way back to the page of the stone a spectrum is of (FR-115). The list it is in
// is under List at the foot of the page.
var theStone = atlas.Button{Label: "The stone", Act: ToTheStone}

// see is a button to one of the subject's pages.
func see(label string, v application.SpectraView) atlas.Button {
	return atlas.Button{Label: label, Act: SeeSpectra, At: int(v)}
}

// Spectra draws the page the subject opens on: the ways in, each with some of what is there.
func (p *Painter) Spectra(h worded.Head, of application.SpectraPage) atlas.Drawn {
	const (
		saysPx, saysStep, saysLines, stripPx, stripUp = 42, 52, 4, 34, 14
		inside, titleDown, titlePx, countPx           = 24, 62, 46, 34
		lastUp, lastPx, lastStep, lastLines, air      = 28, 34, 44, 3, 16
		underTitle                                    = 28
	)
	s, at := p.head(h), p.g.Spectra.Opening
	p.pictured(s, of.Likeness, at.Photo)
	s.serif(of.Says, image.Pt(at.Says.X, at.Says.TitleY), at.Says.Room, saysLines, saysPx, saysStep)
	for _, one := range []struct {
		r     image.Rectangle
		words string
		strip application.Strip
	}{{at.White, of.WhiteSays, of.White}, {at.Left, of.LeftSays, of.Left}} {
		s.Shrunk(one.words, image.Pt(one.r.Min.X, one.r.Min.Y-stripUp), one.r.Dx(), canvas.Sans, canvas.Start, stripPx, smallest)
		s.strip(one.r, one.strip)
	}
	views := [...]application.SpectraView{application.AllBands, application.WhyStones, application.RamanMinerals, application.ReflectedMinerals}
	for i, way := range of.Ways {
		r := at.Cards[i]
		s.Card(r)
		x, room, y := r.Min.X+inside, r.Dx()-inside-inside, r.Min.Y+titleDown
		s.Label(way.Title, image.Pt(x, y), room, titlePx, canvas.SansBold, canvas.Start)
		if p.g.Wide() {
			s.Label(way.Count, image.Pt(r.Max.X-inside, y), room, countPx, canvas.Sans, canvas.End)
		} else {
			y += titlePx
			s.Label(way.Count, image.Pt(x, y), room, countPx, canvas.Sans, canvas.Start)
		}
		last := r.Max.Y - lastUp - (len(s.Broken(way.Says, room, lastPx, canvas.Sans))-1)*lastStep
		s.Para(way.Says, image.Pt(x, last), room, lastLines, lastPx, lastStep)
		p.wayShown(s, i, image.Rect(x, y+underTitle, x+room, last-lastPx-air), of)
		s.Spot(r, SeeSpectra, int(views[i]))
	}
	return s.Finish(h)
}

// wayShown draws some of what is on a way into the subject.
func (p *Painter) wayShown(s *sheet, way int, r image.Rectangle, of application.SpectraPage) {
	const names, stripAir, wide, thin, foot = 230, 14, 6, 4, 4
	switch way {
	case 0:
		bands := of.Bands
		if p.g.Wide() { // the one with grey in it has no room to say so
			bands = append(append([]application.BandsRow{}, bands[0]), bands[2:4]...)
		}
		for i, box := range atlas.Grid(r, 1, len(bands), stripAir) {
			s.Label(bands[i].Name, image.Pt(box.Min.X, box.Min.Y+box.Dy()/2+screens.LabelDrop(smallPx)), names, smallPx, canvas.Sans, canvas.Start)
			box.Min.X += names
			s.strip(box, bands[i].Strip)
		}
		return
	case 1:
		const four, apart, second, third = 4, 16, 2, 3
		across, left := four, third
		if !p.g.Wide() {
			across, left = four/2, second
		}
		coloured := slices.Delete(slices.Clone(of.Coloured), left, left+1)
		var shown []atlas.Shown
		for i, box := range atlas.Grid(r, across, four/across, apart) {
			shown = append(shown, s.likeness(coloured[i], box))
		}
		s.Photographs(p.photographs, true, true, shown...)
		return
	case 2:
		const across, up = 0.6, 0.85
		screens.Strokes(s.Canvas, theme.Shifted, thin, drawn(r, of.Shifted.Line))
		said := placed(r, across, up)
		s.Haloed(of.ShiftedOf, image.Pt(int(said[0]), int(said[1])), smallPx, canvas.Sans, canvas.Middle)
	default:
		const across = 0.5
		for _, c := range of.SentBack {
			screens.Strokes(s.Canvas, theme.Hue(c.Hue), wide, drawn(r, c.Line))
		}
		for i, up := range [...]float64{0.28, 0.5} {
			said := placed(r, across, up)
			s.Haloed(of.SentBack[i].Name, image.Pt(int(said[0]), int(said[1])), smallPx, canvas.Sans, canvas.Middle)
		}
	}
	s.Fill(image.Rect(r.Min.X, r.Max.Y-foot/2, r.Max.X, r.Max.Y+foot/2), theme.Black)
}

// pictured draws a photograph's box with no line of credit in it: the page's own has that.
func (p *Painter) pictured(s *sheet, of application.Likeness, r image.Rectangle) {
	const inside = 10
	s.Card(r)
	s.Photographs(p.photographs, false, false, s.likeness(of, r.Inset(inside)))
}

// serif draws a line that stands out over the rest; it answers the next baseline.
func (s *sheet) serif(words string, at image.Point, room, most, px, step int) int {
	lines := s.Broken(words, room, px, canvas.SerifBold)
	if len(lines) > most {
		s.Cut = append(s.Cut, words)
	}
	for _, l := range lines {
		s.Label(l, at, room, px, canvas.SerifBold, canvas.Start)
		at.Y += step
	}
	return at.Y
}

// strip draws light in the order of its colours with what a stone does to it.
func (s *sheet) strip(r image.Rectangle, of application.Strip) {
	const edge, leastFaint = 4, 16
	for _, part := range of {
		from, to := int(placed(r, part.From, 0)[0]), int(placed(r, part.To, 0)[0])
		box := image.Rect(from, r.Min.Y, to, r.Max.Y)
		switch part.Kind {
		case application.Coloured:
			s.Fill(box, theme.Hue(part.Hue))
		case application.Taken:
			s.Fill(box, theme.Kept)
		case application.NotTold:
			s.Fill(box, theme.NotTold)
		case application.Faintly:
			box.Max.X = max(box.Max.X, box.Min.X+leastFaint)
			s.lined(box)
		}
	}
	s.Outline(r, edge, theme.Black)
}

// lined draws upright lines over a faint band, so that it is told apart without a colour.
func (s *sheet) lined(r image.Rectangle) {
	const apart, wide = 8, 4
	for x := r.Min.X; x+wide <= r.Max.X; x += apart {
		s.Fill(image.Rect(x, r.Min.Y, x+wide, r.Max.Y), theme.Kept)
	}
}

// coloursOver names the colours over a strip or a chart; one too wide for its own colour stands
// off by some way from the others.
func (s *sheet) coloursOver(from, to, y, px, off int, names []application.ColourNamed) {
	wide := float64(to - from)
	for i, n := range names {
		at := image.Pt(from+int(n.At*wide), y)
		if i%2 == 0 && float64(s.WidthOf(n.Name, px, canvas.Sans)) > n.Wide*wide {
			at.Y += off
		}
		s.Say(n.Name, at, px, canvas.Sans, theme.Black, canvas.Middle)
	}
}

// scaled draws the marks of an axis under a strip or a chart with its unit at the end: under the
// last figure where that leaves no room beside it, with it where that is at the end.
func (s *sheet) scaled(from, to, y int, of application.Axis) {
	const long, thick, down, further, px, beside = 14, 4, 48, 36, 32, 86
	last := 0
	for _, m := range of.Marks {
		x := from + int(m.At*float64(to-from))
		s.Fill(image.Rect(x-thick/2, y, x+thick/2, y+long), theme.Black)
		anchor := canvas.Middle
		switch m.At {
		case 0:
			anchor = canvas.Start
		case 1:
			anchor, m.Says, of.Unit = canvas.End, m.Says+" "+of.Unit, ""
		}
		s.Say(m.Says, image.Pt(x, y+down), px, canvas.Sans, theme.Black, anchor)
		last = x
	}
	if to-last <= beside {
		y += further
	}
	s.Say(of.Unit, image.Pt(to, y+down), px, canvas.Sans, theme.Black, canvas.End)
}

// spectraTile draws the light of the Sun over what a stone leaves of it.
func (p *Painter) spectraTile(s *sheet, r image.Rectangle, of application.SpectraTile) {
	const over, apart, whole = 175, 185, 1000 // of the height of the tile
	r.Min.Y, r.Max.Y = r.Min.Y+r.Dy()*over/whole, r.Max.Y-r.Dy()*over/whole
	for i, box := range atlas.Grid(r, 1, 2, r.Dy()*apart/(whole-over-over)) {
		s.strip(box, []application.Strip{of.White, of.Left}[i])
	}
}
