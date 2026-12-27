package paint

import (
	"image"
	"image/color"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/screens"

	"inkgem/internal/application"
	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/identify"
	"inkgem/internal/ui/layout"
	"inkgem/internal/ui/theme"
)

// What a tap on a page of what fits asks for.
const (
	TypeFigure atlas.Act = IdentifyActs + iota // the figure to type
	LessFigure                                 // the one to be a step less
	MoreFigure                                 // the one to be a step more
	ClearReading
	SetRays
	SetColour
	ClearMeasured
	SeeWhatFits
	ChangeMeasured
	OpenCandidate // the gemstone's place in the list
	FigureKey     // the key's place on the pad
	PutTyped
	LeaveTyped
	WithoutTyped
	TakeBack // what was set before a stone of the reader's own
)

// boxPx is the size of the name of what is measured, headPx that over a list's columns.
const (
	boxPx  = 50
	headPx = 36
)

// Measures draws what the reader measured, the page the subject opens on (FR-070).
func (p *Painter) Measures(h worded.Head, of application.MeasuresPage) atlas.Drawn {
	s, at := p.head(h), p.g.Identify
	if of.Asks {
		s.asks(of.Title, at.Title)
	} else {
		s.titled(of.Title, at.Title, boxPx)
	}
	for i, r := range of.Readings {
		s.reading(at.Readings[i], r)
	}
	s.rays(at.Rays, of.Rays)
	s.colours(at.Colour, of.Colour)
	clear, fits := atlas.Button{Label: "Clear all", Act: ClearMeasured}, atlas.Button{Label: "What fits", Act: SeeWhatFits}
	if of.Before {
		s.buttons(at.Offered, clear, atlas.Button{Label: "What you set before", Act: TakeBack}, fits)
	} else {
		s.buttons(at.Buttons, clear, fits)
	}
	return s.Finish(h)
}

// asks says in the place of a title what is needed first.
func (s *sheet) asks(words string, at atlas.Column) {
	const lines, up = 2, 26
	s.Warn(words, image.Pt(at.X, at.TitleY-up), at.Room, lines)
}

// reading draws a number that may have been read off. The figure between two arrows opens
// the number pad.
func (s *sheet) reading(at layout.Measured, of application.ReadingRow) {
	s.boxed(at.Box, at.Name, of.Test.String())
	s.Label(of.How, image.Pt(at.Name.X, at.HowY), at.Name.Room, atlas.AxisPx, canvas.Sans, canvas.Start)
	for _, side := range []struct {
		r    image.Rectangle
		what application.Stepper
		f    application.Figure
	}{{at.Value, of.Value, application.FigureOf(of.Test, false)}, {at.Off, of.Off, application.FigureOf(of.Test, true)}} {
		s.typable(side.r, side.what, side.f)
	}
	if !at.Clear.Empty() {
		s.choice(at.Clear, "Clear", false, ClearReading, int(of.Test))
	}
}

// typable draws a stepper whose figure is a button to the number pad.
func (s *sheet) typable(r image.Rectangle, of application.Stepper, f application.Figure) {
	const arrow, short = 96, "within" // what stands for "give or take" where that does not fit
	mid := image.Rect(r.Min.X+arrow, r.Min.Y, r.Max.X-arrow, r.Max.Y)
	screens.Boxed(s.Canvas, mid, screens.ButtonEdge)
	if s.WidthOf(of.Label, atlas.AppNamePx, canvas.Sans) > mid.Dx()-screens.ButtonEdge*2 {
		of.Label = short
	}
	s.stepper(r, of, asks{LessFigure, int(f)}, asks{MoreFigure, int(f)})
	s.Spot(mid, TypeFigure, int(f))
}

// boxed draws the box of something measured with its name.
func (s *sheet) boxed(r image.Rectangle, at atlas.Column, name string) {
	screens.Boxed(s.Canvas, r, screens.ButtonEdge)
	s.Shrunk(name, image.Pt(at.X, at.TitleY), at.Room, canvas.SansBold, canvas.Start, boxPx, atlas.LongPx)
}

// rays draws how many rays there are inside.
func (s *sheet) rays(at layout.Rayed, now gems.Rays) {
	s.boxed(at.Box, at.Name, identify.Rays.String())
	for i, a := range []struct {
		label string
		of    gems.Rays
	}{{"One", gems.One}, {"Two", gems.Two}, {"Not tested", gems.Untold}} {
		s.choice(at.Answers[i], a.label, a.of == now, SetRays, int(a.of))
	}
}

// colours draws the box of the colour.
func (s *sheet) colours(at layout.Coloured, now gems.Colour) {
	s.boxed(at.Box, at.Name, identify.Colour.String())
	s.Label("it never rules a stone out", image.Pt(at.NoteX, at.Name.TitleY), at.Box.Max.X-at.NoteX, atlas.AxisPx, canvas.Sans, canvas.Start)
	s.colourChoices(at.Each, now, SetColour)
}

// colourChoices draws the colours a stone may have, then the choice of none. The one chosen
// has a thick edge and bold letters.
func (s *sheet) colourChoices(each []image.Rectangle, now gems.Colour, set atlas.Act) {
	const thin, thick, inside, wide, rim, plain, after, down = 4, 12, 16, 60, 3, 24, 14, 14
	for i, r := range each {
		c := gems.Colour(i+1) % gems.Colours // the one for none is the first of them
		edge, style := float64(thin), canvas.Sans
		if c == now {
			edge, style = thick, canvas.SansBold
		}
		s.Panel(r, 0, edge, theme.White, theme.Black)
		x := r.Min.X + plain
		if look, ok := theme.Look(c); ok {
			box := image.Rect(r.Min.X+inside, r.Min.Y+inside, r.Min.X+inside+wide, r.Max.Y-inside)
			s.Panel(box, 0, rim, look, theme.Black)
			x = box.Max.X + after
		}
		s.Label(c.String(), image.Pt(x, r.Min.Y+r.Dy()/2+down), r.Max.X-thick-x, atlas.LabelPx, style, canvas.Start)
		s.Spot(r, set, int(c))
	}
}

// padded are what the parts of a number pad ask for.
type padded struct{ key, leave, without, put atlas.Act }

// Entry draws the number pad with a figure on it.
func (p *Painter) Entry(h worded.Head, of application.EntryPage) atlas.Drawn {
	return p.entry(h, of, padded{FigureKey, LeaveTyped, WithoutTyped, PutTyped})
}

func (p *Painter) entry(h worded.Head, of application.EntryPage, does padded) atlas.Drawn {
	const typedPx, refusedLines = 84, 4
	s, at := p.head(h), p.g.Identify.Pad
	s.titled(of.Title, at.Title, titlePx)
	keys.Typed(s.Canvas, at.Typed, of.Typed, typedPx)
	s.Label(of.Range, image.Pt(at.Title.X, at.RangeY), at.Title.Room, atlas.LongPx, canvas.Sans, canvas.Start)
	board := at.Keys()
	keys.Draw(s.Canvas, board)
	for i, k := range board {
		s.Spot(k.Box, does.key, i)
	}
	s.told(of.How, at.How)
	if of.Refused != "" {
		s.Warn(of.Refused, image.Pt(at.Refused.X, at.Refused.TitleY), at.Refused.Room, refusedLines)
	}
	s.buttons(at.Buttons, atlas.Button{Label: leaveIt, Act: does.leave}, atlas.Button{Label: of.Without, Act: does.without}, atlas.Button{Label: "Set it", Act: does.put})
	return s.Finish(h)
}

// leaveIt is the button that goes back from what is being set.
const leaveIt = "Leave it as it was"

// identifyTile draws what four measurements say of a stone.
func (s *sheet) identifyTile(r image.Rectangle, _ application.IdentifyTile) {
	const inside, wide, edge, most, apart, label, says = 4, 188, 4, 100, 8, 36, 34
	rows := []struct {
		label, says string
		col         color.Color
	}{{"Index", "fits", theme.Fits}, {"Weight", "fits", theme.Fits}, {"Colour", "conflicts", theme.Conflicts}}
	step := min(most, r.Dy()/len(rows))
	first := r.Min.Y + (r.Dy()-step*len(rows))/2
	for i, row := range rows {
		box := screens.Rect(r.Max.X-inside-wide, first+i*step, wide, step-apart)
		baseline := box.Min.Y + box.Dy()/2 + says/3
		s.Label(row.label, image.Pt(r.Min.X+inside, baseline), r.Dx()-wide-inside-inside, label, canvas.Sans, canvas.Start)
		s.Panel(box, 0, edge, row.col, theme.Black)
		s.Label(row.says, image.Pt(box.Min.X+wide/2, baseline), wide, says, canvas.SansBold, canvas.Middle)
	}
}
