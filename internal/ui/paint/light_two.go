package paint

import (
	"image"
	"math"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkgem/internal/application"
	"inkgem/internal/ui/layout"
	"inkgem/internal/ui/theme"
)

var (
	toTwoRays    = atlas.Button{Label: "The two rays", Act: SeeLight, At: int(application.TwoRays)}
	toDoubled    = atlas.Button{Label: "Seen double", Act: SeeLight, At: int(application.SeenDouble)}
	toPolarisers = atlas.Button{Label: "Two polarisers", Act: SeeLight, At: int(application.Polarisers)}
	anotherTwo   = atlas.Button{Label: "Another stone", Act: SeeLight, At: int(application.TwoStones)}
	resetTwo     = atlas.Button{Label: "Reset", Act: ResetTwo}

	// TwoButtons are those of the list of stones that split a ray.
	TwoButtons = []atlas.Button{toTwoRays, toPolarisers}
)

// TwoRays draws one ray that becomes two (FR-091) or the three indices of a stone whose rays
// are not followed (FR-113).
func (p *Painter) TwoRays(h worded.Head, of application.TwoRaysPage) atlas.Drawn {
	const headsPx = 36
	s, at := p.head(h), p.g.TwoRays
	s.split(at, of)
	s.titled(of.Title, at.Title, titlePx)
	s.steppers(at.Slots, of.Steppers, LessTwo, MoreTwo)
	s.Barred(at.Head, of.Heading)
	if of.Rays == nil {
		s.figured(of.Three, at.Three)
		s.told(of.Words, at.Long)
	} else {
		room := at.Extraordinary - at.Ordinary
		s.Label(of.Columns[0], image.Pt(at.Ordinary, at.Y), room, headsPx, canvas.Sans, canvas.End)
		s.Label(of.Columns[1], image.Pt(at.Extraordinary, at.Y), room, headsPx, canvas.Sans, canvas.End)
		for i, row := range of.Rows {
			s.twoRow(at, at.Rows.TitleY+i*at.Rows.Step, row)
		}
		s.told(of.Words, at.Words)
		s.Barred(at.Checked, of.Checked)
		s.figured(of.Checks, at.Checks)
	}
	s.buttons(at.Buttons, toDoubled, toPolarisers, anotherTwo, resetTwo)
	return s.Finish(h)
}

func (s *sheet) twoRow(at layout.TwoRays, y int, row application.TwoRow) {
	const px, ruleDown, between = atlas.KeyPx, 16, 24
	end := s.Label(row.Label, image.Pt(at.Rows.X, y), at.Rows.Room, px, canvas.Sans, canvas.Start)
	s.Shrunk(row.Ordinary, image.Pt(at.Ordinary, y), at.Ordinary-end-between, canvas.SansBold, canvas.End, px, atlas.AxisPx)
	s.Shrunk(row.Extraordinary, image.Pt(at.Extraordinary, y), at.Extraordinary-at.Ordinary-between, canvas.SansBold, canvas.End, px, atlas.AxisPx)
	s.Ruled(at.Rows.X, at.Rows.X+at.Rows.Room, y+ruleDown)
}

// split draws the ray that meets the stone with the two it becomes.
func (s *sheet) split(at layout.TwoRays, of application.TwoRaysPage) {
	const (
		edge, inside, under, over = 4, 24, 56, 24
		full, each                = 14, 10 // the widths of the rays
		start, foot               = 40, 20 // of the light under the box's top and over its foot
		wordsPx, half             = atlas.KeyPx, 2
	)
	box := at.Box
	s.Panel(box, 0, edge, theme.White, theme.Black)
	s.Panel(image.Rect(box.Min.X, at.Top, box.Max.X, at.Low), 0, edge, theme.Stone, theme.Black)
	left := box.Min.X + inside
	for _, words := range []struct {
		says string
		y    int
	}{{"Air", box.Min.Y + under}, {of.Stone, at.Low - over}, {"Air", box.Max.Y - over}} {
		s.Shrunk(words.says, image.Pt(left, words.y), box.Dx()/half, canvas.SansBold, canvas.Start, atlas.LongPx, atlas.KeyPx)
	}
	top, low := point{float64(at.Cross), float64(at.Top)}, float64(at.Low)
	slant := math.Tan(of.Slant.Radians())
	// down is where a ray that goes so far aside for each part down is at a height.
	down := func(from point, aside, y float64) point { return point{from[0] + aside*(y-from[1]), y} }
	s.ray(down(top, slant, float64(box.Min.Y+start)), top, full, theme.Black)
	s.Label("One ray, not polarised", image.Pt(at.Cross+start, box.Min.Y+start+50), box.Max.X-at.Cross-start, wordsPx, canvas.SansBold, canvas.Start)
	if of.Rays == nil {
		for i, words := range of.Instead {
			s.Label(words, image.Pt(box.Min.X+box.Dx()/half, (at.Top+at.Low)/half+i*50), box.Dx()-inside-inside, atlas.SmallPx, canvas.SansBold, canvas.Middle)
		}
		return
	}
	s.opticAxis(at, of.Rays)
	dashed := atlas.Dashes{On: 30, Off: 12}
	o, e := down(top, of.Rays.Ordinary.Straight, low), down(top, of.Rays.Extraordinary.Straight, low)
	s.ray(top, o, each, theme.Ordinary)
	s.dashedRay(top, e, each, dashed, theme.Extraordinary)
	out := float64(box.Max.Y - foot)
	s.ray(o, down(o, slant, out), each, theme.Ordinary)
	s.dashedRay(e, down(e, slant, out), each, dashed, theme.Extraordinary)
	s.swings(top, low, of.Rays)
	s.namedRays(at, of.Rays, slant > 0)
	s.gap(at, o[0], e[0], slant, of.Rays.Apart)
}

// opticAxis draws how the optic axis leans.
func (s *sheet) opticAxis(at layout.TwoRays, of *application.SplitRays) {
	const (
		wide, up, toWords, aside = 5, 85, 60, 40
		tip, back, side          = 20, 24, 16
	)
	sin, cos := math.Sincos(of.Lean.Radians())
	reach, foot := float64(at.Reach), at.Low-up
	mid := point{float64(at.Axis), float64(foot-toWords) - float64(at.Reach)*cos}
	to := func(along, across float64) point {
		return point{mid[0] + along*sin + across*cos, mid[1] - along*cos + across*sin}
	}
	s.Dashed([]point{to(-reach, 0), to(reach, 0)}, wide, atlas.Dashes{On: 20, Off: 12}, theme.Black)
	s.Polygon([]point{to(reach+tip, 0), to(reach+tip-back, side), to(reach+tip-back, -side)}, theme.Black)
	s.Haloed("Optic axis", image.Pt(at.Axis-aside, foot), atlas.KeyPx, canvas.Sans, canvas.Middle)
}

// swings marks how each ray swings: a dot in a circle in and out of the page, a bar in it.
func (s *sheet) swings(top point, low float64, of *application.SplitRays) {
	const round, dot, ring, bar, wide = 13, 4, 5, 24, 6
	for _, part := range []float64{.34, .62, .76, .90} {
		y := top[1] + part*(low-top[1])
		at := func(r application.SplitRay) float64 { return top[0] + r.Straight*(y-top[1]) }
		x := at(of.Ordinary)
		s.Disc(x, y, round, theme.White)
		s.Ring(x, y, round, ring, theme.Ordinary)
		s.Disc(x, y, dot, theme.Ordinary)
		lean := of.Extraordinary.Wave
		long := math.Hypot(1, lean)
		over, up := bar/long, bar*lean/long
		x = at(of.Extraordinary)
		s.Line(x-over, y+up, x+over, y-up, wide, theme.Extraordinary)
	}
}

// namedRays says beside each ray what it is: the one at the left high up, the other lower where
// the light comes straight down and high up too where it goes off to the right.
func (s *sheet) namedRays(at layout.TwoRays, of *application.SplitRays, slanted bool) {
	const (
		namePx, wordsPx, first, step = 40, atlas.KeyPx, 50, 46
		high, lower, up              = 70, 0.6, 60
		left, right                  = 40, 50
	)
	one, other := of.Ordinary, of.Extraordinary
	if other.Straight < one.Straight {
		one, other = other, one
	}
	put := func(r application.SplitRay, x, y int, a canvas.Anchor) {
		s.Haloed(r.Name, image.Pt(x, y), namePx, canvas.SansBold, a)
		for i, words := range r.Says {
			s.Haloed(words, image.Pt(x, y+first+i*step), wordsPx, canvas.Sans, a)
		}
	}
	put(one, at.Cross-left, at.Top+high, canvas.End)
	y := at.Top + int(lower*float64(at.Low-at.Top)) - up
	if slanted {
		y = at.Top + high
	}
	foot := float64(y + first + len(other.Says)*step - at.Top)
	put(other, at.Cross+max(0, int(other.Straight*foot))+right, y, canvas.Start)
}

// gap says how far apart the two leave the stone, at the right of them; at the left where the box ends
// too soon.
func (s *sheet) gap(at layout.TwoRays, o, e, slant float64, says string) {
	const down, wide, drop, off = 60, 4, 14, 24
	from, to := min(o, e)+slant*down, max(o, e)+slant*down
	y := float64(at.Low + down)
	s.Line(from, y, to, y, wide, theme.Black)
	x, a := int(to)+off, canvas.Start
	if x+s.WidthOf(says, atlas.KeyPx, canvas.SansBold) > at.Box.Max.X-off {
		x, a = int(from)-off, canvas.End
	}
	s.Haloed(says, image.Pt(x, at.Low+down+drop), atlas.KeyPx, canvas.SansBold, a)
}

// Polarisers draws a stone turned between two polarisers (FR-112).
func (p *Painter) Polarisers(h worded.Head, of application.PolarisersPage) atlas.Drawn {
	const (
		ringed, edge, numberPx     = 5, 4, atlas.SmallPx
		underUp, inside, namePx    = 24, 24, 36
		splits, plain              = 0, 1
		nicolsPx, nicolsDown, dark = atlas.AxisPx, 6, 0.5
	)
	s, at := p.head(h), p.g.Polarisers
	s.Panel(at.Box, 0, edge, theme.White, theme.Black)
	for _, r := range of.Ring {
		sin, cos := math.Sincos(float64(r.Turn) * math.Pi / 180)
		x, y := float64(at.Middle.X)+float64(at.Ring)*sin, float64(at.Middle.Y)-float64(at.Ring)*cos
		ground, ink := theme.Black, theme.White
		if r.Bright {
			ground, ink = ink, ground
		}
		s.Disc(x, y, float64(at.Small), ground)
		s.Ring(x, y, float64(at.Small), ringed, theme.Black)
		s.Say(r.Says, image.Pt(int(x), int(y)+screens.LabelDrop(numberPx)), numberPx, canvas.SansBold, ink, canvas.Middle)
	}
	s.turnedStone(at, of)
	s.Shrunk(of.Under, image.Pt(at.Middle.X, at.Box.Max.Y-underUp), at.Box.Dx()-inside-inside, canvas.Sans, canvas.Middle, nicolsPx, atlas.LeastPx)
	s.polariser(at.Box, of.First, of.Second)
	s.titled(of.Title, at.Title, titlePx)
	s.choice(at.Tabs[0], of.Tabs[0], of.Splits, SeePlain, splits)
	s.choice(at.Tabs[1], of.Tabs[1], !of.Splits, SeePlain, plain)
	s.steppers([]image.Rectangle{at.Slot}, []application.CutStepper{of.Stepper}, LessTwo, MoreTwo)
	s.lightCurve(at.Curve, of)
	s.figured(of.Rows, at.Rows)
	y := s.italic(of.Quoted, at.Quoted)
	s.Label(of.Nicols, image.Pt(at.Quoted.X, y+nicolsDown), at.Quoted.Room, nicolsPx, canvas.Sans, canvas.Start)
	s.buttons(at.Buttons, toTwoRays, toDoubled, anotherTwo, resetTwo)
	return s.Finish(h)
}

// italic draws a quotation; it answers the baseline after it.
func (s *sheet) italic(words string, at layout.Told) int {
	lines := s.Broken(words, at.Room, at.Px, canvas.SerifItalic)
	if len(lines) > at.Lines {
		s.Cut = append(s.Cut, words)
	}
	for i, l := range lines {
		s.Label(l, image.Pt(at.X, at.TitleY+i*at.Step), at.Room, at.Px, canvas.SerifItalic, canvas.Start)
	}
	return at.TitleY + len(lines)*at.Step
}

// turnedStone draws the stone where it stands, with the ways its rays swing if it has two.
func (s *sheet) turnedStone(at layout.Polarisers, of application.PolarisersPage) {
	const edge, short, wide, off, long, half = 6, 30, 8, 4, 40, 12
	x, y, r := float64(at.Middle.X), float64(at.Middle.Y), float64(at.Stone)
	s.Disc(x, y, r, theme.Share(of.Share))
	s.Ring(x, y, r, edge, theme.Black)
	sin, cos := math.Sincos(float64(of.Turn) * math.Pi / 180)
	to := func(along, across float64) point {
		return point{x + along*sin + across*cos, y - along*cos + across*sin}
	}
	if of.Splits {
		// White under each, since the stone is as dark as black at times.
		for _, line := range [][]point{{to(short-r, 0), to(r-short, 0)}, {to(0, short-r), to(0, r-short)}} {
			screens.Strokes(s.Canvas, theme.White, wide+off, line)
		}
		screens.Strokes(s.Canvas, theme.Ordinary, wide, []point{to(short-r, 0), to(r-short, 0)})
		s.Dashed([]point{to(0, short-r), to(0, r-short)}, wide, atlas.Dashes{On: 26, Off: 12 + wide}, theme.Extraordinary)
	}
	s.Polygon([]point{to(r+off, 0), to(r+off+long, half+half/2), to(r+off+long, -half-half/2)}, theme.Black)
}

// polariser draws which way each of the two lets light swing, in the box's upper corners.
func (s *sheet) polariser(box image.Rectangle, first, second string) {
	const inside, down, px, wide = 24, 50, 36, 12
	const mid, half, flat, from, to = 110, 70, 90, 70, 190
	s.Label(first, image.Pt(box.Min.X+inside, box.Min.Y+down), box.Dx(), px, canvas.SansBold, canvas.Start)
	s.Label(second, image.Pt(box.Max.X-inside, box.Min.Y+down), box.Dx(), px, canvas.SansBold, canvas.End)
	s.Fill(image.Rect(box.Min.X+mid-half, box.Min.Y+flat-wide/2, box.Min.X+mid+half, box.Min.Y+flat+wide/2), theme.Black)
	s.Fill(image.Rect(box.Max.X-mid-wide/2, box.Min.Y+from, box.Max.X-mid+wide/2, box.Min.Y+to), theme.Black)
}

// lightCurve draws the light let through in a whole turn with where the stone stands now.
func (s *sheet) lightCurve(r image.Rectangle, of application.PolarisersPage) {
	const (
		edge, wide, dot, rim, room = 3, 6, 14, 3, 10
		px, side, highDown, under  = 32, 12, 26, 46
		quarters, tick, turn       = 4, 12, 360
	)
	s.Panel(r, 0, edge, theme.White, theme.Black)
	at := func(part, share float64) point {
		return point{float64(r.Min.X) + part*float64(r.Dx()), float64(r.Max.Y) - share*float64(r.Dy()-room)}
	}
	var line []point
	for i, share := range of.Curve {
		line = append(line, at(float64(i)/float64(len(of.Curve)-1), share))
	}
	screens.Strokes(s.Canvas, theme.Black, wide, line)
	s.Say(of.Bright, image.Pt(r.Min.X-side, r.Min.Y+highDown), px, canvas.Sans, theme.Black, canvas.End)
	s.Say(of.Dark, image.Pt(r.Min.X-side, r.Max.Y), px, canvas.Sans, theme.Black, canvas.End)
	for i := range quarters + 1 {
		x, a := r.Min.X+r.Dx()*i/quarters, canvas.Middle
		switch i {
		case 0:
			a = canvas.Start
		case quarters:
			a = canvas.End
		}
		s.Fill(image.Rect(x-edge/2, r.Max.Y, x+edge-edge/2, r.Max.Y+tick), theme.Black)
		s.Say(worded.Count(turn*i/quarters)+"°", image.Pt(x, r.Max.Y+under), px, canvas.Sans, theme.Black, a)
	}
	now := at(float64(of.Turn)/turn, of.Share)
	s.Disc(now[0], now[1], dot, theme.Black)
	s.Disc(now[0], now[1], dot-rim, theme.Shifted)
}
