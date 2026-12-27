package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/hues"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkgem/internal/application"
	"inkgem/internal/ui/theme"
)

// Raman draws how one record of a mineral shifts a laser's light (FR-095). says is what came of
// asking for its article, empty for nothing.
func (p *Painter) Raman(h worded.Head, of application.RamanPage, says string) atlas.Drawn {
	const (
		saysPx, saysStep, saysLines = atlas.SmallPx, 48, 3
		rowPx, missingPx            = atlas.SmallPx, 34
	)
	s, at := p.head(h), p.g.Spectra.Raman
	words, r := of.Says, at.Chart
	if of.Mixed != "" { // a line of its own, which the chart leaves room for
		y := s.Para(words, image.Pt(at.Says.X, at.Says.TitleY), at.Says.Room, saysLines, saysPx, saysStep)
		s.Shrunk(of.Mixed, image.Pt(at.Says.X, y), at.Says.Room, canvas.SansBold, canvas.Start, saysPx, smallest)
		r.Min.Y += saysStep
	} else {
		s.Para(words, image.Pt(at.Says.X, at.Says.TitleY), at.Says.Room, saysLines, saysPx, saysStep)
	}
	s.shifted(r, of.Chart)
	rows := of.Rows
	if of.Listed {
		rows = of.Peaks
	}
	step := at.Rows[0].Step
	if of.Listed && len(at.Rows) == 1 { // the passage has the room of what is not listed
		step = min(step, (at.Rows[0].Limit-at.Rows[0].TitleY)/max(1, len(rows)))
	}
	each := (len(rows) + len(at.Rows) - 1) / len(at.Rows)
	for i, c := range at.Rows {
		from, to := min(i*each, len(rows)), min((i+1)*each, len(rows))
		s.Rows(rows[from:to], c.Column, c.TitleY, step, c.Limit, rowPx)
	}
	if at.Sentences.Room > 0 {
		s.Passages([]string{of.More}, 1, at.Sentences)
	}
	s.Shrunk(of.Missing, image.Pt(at.Missing.X, at.Missing.TitleY), at.Missing.Room, canvas.Sans, canvas.Start, missingPx, smallest)
	buttons := []atlas.Button{see("The minerals", application.RamanMinerals)}
	if of.Others {
		buttons = append(buttons, atlas.Button{Label: "Other records", Act: AnotherRecord})
	}
	s.Stepped(append(buttons, atlas.Button{Label: "Its peaks", Act: SeePeaks, On: of.Listed}), says)
	return s.Finish(h)
}

// shifted draws a Raman spectrum with its strongest peaks marked.
func (s *sheet) shifted(r image.Rectangle, of application.RamanChart) {
	const (
		wide, down, px                  = 6, 96, 34
		large, aside, first, second     = 50, 26, 40, 90
		thick, gap, tick, air, step, in = 4, 8, 38, 12, 40, 12
	)
	s.Panel(r, 0, screens.ButtonEdge, theme.White, theme.Black)
	if of.Measured > 0 {
		grey := r.Inset(screens.ButtonEdge)
		grey.Max.X = int(placed(r, of.Measured, 0)[0])
		s.Fill(grey, theme.NotTold)
		s.upright(application.NotMeasured, image.Pt(grey.Min.X+grey.Dx()/2, r.Min.Y+r.Dy()/2), min(px, grey.Dx()), grey)
	}
	screens.Strokes(s.Canvas, theme.Shifted, wide, drawn(r, of.Line))
	s.scaled(r.Min.X, r.Max.X, r.Max.Y, application.Axis{Marks: of.Across.Marks})
	s.Say(of.Across.Name+", "+of.Across.Unit, image.Pt(r.Min.X+r.Dx()/2, r.Max.Y+down), px, canvas.Sans, theme.Black, canvas.Middle)
	left := image.Rect(r.Min.X-s.g.Spectra.Raman.Aside, r.Min.Y, r.Min.X, r.Max.Y)
	s.upright(of.Up.Name, image.Pt(left.Min.X+left.Dx()/2, r.Min.Y+r.Dy()/2), px, left)

	var taken []image.Rectangle
	free := func(box image.Rectangle) bool {
		for _, t := range taken {
			if t.Overlaps(box) {
				return false
			}
		}
		return true
	}
	for i, top := range of.Tops {
		at := placed(r, top.Across, top.Up)
		x, y := int(at[0]), int(at[1])
		if i == 0 {
			const said = "the strongest peak"
			long := max(s.WidthOf(top.Words, large, canvas.SansBold), s.WidthOf(said, px, canvas.Sans))
			anchor, to := canvas.Start, x+aside
			box := image.Rect(to, y, to+long, y+second+air)
			if box.Max.X > r.Max.X-in {
				anchor, to = canvas.End, x-aside
				box = box.Sub(image.Pt(long+aside+aside, 0))
			}
			s.Haloed(top.Words, image.Pt(to, y+first), large, canvas.SansBold, anchor)
			s.Haloed(said, image.Pt(to, y+second), px, canvas.Sans, anchor)
			taken = append(taken, box)
			continue
		}
		half := s.WidthOf(top.Words, px, canvas.SansBold) / 2
		mid := min(max(x, r.Min.X+in+half), r.Max.X-in-half)
		up := y - tick
		box := func() image.Rectangle { return image.Rect(mid-half, up-air-px, mid+half, up-air) }
		for !free(box()) && box().Min.Y-step > r.Min.Y {
			up -= step
		}
		s.Fill(image.Rect(x-thick/2, up, x+thick/2, y-gap), theme.Black)
		s.Haloed(top.Words, image.Pt(mid, up-air), px, canvas.SansBold, canvas.Middle)
		taken = append(taken, box())
	}
}

// upright writes words from the foot of a place to its top, about a point; nothing where it has
// no room for them.
func (s *sheet) upright(words string, mid image.Point, px int, in image.Rectangle) {
	const under = 3 // the part of a letter's height that is under its line
	long, high := s.WidthOf(words, px, canvas.Sans), px*4/under
	if long > in.Dy() || high > in.Dx() {
		return
	}
	lying := *s.Sheet
	lying.Canvas.Img = image.NewRGBA(image.Rect(0, 0, long, high))
	for x := range long {
		for y := range high {
			lying.Canvas.Img.Set(x, y, s.Canvas.Img.At(mid.X-high/2+y, mid.Y+long/2-1-x))
		}
	}
	lying.Say(words, image.Pt(0, px), px, canvas.Sans, theme.Black, canvas.Start)
	for x := range long {
		for y := range high {
			s.Canvas.Img.Set(mid.X-high/2+y, mid.Y+long/2-1-x, lying.Canvas.Img.At(x, y))
		}
	}
}

// Reflected draws the light one mineral sends back (FR-096). says is what came of asking for its
// article, empty for nothing.
func (p *Painter) Reflected(h worded.Head, of application.ReflectedPage, says string) atlas.Drawn {
	const (
		saysPx, saysStep, saysLines   = atlas.KeyPx, 50, 2
		rowPx, missingPx              = atlas.KeyPx, 34
		namesDown, colourPx, wide     = 44, 34, 7
		smallWide, nameUp, name       = 7, 24, 34
		tick, tickUp, thick, topPx    = 40, 10, 5, atlas.SmallPx
		aside, leastPx, leastUp, edge = 16, atlas.KeyPx, 26, 14
		nearEnd                       = 0.98 // of the chart
	)
	s, at := p.head(h), p.g.Spectra.Reflected
	s.Para(of.Says, image.Pt(at.Says.X, at.Says.TitleY), at.Says.Room, saysLines, saysPx, saysStep)
	r, c := at.Chart, of.Chart
	s.Panel(r, 0, screens.ButtonEdge, theme.White, theme.Black)
	s.sentBack(r, c, wide)
	if c.Measured < nearEnd {
		grey := r.Inset(screens.ButtonEdge)
		grey.Min.X = int(placed(r, c.Measured, 0)[0])
		s.Fill(grey, theme.NotTold)
		s.Para(application.NotMeasured, image.Pt(grey.Min.X+edge, r.Min.Y+r.Dy()/2), grey.Dx()-edge-edge, 3, atlas.AxisPx, underPx)
	}
	s.chartScale(r, c.Up)
	s.scaled(r.Min.X, r.Max.X, r.Max.Y, c.Across)
	s.coloursOver(r.Min.X, r.Max.X, r.Min.Y+namesDown, colourPx, namesDown, c.Colours)

	most := placed(r, c.Most.Across, c.Most.Up)
	x, y := int(most[0]), int(most[1])
	s.Fill(image.Rect(x-thick/2, y-tick, x+thick/2, y-tickUp), theme.Black)
	if x+aside+s.WidthOf(c.Most.Words, topPx, canvas.SansBold) > r.Max.X-edge {
		s.Haloed(c.Most.Words, image.Pt(x-aside, y-leastUp), topPx, canvas.SansBold, canvas.End)
	} else {
		s.Haloed(c.Most.Words, image.Pt(x+aside, y-leastUp), topPx, canvas.SansBold, canvas.Start)
	}
	s.leastSaid(r, c, leastPx)

	if len(of.Sentences) > 0 {
		s.Passages(of.Sentences, 1, at.Sentences)
	}
	facts, rows := at.Rows[0], of.Rows
	if p.g.Wide() {
		rows = rows[:len(rows)-1] // there is no room for how many points it has
	}
	s.Rows(rows, facts.Column, facts.TitleY, facts.Step, facts.Limit, rowPx)
	for i, box := range at.Others {
		o := of.Others[i]
		s.Label(o.Name+" for comparison", image.Pt(box.Min.X, box.Min.Y-nameUp), box.Dx(), name, canvas.SansBold, canvas.Start)
		s.smallChart(box, o, smallWide)
	}
	s.Shrunk(of.Missing, image.Pt(at.Missing.X, at.Missing.TitleY), at.Missing.Room, canvas.Sans, canvas.Start, missingPx, smallest)
	s.Stepped([]atlas.Button{{Label: "Light we see", Act: SeePastRed, On: !of.Infrared}, {Label: "Infrared", Act: SeePastRed, At: 1, On: of.Infrared},
		see("The minerals", application.ReflectedMinerals)}, says)
	return s.Finish(h)
}

// sentBack draws a curve of the light sent back over its own colours.
func (s *sheet) sentBack(r image.Rectangle, of application.ReflectedChart, wide float64) {
	for _, f := range of.Fills {
		part := drawn(r, f.Line)
		s.Polygon(append(append([]point{placed(r, f.Line[0][0], 0)}, part...), placed(r, f.Line[len(f.Line)-1][0], 0)), theme.Hue(f.Hue))
	}
	screens.Strokes(s.Canvas, theme.SentBack, wide, drawn(r, of.Line))
}

// leastSaid says where a curve is lowest, over the highest of the curve that the words stand
// across: on the side of the place where that is lower.
func (s *sheet) leastSaid(r image.Rectangle, c application.ReflectedChart, px int) {
	const aside, up, thick, high, off = 14, 26, 5, 24, 0.01 // off is where the ends need no mark
	at, line := placed(r, c.Least.Across, c.Least.Up), drawn(r, c.Line)
	long := float64(s.WidthOf(c.Least.Words, px, canvas.SansBold))
	from, top := 0.0, 0.0
	for _, x := range []float64{at[0] - aside - long, at[0] + aside} {
		if x < float64(r.Min.X+aside) || x+long > float64(r.Max.X-aside) {
			continue
		}
		highest := at[1]
		for _, p := range line {
			if p[0] >= x-aside && p[0] <= x+long+aside {
				highest = min(highest, p[1])
			}
		}
		if highest > top {
			from, top = x, highest
		}
	}
	y, most := int(top)-up, placed(r, c.Most.Across, c.Most.Up)
	below := int(at[1]) + up + high
	if said := int(most[1]) - up; len(c.Fills) == 0 && below < r.Max.Y-aside {
		y = below // no colours are there to stand on
	} else if max(y-said, said-y) < px+aside { // it would stand among the words on the top
		if y = below; y > r.Max.Y-aside {
			y = said + px + up + aside
		}
	}
	if c.Least.Across > off && c.Least.Across < 1-off {
		s.Fill(image.Rect(int(at[0])-thick/2, int(at[1])+thick, int(at[0])+thick/2, int(at[1])+high), theme.Black)
	}
	s.Haloed(c.Least.Words, image.Pt(int(from), y), px, canvas.SansBold, canvas.Start)
}

// smallChart draws the light another mineral sends back, with how high its box reaches. Words
// stand where the curve is not.
func (s *sheet) smallChart(r image.Rectangle, of application.ReflectedChart, wide float64) {
	const aside, up, px, down, middle = 14, 18, smallest, 34, 110
	s.Panel(r, 0, screens.ButtonEdge, theme.White, theme.Black)
	line := drawn(r, of.Line)
	col := theme.SentBack
	if of.Hue != hues.Infrared {
		col = theme.Hue(of.Hue)
	}
	screens.Strokes(s.Canvas, col, wide, line)
	free := func(words string, x int, anchor canvas.Anchor, ys ...int) {
		long := s.WidthOf(words, px, canvas.Sans)
		from := x - int(anchor)*long/2
		best, room := ys[0], -1.0
		for _, y := range ys {
			near := float64(r.Dy())
			for _, p := range line {
				if p[0] >= float64(from-aside) && p[0] <= float64(from+long+aside) {
					near = min(near, max(p[1]-float64(y), float64(y-px)-p[1]))
				}
			}
			if near > aside/2 { // the first that is clear of it
				best = y
				break
			}
			if near > room {
				best, room = y, near
			}
		}
		s.Haloed(words, image.Pt(x, best), px, canvas.Sans, anchor)
	}
	free(of.Ends[0], r.Min.X+aside, canvas.Start, r.Max.Y-up, r.Min.Y+down, r.Min.Y+middle)
	free(of.Ends[1], r.Max.X-aside, canvas.End, r.Max.Y-up, r.Min.Y+down, r.Min.Y+middle)
	free(of.Top, r.Min.X+r.Dx()/2, canvas.Middle, r.Min.Y+down, r.Min.Y+middle, r.Max.Y-up)
}
