package paint

import (
	"image"
	"image/color"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkgem/internal/application"
	"inkgem/internal/ui/layout"
	"inkgem/internal/ui/theme"
)

// TurnedButtons are the orders of the list of the stones that change colour, the one it is in
// standing out.
func TurnedButtons(order application.TurnOrder) (own []atlas.Button) {
	for i, label := range [...]string{"By name", "Strongest first", "No change"} {
		own = append(own, atlas.Button{Label: label, Act: SortTurned, At: i, On: application.TurnOrder(i) == order})
	}
	return own
}

// Turned draws a page of the stones that change colour as they are turned (FR-092), the one that
// has the stone last looked at where page is less than nought.
func (p *Painter) Turned(h worded.Head, of application.TurnedPage, page int) atlas.Drawn {
	s, at := p.head(h), p.g.Spectra.Turned
	s.told(of.Says, at.Says)
	turn := atlas.PlaceIn(len(of.Rows), len(at.Rows), page, of.Chosen)
	for i, row := range of.Rows[turn.From:turn.To] {
		s.turnedRow(at.Rows[i], row, at)
		s.Spot(at.Rows[i], OpenTurned, row.At)
	}
	own := TurnedButtons(of.Order)
	if on := &own[of.Order]; !p.g.Wide() { // white letters stand on one line, which has less room there
		on.Label, _, _ = strings.Cut(on.Label, " first")
	}
	s.Turning(turn, own...)
	return s.Finish(h)
}

// turnedRow draws a name with what is said under it, then its colours.
func (s *sheet) turnedRow(r image.Rectangle, of application.TurnedRow, at layout.TurnedList) {
	const namePx, notePx, wordsPx, apart, air, up, down, close = atlas.SmallPx, 32, 36, 16, 12, 14, 34, 34
	middle := r.Min.Y + r.Dy()/2
	if room := at.Name - air; of.Note == "" {
		s.InTwo(of.Name, image.Pt(r.Min.X, middle), room, namePx, canvas.SansBold, canvas.Start)
	} else {
		name, y := s.Broken(of.Name, room, smallest, canvas.SansBold), middle
		if len(name) > 1 { // two lines leave the note less room
			s.Label(name[0], image.Pt(r.Min.X, middle-close/2-up/2), room, smallest, canvas.SansBold, canvas.Start)
			of.Name, y = name[1], middle+close/2-up/2
		}
		s.Shrunk(of.Name, image.Pt(r.Min.X, y), room, canvas.SansBold, canvas.Start, map[bool]int{true: smallest, false: namePx}[len(name) > 1], smallest)
		s.Label(of.Note, image.Pt(r.Min.X, y+down), room, notePx, canvas.Sans, canvas.Start)
	}
	r.Min.X += at.Name
	for i, box := range atlas.Grid(r, application.MostTurned, 1, apart) {
		if i >= len(of.Colours) {
			break
		}
		beside := image.Pt(box.Min.X+at.Swatch+air, middle)
		s.swatch(image.Rect(box.Min.X, box.Min.Y, box.Min.X+at.Swatch, box.Max.Y), of.Colours[i].Tints)
		s.spread(of.Colours[i].Words, beside, box.Max.X-beside.X, wordsPx, up)
	}
}

// swatch draws the nearest hues to a colour side by side: a pale one in thin lines on white, a
// dark one crossed with black.
func (s *sheet) swatch(r image.Rectangle, of []application.Tint) {
	const edge, each, line = 4, 14, 5
	s.Fill(r, theme.White)
	for i, t := range of {
		part := image.Rect(r.Min.X+r.Dx()*i/len(of), r.Min.Y, r.Min.X+r.Dx()*(i+1)/len(of), r.Max.Y)
		crossed := theme.Black
		if t.Pale {
			crossed = tinted(t)
		} else {
			s.Fill(part, tinted(t))
		}
		for x := part.Min.X + each/2; (t.Pale || t.Dark) && x+line <= part.Max.X; x += each {
			s.Fill(image.Rect(x, part.Min.Y, x+line, part.Max.Y), crossed)
		}
	}
	s.Outline(r, edge, theme.Black)
}

// tinted is the colour of a tint that is not pale.
func tinted(t application.Tint) color.RGBA {
	switch {
	case t.White:
		return theme.White
	case t.Grey:
		return theme.Greyish
	}
	return theme.Hue(t.Hue)
}

// spread draws words about the height at.Y as large as px on one line, else smaller on as few
// as hold them.
func (s *sheet) spread(words string, at image.Point, room, px, up int) {
	const most, step = 3, 36
	if s.WidthOf(words, atlas.AxisPx, canvas.Sans) <= room {
		s.Shrunk(words, image.Pt(at.X, at.Y+up), room, canvas.Sans, canvas.Start, px, atlas.AxisPx)
		return
	}
	lines := s.Broken(words, room, smallest, canvas.Sans)
	first := at.Y + screens.LabelDrop(smallest) - (len(lines)-1)*step/2
	s.Para(words, image.Pt(at.X, first), room, most, smallest, step)
}

// Colours draws the colours of one stone (FR-092). says is what came of asking for its article,
// empty for nothing.
func (p *Painter) Colours(h worded.Head, of application.ColoursPage, says string) atlas.Drawn {
	const saidPx, saidStep, apart, titlePx, underTitle, sectionUp, notKnownPx = atlas.SmallPx, 52, 20, 40, 30, 70, 36
	s, at := p.head(h), p.g.Spectra.Along
	if !of.Block {
		at = p.g.Spectra.Unplaced
	}
	p.pictured(s, of.Likeness, at.Photo)
	left, y := of.Said, at.Under.TitleY
	if of.Block {
		left = s.paragraphs(of.Said, at.Beside, at.Foot, saidPx, saidStep, apart)
	} else {
		s.shown(of, at)
		if of.NotKnown != "" && !at.NotIn {
			s.Shrunk(of.NotKnown, image.Pt(at.Under.X, y), at.Under.Room, canvas.Sans, canvas.Start, notKnownPx, smallest)
			y = at.Under.TitleY + sectionUp
		}
		if len(left) > 0 {
			y = s.Para(left[0], image.Pt(at.Under.X, y), at.Under.Room, saidLines, saidPx, saidStep) + apart
			left = nil
		}
	}
	title := func(words string) {
		s.Shrunk(words, image.Pt(at.Under.X, y), at.Left, canvas.SansBold, canvas.Start, titlePx, atlas.AxisPx)
		y += underTitle
	}
	if of.Heated != "" {
		title("Before heating and after")
		y = s.Para(of.Heated, image.Pt(at.Under.X, y+underTitle), at.Under.Room, saidLines, saidPx, saidStep) + underTitle
	}
	beside := y
	if of.Title != "" {
		title(of.Title)
	}
	if of.Block {
		s.block(image.Pt(at.Under.X, y), at.Block, of.Along)
	}
	y = s.alongRows(of, at, y)
	if of.Others != nil {
		y = s.otherRows(of.Others, at, y)
	}
	y += toFigures
	if at.Side.Room == 0 && len(left) > 0 {
		for _, words := range left {
			y = s.Para(words, image.Pt(at.Under.X, y), at.Under.Room, saidLines, saidPx, saidStep) + apart
		}
		y += apart / 2
	}
	s.coloursFoot(of, at, beside, y)
	buttons := []atlas.Button{theStone}
	if of.Splits {
		buttons = append(buttons, atlas.Button{Label: "Two rays", Act: TwoRaysOf, At: of.At})
	}
	if of.Why {
		buttons = append(buttons, atlas.Button{Label: application.ItsWhy.String(), Act: OpenWhy, At: of.At})
	}
	s.Stepped(buttons, says)
	return s.Finish(h)
}

const (
	saidLines = 5  // of a passage under the photograph
	toFigures = 44 // from the parts over them
)

// coloursFoot draws the figures beside the parts of the page or under them, then what the
// swatches are where that has room.
func (s *sheet) coloursFoot(of application.ColoursPage, at layout.Colours, beside, y int) {
	const step, footPx, footStep, footLines, footUp, air = 56, 34, 46, 2, 40, 24
	foot := s.Broken(of.Foot, at.Under.Room, footPx, canvas.Sans)
	first := at.Low - (len(foot)-1)*footStep - footUp/2
	rows, from := at.Side, beside
	if at.Side.Room == 0 || len(of.Along) == 0 && len(of.Others) == 0 {
		rows, from = at.Under, y
	}
	limit := at.Low
	if room := first - footUp - air; y-toFigures < room {
		limit = room
		s.Para(of.Foot, image.Pt(at.Under.X, first), at.Under.Room, footLines, footPx, footStep)
	}
	s.Rows(of.Rows, rows, from, step, limit, atlas.SmallPx)
}

// paragraphs draws passages one under another while they have room; it answers those left.
func (s *sheet) paragraphs(of []string, at atlas.Column, foot, px, step, apart int) []string {
	y := at.TitleY
	for i, words := range of {
		lines := len(s.Broken(words, at.Room, px, canvas.Sans))
		if y+(lines-1)*step > foot {
			return of[i:]
		}
		y = s.Para(words, image.Pt(at.X, y), at.Room, lines, px, step) + apart
	}
	return nil
}

// shown draws what is told of a stone whose directions are not known over large swatches.
func (s *sheet) shown(of application.ColoursPage, at layout.Colours) {
	const up, overPx, wordsPx, down, gap = 18, 34, 38, 28, 20
	over := of.ShownOf
	if at.NotIn {
		over = strings.TrimPrefix(over+". "+of.NotKnown, ". ")
	}
	foot := at.Foot - gap
	if over != "" {
		foot -= overPx
		s.Shrunk(over, image.Pt(at.Beside.X, at.Foot-up), at.Beside.Room, canvas.Sans, canvas.Start, overPx, smallest)
	}
	s.leading(of.First, at.Beside, foot)
	for i, c := range of.Shown {
		r := at.Shown[i]
		s.swatch(r, c.Tints)
		s.InTwo(c.Words, image.Pt(r.Min.X+r.Dx()/2, r.Max.Y+down), r.Dx(), wordsPx, canvas.Sans, canvas.Middle)
	}
}

// block draws a crystal as a plain block with the directions named in it.
func (s *sheet) block(at image.Point, side int, along []application.AlongRow) {
	const deep, reach, slant, edge, line, px, air = 0.42, 0.27, 0.62, 5, 6, 44, 14
	d, x, y, wide := int(deep*float64(side)), at.X+edge, at.Y, side
	corner := func(across, down int) point { return point{float64(x + across), float64(y + down)} }
	for _, face := range [][]point{
		{corner(0, d), corner(wide, d), corner(wide, d+side), corner(0, d+side)},
		{corner(0, d), corner(d, 0), corner(wide+d, 0), corner(wide, d)},
		{corner(wide, d), corner(wide+d, 0), corner(wide+d, side), corner(wide, d+side)},
	} {
		screens.Strokes(s.Canvas, theme.Black, edge, closed(face))
	}
	mid, long := corner(wide/2, d+side/2), reach*float64(side)
	for _, a := range along {
		way := map[application.Way]point{application.Rightward: {1, 0}, application.Aslant: {slant, -slant}, application.Upward: {0, -1}}[a.Way]
		to := point{mid[0] + way[0]*long, mid[1] + way[1]*long}
		screens.Strokes(s.Canvas, theme.Black, line, []point{{mid[0] - way[0]*long, mid[1] - way[1]*long}, to})
		words, anchor := image.Pt(int(to[0])+air, int(to[1])-air), canvas.Start
		switch a.Way {
		case application.Rightward:
			words.Y += air + air
		case application.Upward:
			words.X, anchor = int(to[0]), canvas.Middle
		}
		s.Say(a.Axis, words, px, canvas.SansBold, theme.Black, anchor)
	}
}

// alongRows draws the colour of each direction, right of the block where there is one; it
// answers where the next part begins.
func (s *sheet) alongRows(of application.ColoursPage, at layout.Colours, y int) int {
	const deep, toRows, axisPx, axisDown, toSwatch, air, apart, wordsPx, up = 1.42, 90, 56, 16, 70, 24, 22, 46, 16
	x := at.Under.X
	if of.Block {
		x += int(deep*float64(at.Block)) + toRows
	}
	low := y
	if of.Block {
		low += int(deep * float64(at.Block))
	}
	for i, a := range of.Along {
		r := rectAt(x+toSwatch, y+i*at.Each, at.Swatch, at.Each-apart)
		middle := r.Min.Y + r.Dy()/2
		s.Say(a.Axis, image.Pt(x, middle+axisDown), axisPx, canvas.SansBold, theme.Black, canvas.Start)
		s.swatch(r, a.Tints)
		s.spread(a.Words, image.Pt(r.Max.X+air, middle), at.Under.X+at.Left-r.Max.X-air, wordsPx, up)
	}
	return max(low, y+len(of.Along)*at.Each)
}

// otherRows draws the colours of stones of other colours in the list; it answers where the next
// part begins.
func (s *sheet) otherRows(of []application.TurnedRow, at layout.Colours, y int) int {
	const apart = 16
	each := min(at.Each, (at.Low-y)/len(of))
	for i, row := range of {
		s.turnedRow(rectAt(at.Under.X, y+i*each, at.Left, each-apart), row, at.Rowed)
	}
	return y + len(of)*each
}

func rectAt(x, y, w, h int) image.Rectangle { return image.Rect(x, y, x+w, y+h) }
