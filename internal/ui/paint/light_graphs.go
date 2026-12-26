package paint

import (
	"image"
	"image/color"
	"strconv"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkgem/internal/application"
	"inkgem/internal/ui/layout"
	"inkgem/internal/ui/theme"
)

// placed is where a part across and up of a drawing's place is.
func placed(r image.Rectangle, across, up float64) point {
	return point{float64(r.Min.X) + across*float64(r.Dx()), float64(r.Max.Y) - up*float64(r.Dy())}
}

func drawn(r image.Rectangle, of application.Curve) []point {
	out := make([]point, len(of))
	for i, p := range of {
		out[i] = placed(r, p[0], p[1])
	}
	return out
}

// graph draws a box with its scales, evenly from end to end; nothing is written for an
// empty mark.
func (s *sheet) graph(r image.Rectangle, across, up []string) {
	const line, under, side = 2, 44, 14
	last := func(of []string) float64 { return float64(len(of) - 1) }
	for i, t := range across {
		x := int(placed(r, float64(i)/last(across), 0)[0])
		s.Fill(image.Rect(x-line/2, r.Min.Y, x+line/2, r.Max.Y), theme.Rule)
		s.Say(t, image.Pt(x, r.Max.Y+under), atlas.AxisPx, canvas.Sans, theme.Black, canvas.Middle)
	}
	for i, t := range up {
		y := int(placed(r, 0, float64(i)/last(up))[1])
		s.Fill(image.Rect(r.Min.X, y-line/2, r.Max.X, y+line/2), theme.Rule)
		s.Say(t, image.Pt(r.Min.X-side, y+screens.LabelDrop(atlas.AxisPx)), atlas.AxisPx, canvas.Sans, theme.Black, canvas.End)
	}
	s.Outline(r, screens.ButtonEdge, theme.Black)
}

// kindOfLine is how a line of a graph is drawn, to be told apart without its colour.
type kindOfLine struct {
	col    color.Color
	wide   float64
	dashes atlas.Dashes // none for a whole one
}

func (s *sheet) line(of []point, k kindOfLine) {
	if k.dashes.On == 0 {
		screens.Strokes(s.Canvas, k.col, k.wide, of)
		return
	}
	s.Dashed(of, k.wide, k.dashes, k.col)
}

// The lines of light not polarised, polarised in the page and across it.
var polarised = [3]kindOfLine{{col: theme.Black, wide: 9}, {theme.InPage, 6, atlas.Dashes{On: 6, Off: 12}}, {theme.AcrossPage, 6, atlas.Dashes{On: 26, Off: 14}}}

// ThrownBack draws how much a surface throws back at each angle (FR-042).
func (p *Painter) ThrownBack(h worded.Head, of application.ThrownPage) atlas.Drawn {
	const (
		nameUp, sample, toName, up, namesPx = 24, 100, 116, 14, atlas.KeyPx
		quarter, eachAngle, all, eachShare  = 90, 15, 100, 25 // of the scales
	)
	s, at := p.head(h), p.g.Light.Thrown
	s.titled(of.Title, at.Title, titlePx)
	var angles, shares []string
	for a := 0; a <= quarter; a += eachAngle {
		angles = append(angles, strconv.Itoa(a)+"°")
	}
	for share := 0; share <= all; share += eachShare {
		shares = append(shares, strconv.Itoa(share)+"%")
	}
	for i, g := range of.Graphs {
		r := at.Graphs[i]
		s.Label(g.Name, image.Pt(r.Min.X, r.Min.Y-nameUp), r.Dx(), atlas.LongPx, canvas.SansBold, canvas.Start)
		s.graph(r, angles, shares)
		if !of.Held {
			s.unmeasured(r)
			continue
		}
		s.line(drawn(r, g.Across), polarised[2])
		s.line(drawn(r, g.InPage), polarised[1])
		s.line(drawn(r, g.Unpolarised), polarised[0])
		if g.Past > 0 {
			s.past(r, g)
		}
	}
	for i, name := range []string{"not polarised", "polarised in the page", "polarised across it"} {
		k := at.Keys[i]
		s.line([]point{{float64(k.X), float64(k.Y - up)}, {float64(k.X + sample), float64(k.Y - up)}}, polarised[i])
		s.Label(name, image.Pt(k.X+toName, k.Y), at.Title.Room, namesPx, canvas.Sans, canvas.Start)
	}
	last := at.Keys[len(at.Keys)-1]
	s.Shrunk(of.In, last, at.Title.X+at.Title.Room-last.X, canvas.Sans, canvas.Start, namesPx, atlas.LeastPx)
	s.told(of.Words+" "+of.Whose, at.Words)
	s.buttons(at.Buttons, toOneRay, toByColour, toCutStone)
	return s.Finish(h)
}

// unmeasured says in the middle of a graph that nobody measured what it would show.
func (s *sheet) unmeasured(r image.Rectangle) {
	mid := placed(r, 0.5, 0.5)
	s.Haloed(application.NotMeasured, image.Pt(int(mid[0]), int(mid[1])), atlas.LabelPx, canvas.SansBold, canvas.Middle)
}

// past marks the angle no light gets out at any more.
func (s *sheet) past(r image.Rectangle, g application.ThrownGraph) {
	const wide, aside, step, px, middle = 4, 24, 52, atlas.LabelPx, 0.52
	x := placed(r, g.Past, 0)[0]
	screens.Strokes(s.Canvas, theme.Black, wide, []point{{x, float64(r.Min.Y)}, {x, float64(r.Max.Y)}})
	at := image.Pt(int(x)+aside, int(placed(r, 0, middle)[1]))
	s.Haloed(g.PastSays, at, px, canvas.SansBold, canvas.Start)
	for _, line := range s.Broken("all of it is thrown back", r.Max.X-at.X-aside, px, canvas.SansBold) {
		at.Y += step
		s.Haloed(line, at, px, canvas.SansBold, canvas.Start)
	}
}

// byColour are the lines of the stones side by side, by their places.
var byColour = [3]color.Color{theme.Black, theme.AcrossPage, theme.InPage}

// ByColour draws the index of some stones against the wavelength (FR-043 to FR-045).
func (p *Painter) ByColour(h worded.Head, of application.ColourPage) atlas.Drawn {
	const bandEdge = 3
	s, at := p.head(h), p.g.Light.ByColour
	s.titled(of.Title, at.Title, titlePx)
	s.stepper(at.Stepper, of.Wave, asks{ShiftLight, -1}, asks{ShiftLight, 1})
	for _, b := range of.Bands {
		from, to := placed(at.Band, b.From, 0), placed(at.Band, b.To, 0)
		s.Panel(image.Rect(int(from[0]), at.Band.Min.Y, int(to[0]), at.Band.Max.Y), 0, bandEdge, theme.Hue(b.Hue), theme.Black)
	}
	for i, stone := range of.Stones {
		ticks := make([]string, len(of.Ticks))
		if i == len(of.Stones)-1 {
			copy(ticks, of.Ticks)
			ticks[0] += " nm"
			ticks[len(ticks)-1] += " nm"
		}
		s.stoneByColour(at.Graphs[i], stone, of.Across, ticks, byColour[i])
	}
	s.asFigures(at, of)
	s.told(of.Words, at.Words)
	s.buttons(at.Buttons, toOneRay, toThrown, toCutStone, atlas.Button{Label: "Choose stones", Act: SeeLight, At: int(application.ColourStones)})
	return s.Finish(h)
}

// stoneByColour draws one stone's line with its name and whose index it is; what the
// record does not reach is grey and says so.
func (s *sheet) stoneByColour(r image.Rectangle, of application.ColourGraph, across float64, ticks []string, col color.Color) {
	const (
		wide, upright, dot, rim = 8, 3, 13, 3
		aside, down, step, px   = 16, 46, 38, 36
		up                      = 14
	)
	from := int(placed(r, of.From, 0)[0])
	s.Fill(image.Rect(r.Min.X, r.Min.Y, from, r.Max.Y), theme.Rule)
	s.graph(r, ticks, of.Ticks)
	screens.Strokes(s.Canvas, col, wide, drawn(r, of.Line))
	x := placed(r, across, 0)[0]
	screens.Strokes(s.Canvas, theme.Black, upright, []point{{x, float64(r.Min.Y)}, {x, float64(r.Max.Y)}})
	if of.Held {
		screens.Dot(s.Canvas, placed(r, across, of.Up), dot, rim, theme.Stone, theme.Black)
	}
	at := image.Pt(r.Max.X-aside, r.Min.Y+down)
	s.Haloed(of.Titled, at, px, canvas.SansBold, canvas.End)
	for _, line := range s.Broken(of.Whose, r.Dx()-aside-aside, atlas.LeastPx, canvas.Sans) {
		at.Y += step
		s.Haloed(line, at, atlas.LeastPx, canvas.Sans, canvas.End)
	}
	if of.From > 0 {
		s.Haloed(application.NotMeasured, image.Pt(r.Min.X+aside, r.Max.Y-up), atlas.LeastPx, canvas.SansBold, canvas.Start)
	}
}

// asFigures writes the index at the wavelength chosen and the spread of each stone.
func (s *sheet) asFigures(at layout.ByColour, of application.ColourPage) {
	const down, further = 52, 98
	for i, c := range at.Under {
		if i < len(of.Stones) {
			stone := of.Stones[i]
			index := stone.Index
			if stone.Held {
				index += " at " + of.At
			}
			s.Shrunk(stone.Name, image.Pt(c.X, c.TitleY), c.Room, canvas.SansBold, canvas.Start, atlas.LabelPx, atlas.AxisPx)
			s.Label(index, image.Pt(c.X, c.TitleY+down), c.Room, atlas.AxisPx, canvas.Sans, canvas.Start)
			s.Label("spread "+stone.Spread, image.Pt(c.X, c.TitleY+further), c.Room, atlas.AxisPx, canvas.Sans, canvas.Start)
		}
	}
	for i, r := range at.Heads {
		s.Barred(r, []string{"Index at that colour", "Spread of the colours"}[i])
		var rows []worded.Row
		for _, stone := range of.Stones {
			rows = append(rows, worded.Plain(stone.Name, []string{stone.Index, stone.Spread}[i]))
		}
		s.figured(rows, at.Rows[i])
	}
}
