package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkgem/internal/application"
	"inkgem/internal/ui/layout"
)

// asks is what a place asks for: an act and what it is of.
type asks struct {
	act atlas.Act
	at  int
}

// stepper draws a figure between the arrows that change it.
func (s *sheet) stepper(r image.Rectangle, of application.Stepper, less, more asks) {
	const (
		arrow, room         = 96, 8 // room is what is left free beside an arrow
		labelDown, sizeDown = 32, 76
	)
	left, right := atlas.Ends(r, arrow)
	s.Arrow(left, -1, of.Less, less.act, less.at)
	s.Arrow(right, 1, of.More, more.act, more.at)
	mid, wide := r.Min.X+r.Dx()/2, r.Dx()-2*(arrow+room)
	if s.WidthOf(of.Value, atlas.AxisPx, canvas.SansBold) > wide { // a long name takes the label's place too
		s.InTwo(of.Value, image.Pt(mid, r.Min.Y+r.Dy()/2), wide, atlas.LabelPx, canvas.SansBold, canvas.Middle)
		return
	}
	s.Shrunk(of.Label, image.Pt(mid, r.Min.Y+labelDown), wide, canvas.Sans, canvas.Middle, atlas.AppNamePx, atlas.LeastPx)
	s.Shrunk(of.Value, image.Pt(mid, r.Min.Y+sizeDown), wide, canvas.SansBold, canvas.Middle, atlas.LabelPx, atlas.AxisPx)
}

// steppers draws several, whose arrows ask with what they change.
func (s *sheet) steppers(at []image.Rectangle, of []application.CutStepper, less, more atlas.Act) {
	for i, step := range of {
		s.stepper(at[i], step.Stepper, asks{less, step.At}, asks{more, step.At})
	}
}

// choice draws a button as large as its label may be in it; on is one that stands out.
func (s *sheet) choice(r image.Rectangle, label string, on bool, act atlas.Act, at int) {
	const inside = 12
	px := s.Fitting(label, r.Dx()-inside-inside, canvas.SansBold, atlas.LongPx, atlas.AxisPx)
	if s.WidthOf(label, px, canvas.SansBold) > r.Dx()-inside-inside {
		s.Cut = append(s.Cut, label)
	}
	if on {
		screens.ButtonOn(s.Canvas, r, label, px)
	} else {
		screens.Button(s.Canvas, r, label, px)
	}
	s.Spot(r, act, at)
}

func (s *sheet) buttons(at []image.Rectangle, of ...atlas.Button) {
	for i, b := range of {
		s.choice(at[i], b.Label, false, b.Act, b.At)
	}
}

// told draws a passage and holds it to ending over a page's buttons.
func (s *sheet) told(words string, at layout.Told) {
	s.Para(words, image.Pt(at.X, at.TitleY), at.Room, at.Lines, at.Px, at.Step)
}

// titled draws the line over a page's parts.
func (s *sheet) titled(words string, at atlas.Column, px int) {
	s.Shrunk(words, image.Pt(at.X, at.TitleY), at.Room, canvas.SansBold, canvas.Start, px, atlas.LabelPx)
}

// figured draws figures where a page has them.
func (s *sheet) figured(rows []worded.Row, at layout.Figured) {
	s.Rows(rows, at.Column, at.TitleY, at.Step, at.Limit, atlas.SmallPx)
}

// stones draws the page a stone is chosen on, for either subject.
func (p *Painter) stones(h worded.Head, of application.Stones, pick atlas.Act, back ...atlas.Button) atlas.Drawn {
	s, at := p.head(h), p.g.Choices(len(of.Rows), len(back))
	s.titled(of.Title, at.Title, titlePx)
	s.Label(of.Words, image.Pt(at.Words.X, at.Words.TitleY), at.Words.Room, atlas.SmallPx, canvas.Sans, canvas.Start)
	for i, stone := range of.Rows {
		s.choice(at.Stones[i], stone.Name, stone.On, pick, i)
	}
	s.buttons(at.Buttons, back...)
	return s.Finish(h)
}

// titlePx is the size of the line over a page's parts.
const titlePx = 54
