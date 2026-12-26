package paint

import (
	"image"
	"image/color"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkgem/internal/application"
	"inkgem/internal/ui/theme"
)

// Beside draws two to four gemstones side by side (FR-026).
func (p *Painter) Beside(h worded.Head, of application.BesidePage) atlas.Drawn {
	const inside, top, edge = 10, 6, 10
	s, at := p.head(h), p.g.Gemstones.Beside
	shown := make([]atlas.Shown, len(of.Of))
	for i, stone := range of.Of {
		r := at.Heads[i]
		shown[i] = s.likeness(stone.Likeness, image.Rect(r.Min.X+inside, r.Min.Y+top, r.Max.X-inside, r.Min.Y+at.Photo))
	}
	s.Photographs(p.photographs, true, true, shown...)
	for i, stone := range of.Of {
		r := at.Heads[i]
		s.InTwo(stone.Name, image.Pt(r.Min.X+r.Dx()/2, at.NameY), r.Dx()-edge, atlas.KindPx, canvas.SansBold, canvas.Middle)
		s.Spot(r, TapBeside, i)
	}
	if of.More && of.Asks == "" {
		const across, tall = 20, 130
		r := at.Heads[len(of.Of)]
		mid := r.Min.Y + r.Dy()/2
		s.Choice(image.Rect(r.Min.X+across, mid-tall/2, r.Max.X-across, mid+tall/2), "Add a stone", false, AddBeside, 0)
	}
	s.asked(of.Asks, at.Side)
	s.compared(of.Rows)
	switch {
	case of.Asks != "":
		s.Pressed(s.g.Along(1), atlas.Button{Label: screens.BackLabel, Act: BackToBeside})
	case of.Fewer:
		s.Pressed(s.g.Along(3), atlas.Button{Label: "Change a stone", Act: ChangeOne}, atlas.Button{Label: "Take one away", Act: TakeOneAway}, atlas.Button{Label: rankThem, Act: SeeRanking})
	default:
		s.Pressed(s.g.Along(2), atlas.Button{Label: "Change a stone", Act: ChangeOne}, atlas.Button{Label: rankThem, Act: SeeRanking})
	}
	return s.Finish(h)
}

// asked is what a tap on one of them answers.
func (s *sheet) asked(words string, r image.Rectangle) {
	const px, step, down, right = atlas.LongPx, atlas.LongStep, 60, 20
	if words == "" {
		return
	}
	for i, l := range s.Broken(words, r.Dx()-right, px, canvas.SansBold) {
		s.Label(l, image.Pt(r.Min.X, r.Min.Y+down+i*step), r.Dx()-right, px, canvas.SansBold, canvas.Start)
	}
}

// compared draws the figures of each, a row for each of them.
func (s *sheet) compared(rows []application.BesideRow) {
	const wide, right = 3, 8
	at := s.g.Gemstones.Beside
	for i, row := range rows {
		top := at.Rows.Min.Y + at.Rows.Dy()*i/len(rows)
		foot := at.Rows.Min.Y + at.Rows.Dy()*(i+1)/len(rows)
		s.Fill(image.Rect(at.Rows.Min.X, top, at.Rows.Max.X, top+wide), theme.Line)
		s.celled(image.Rect(at.Side.Min.X, top, at.Side.Max.X-right, foot), row.Name, row.Name, row.Note, at.LabelPx, canvas.SansBold, canvas.Start)
		for j, cell := range row.Cells {
			head := at.Heads[j]
			s.celled(image.Rect(head.Min.X+right, top, head.Max.X-right, foot), cell.Text, cell.Short, cell.Under, atlas.SmallPx, canvas.Sans, canvas.Middle)
		}
	}
	for _, head := range at.Heads {
		s.Fill(image.Rect(head.Min.X, head.Min.Y, head.Min.X+wide, at.Rows.Max.Y), theme.Line)
	}
}

// celled draws words in the middle of a cell's height with a smaller note under them; where
// all of them have no room, those in short.
func (s *sheet) celled(r image.Rectangle, words, short, note string, px int, st canvas.Style, a canvas.Anchor) {
	const step, noteStep, edge = 38, 38, 4
	room, tall := s.g.Gemstones.Beside.Lines, r.Dy()-edge
	var notes []string
	if note != "" {
		notes = s.Broken(note, r.Dx(), smallest, canvas.Sans)
		tall -= len(notes) * noteStep
	}
	if room = min(room, tall/step); room < 1 {
		s.Cut = append(s.Cut, note)
	}
	room = max(1, room)
	lines := s.linesOf(words, r.Dx(), room, &px, st)
	if lines == nil {
		lines = s.linesOf(short, r.Dx(), room, &px, st)
	}
	if lines == nil {
		s.Cut = append(s.Cut, words)
		return
	}
	x := r.Min.X
	if a == canvas.Middle {
		x += r.Dx() / 2
	}
	whole := (len(lines)-1)*step + len(notes)*noteStep
	y := r.Min.Y + (r.Dy()-whole)/2 + screens.LabelDrop(px)
	for _, l := range lines {
		s.Label(l, image.Pt(x, y), r.Dx(), px, st, a)
		y += step
	}
	for i, l := range notes {
		s.Label(l, image.Pt(x, y-step+(i+1)*noteStep), r.Dx(), smallest, canvas.Sans, a)
	}
}

// linesOf are words as large as they fit in so many lines at most, one line sooner than
// large; nil where they do not. px becomes their size.
func (s *sheet) linesOf(words string, room, most int, px *int, st canvas.Style) []string {
	if size := s.Fitting(words, room, st, *px, smallPx); s.WidthOf(words, size, st) <= room {
		*px = size
		return []string{words}
	}
	if lines := s.Parted(words, room, smallPx, st); len(lines) <= most {
		*px = smallPx
		return lines
	}
	return nil
}

// Ranked draws a page of the gemstones by one figure with a bar for each on its scale, the
// part that is a range in a colour of its own; the page that has the stone last looked at
// where page is less than nought (FR-027, FR-028).
func (p *Painter) Ranked(h worded.Head, of application.RankedPage, page int) atlas.Drawn {
	const parts, up, down, tick = 100, 22, 78, 20
	s, at := p.head(h), p.g.Gemstones.Ranked
	for f, choice := range of.Choices {
		s.Choice(at.Choices[f], choice.Name, choice.On, RankBy, f)
	}
	along := func(v float64) int { return at.Bars[0] + int(v*float64(at.Bars[1]-at.Bars[0])) }
	turn := atlas.PlaceIn(len(of.Rows), len(at.Rows), page, of.Chosen)
	foot := at.Rows[turn.To-turn.From-1].Max.Y
	for _, t := range of.Ticks {
		x := along(t.At)
		s.Fill(image.Rect(x, at.Rows[0].Min.Y-tick, x+2, foot), theme.Line)
		s.Label(t.Label, image.Pt(x, at.TicksY), at.Bars[1]-at.Bars[0], smallPx, canvas.Sans, canvas.Middle)
	}
	for i, row := range of.Rows[turn.From:turn.To] {
		r := at.Rows[i]
		bar := image.Rect(along(0), r.Min.Y+r.Dy()*up/parts, along(row.Low), r.Min.Y+r.Dy()*down/parts)
		reach := bar
		reach.Min.X, reach.Max.X = along(row.Low), along(row.High)
		s.edged(bar, theme.Known)
		s.edged(reach, theme.Reach)
		s.rankedWords(row, r, bar, reach)
		s.Spot(r, OpenGemstone, row.At)
	}
	s.Passages([]string{of.Words}, 1, at.Words)
	s.Turning(turn, atlas.Button{Label: of.Order, Act: TurnRanking})
	return s.Finish(h)
}

// edged fills a part of a bar and draws its edge, so that a pale one stands out from the
// page; one with no length is not drawn.
func (s *sheet) edged(r image.Rectangle, col color.Color) {
	if r.Dx() <= 0 {
		return
	}
	s.Fill(r, col)
	s.Outline(r, screens.ButtonEdge, theme.Black)
}

// rankedWords are a row's name, its figure and whose that is where it is not the stone's own:
// on the bar where that is long enough, else after it (FR-025).
func (s *sheet) rankedWords(row application.RankedRow, r, bar, reach image.Rectangle) {
	const inside, named, most = 12, 14, atlas.LabelPx
	mid := r.Min.Y + r.Dy()/2
	y := mid + screens.LabelDrop(most)
	room := s.g.Gemstones.Ranked.Bars[0] - r.Min.X - named
	s.InTwo(row.Name, image.Pt(r.Min.X, mid), room, most, canvas.SansBold, canvas.Start)
	s.Shrunk(row.Value, image.Pt(r.Max.X, y), r.Max.X-s.g.Gemstones.Ranked.Bars[1]-named, canvas.SansBold, canvas.End, most, smallest)
	if row.Of == "" {
		return
	}
	drop := mid + screens.LabelDrop(smallest)
	if s.WidthOf(row.Of, smallest, canvas.SansBold)+2*inside <= bar.Dx() {
		s.Say(row.Of, image.Pt(bar.Min.X+inside, drop), smallest, canvas.SansBold, theme.White, canvas.Start)
		return
	}
	s.Say(row.Of, image.Pt(max(bar.Max.X, reach.Max.X)+inside, drop), smallest, canvas.SansBold, theme.Black, canvas.Start)
}
