package paint

import (
	"image"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkgem/internal/application"
	"inkgem/internal/ui/theme"
)

// Bands draws a page of what the stones take out of the light, the one that has the stone last
// looked at where page is less than nought (FR-080).
func (p *Painter) Bands(h worded.Head, of application.BandsPage, page int) atlas.Drawn {
	const (
		legendPx                     = 34
		namesUp, colourPx, colourOff = 18, 30, -38
		figuresPx, figuresStep, most = smallest, 34, 4
	)
	s, at := p.head(h), p.g.Spectra.Bands
	s.Label(of.Legend, image.Pt(at.Legend.X, at.Legend.TitleY), at.Legend.Room, legendPx, canvas.Sans, canvas.Start)
	s.coloursOver(at.Strips[0], at.Strips[1], at.Rows[0].Min.Y-namesUp, colourPx, colourOff, of.Scale.Names)
	turn := atlas.PlaceIn(len(of.Rows), len(at.Rows), page, of.Chosen)
	foot := 0
	for i, row := range of.Rows[turn.From:turn.To] {
		r := at.Rows[i]
		mid := r.Min.Y + r.Dy()/2
		s.nameIn(r, at.Name, row.Name, row.Under)
		strip := image.Rect(at.Strips[0], r.Min.Y, at.Strips[1], r.Max.Y)
		s.strip(strip, row.Strip)
		s.toldOff(strip, row.Strip)
		foot = r.Max.Y
		var lines []string
		for _, words := range []string{row.Clear, row.Faint} {
			if words != "" {
				lines = append(lines, s.Broken(words, at.Figures.Room, figuresPx, canvas.Sans)...)
			}
		}
		if len(lines) > most {
			s.Cut = append(s.Cut, strings.Join(lines, " "))
		}
		for j, l := range lines {
			s.Label(l, image.Pt(at.Figures.X, mid+screens.LabelDrop(figuresPx)+(2*j-len(lines)+1)*figuresStep/2), at.Figures.Room, figuresPx, canvas.Sans, canvas.End)
		}
		s.Spot(r, OpenRow, row.At)
	}
	s.scaled(at.Strips[0], at.Strips[1], foot, of.Scale.Axis)
	own := []atlas.Button{
		{Label: "By name", Act: SortBands, At: int(application.BandsByStone), On: of.Order == application.BandsByStone},
		{Label: "By colour of stone", Act: SortBands, At: int(application.ByItsColour), On: of.Order == application.ByItsColour},
		{Label: "By first band", Act: SortBands, At: int(application.ByFirstBand), On: of.Order == application.ByFirstBand},
	}
	if of.Picking {
		own[1].Label = "By colour" // so that four have room
		own = append(own, see(screens.BackLabel, application.OneRow))
	}
	earlier, later, strip := p.g.Stepped(len(own))
	s.Arrow(earlier, -1, turn.Page > 0, atlas.Turn, turn.Page-1)
	s.Arrow(later, 1, turn.Page < turn.Pages-1, atlas.Turn, turn.Page+1)
	s.Pressed(strip, own...)
	return s.Finish(h)
}

// nameIn draws a stone's name down the middle of a row, on two lines and smaller where it is
// long, over what tells it from another of its name.
func (s *sheet) nameIn(r image.Rectangle, at atlas.Column, name, under string) {
	const step, large, most = 35, 40, 2
	px, st := s.Fitting(name, at.Room, canvas.SansBold, atlas.KeyPx, smallest), canvas.SansBold
	lines := []string{name}
	if s.WidthOf(name, px, st) > at.Room {
		if lines = s.Broken(name, at.Room, px, st); s.widest(lines, px, st) > at.Room {
			st = canvas.Sans
		}
		if len(lines) > most {
			s.Cut = append(s.Cut, name)
		}
	}
	last := len(lines) - 1
	tall := last * step
	if under != "" {
		tall += large
	}
	y := r.Min.Y + (r.Dy()-tall)/2 + screens.LabelDrop(px)
	for i, l := range lines {
		s.Label(l, image.Pt(at.X, y+i*step), at.Room, px, st, canvas.Start)
	}
	if under != "" {
		s.Shrunk(under, image.Pt(at.X, y+last*step+large), at.Room, canvas.Sans, canvas.Start, underPx, smallest)
	}
}

// widest is how wide the widest of some lines is.
func (s *sheet) widest(lines []string, px int, st canvas.Style) (wide int) {
	for _, l := range lines {
		wide = max(wide, s.WidthOf(l, px, st))
	}
	return wide
}

// Row draws the light one stone lets through with another's under it (FR-080). says is what
// came of asking for its article, empty for nothing.
func (p *Painter) Row(h worded.Head, of application.RowPage, says string) atlas.Drawn {
	const (
		legendPx, namesUp, colourPx, colourOff    = atlas.KeyPx, 18, 34, -40
		toLabels, otherDown, toSays               = 60, 54, 30
		saysPx, sharedPx, sharedAside, sharedDown = 34, 34, 40, 50
	)
	s, at := p.head(h), p.g.Spectra.Row
	s.Shrunk(of.Says, image.Pt(at.Says.X, at.Says.TitleY), at.Says.Room, canvas.Sans, canvas.Start, legendPx, smallest)
	strip := at.Strip
	if len(of.Sentences) == 0 { // the strip has their room
		strip.Max.Y += at.Sentences.Foot - at.Sentences.TitleY
	}
	s.coloursOver(strip.Min.X, strip.Max.X, strip.Min.Y-namesUp, colourPx, colourOff, of.Scale.Names)
	s.strip(strip, of.Strip)
	s.toldOff(strip, of.Strip)
	s.scaled(strip.Min.X, strip.Max.X, strip.Max.Y, of.Scale.Axis)
	s.labelled(strip, strip.Max.Y+toLabels, of.RowStrip, 2)
	s.Passages(of.RowStrip.Sentences, 1, at.Sentences)

	other := of.Other
	x := s.Label(other.Name, image.Pt(at.Other.X, at.Other.TitleY), at.Other.Room, atlas.LongPx, canvas.SansBold, canvas.Start) + toSays
	s.Shrunk(other.Says, image.Pt(x, at.Other.TitleY), at.Other.X+at.Other.Room-x, canvas.Sans, canvas.Start, saysPx, smallest)
	s.strip(at.Under, other.Strip)
	s.toldOff(at.Under, other.Strip)
	y := at.Under.Max.Y
	if at.Scaled {
		s.scaled(at.Under.Min.X, at.Under.Max.X, y, of.Scale.Axis)
		y += otherDown
	}
	from := s.labelled(at.Under, y, other, 1)
	if of.Shared != "" {
		s.Label(of.Shared, image.Pt(from-sharedAside, y+sharedDown), at.Under.Dx(), sharedPx, canvas.Sans, canvas.End)
	}
	if at.Further.Room > 0 {
		s.Passages(other.Sentences, 1, at.Further)
	}
	seen := []string{of.Seen}
	if of.Missing != "" {
		seen = append(seen, of.Missing)
	}
	s.Passages(seen, len(seen), at.Seen)

	buttons := []atlas.Button{see("All the bands", application.AllBands)}
	if of.Why {
		buttons = append(buttons, atlas.Button{Label: "Why this colour", Act: WhyThisStone})
	}
	s.Stepped(append(buttons, see("Next to another", application.RowBeside)), says)
	return s.Finish(h)
}

// toldOff says in the grey of a strip that nobody knows what is there, where it has room.
func (s *sheet) toldOff(r image.Rectangle, of application.Strip) {
	const px, air = 32, 20
	for _, part := range of {
		from, to := placed(r, part.From, 0)[0], placed(r, part.To, 0)[0]
		if part.Kind == application.NotTold && int(to-from) > s.WidthOf(worded.NotKnown, px, canvas.Sans)+air {
			s.Label(worded.NotKnown, image.Pt(int(from+to)/2, r.Min.Y+r.Dy()/2+screens.LabelDrop(px)), int(to-from), px, canvas.Sans, canvas.Middle)
		}
	}
}

// bandWords is a band's label where it goes: the middle of its words, that of its band, how wide
// it is and the line it stands on.
type bandWords struct {
	application.BandLabel
	x, at, wide, line int
}

// labelled draws the bands of a strip under it, each at its place, on so many lines: its figures
// over what is told of it where there are two and that has room, else both on one line. Where
// the ends of the light let through have no room they are left to the strip; where the bands
// have none either they are listed. It answers where the first of them begins.
func (s *sheet) labelled(r image.Rectangle, y int, of application.RowStrip, lines int) int {
	const (
		large, under, small   = atlas.LongPx, 36, 34
		first, further, near  = 50, 78, 42
		tickFrom, tick, thick = 4, 14, 5
	)
	mark := func(b bandWords) {
		if b.Band {
			s.Fill(image.Rect(b.at-thick/2, y+tickFrom, b.at+thick/2, y+tickFrom+tick), theme.Black)
		}
	}
	if lines > 1 {
		all, fits := s.inLines(r, of.Labels, func(l application.BandLabel) int {
			return max(s.WidthOf(l.Words, large, canvas.SansBold), s.WidthOf(l.Under, under, canvas.Sans))
		}, 1)
		if fits {
			for _, b := range all {
				mark(b)
				s.Say(b.Words, image.Pt(b.x, y+further), large, canvas.SansBold, theme.Black, canvas.Middle)
				s.Say(b.Under, image.Pt(b.x, y+further+near), under, canvas.Sans, theme.Black, canvas.Middle)
			}
			return r.Min.X
		}
	}
	joined := func(l application.BandLabel) string { return strings.TrimSpace(l.Words + " " + l.Under) }
	bands := of.Labels[1:] // the first is of where the light ends
	tries := [][]application.BandLabel{bands}
	if lines > 1 {
		tries = [][]application.BandLabel{of.Labels, bands}
	}
	for _, labels := range tries {
		for n := 1; n <= lines; n++ {
			all, fits := s.inLines(r, labels, func(l application.BandLabel) int { return s.WidthOf(joined(l), small, canvas.SansBold) }, n)
			if !fits || len(all) == 0 {
				continue
			}
			for _, b := range all {
				mark(b)
				s.Say(joined(b.BandLabel), image.Pt(b.x, y+first+b.line*near), small, canvas.SansBold, theme.Black, canvas.Middle)
			}
			return all[0].x - all[0].wide/2
		}
	}
	s.Shrunk(of.Listed, image.Pt(r.Min.X, y+first), r.Dx(), canvas.SansBold, canvas.Start, small, smallest)
	return r.Min.X
}

// inLines puts labels under their bands on so many lines in turn. Those that would run into each
// other are moved apart, no further than has a band's mark at the end of its own words; false
// where that is not enough.
func (s *sheet) inLines(r image.Rectangle, of []application.BandLabel, wide func(application.BandLabel) int, lines int) ([]bandWords, bool) {
	const apart, past = 28, 16
	out := make([]bandWords, len(of))
	for line := range lines {
		var on []*bandWords
		for i := line; i < len(of); i += lines {
			out[i] = bandWords{BandLabel: of[i], at: r.Min.X + int(of[i].At*float64(r.Dx())), wide: wide(of[i]), line: line}
			on = append(on, &out[i])
		}
		if !apartIn(on, r, apart) {
			return nil, false
		}
		for _, b := range on {
			if max(b.x-b.at, b.at-b.x) > b.wide/2+past {
				return nil, false
			}
		}
	}
	return out, true
}

// apartIn moves labels in a row off each other by as little as does it: those that touch stand
// together about the middle of where they would be.
func apartIn(on []*bandWords, r image.Rectangle, apart int) bool {
	type run struct{ from, to, start int } // its labels and where it begins
	var runs []run
	width := func(g run) (w int) {
		for _, b := range on[g.from:g.to] {
			w += b.wide + apart
		}
		return w - apart
	}
	place := func(g run) run {
		off, sum := 0, 0
		for _, b := range on[g.from:g.to] {
			sum += b.at - b.wide/2 - off
			off += b.wide + apart
		}
		g.start = max(r.Min.X, min(sum/(g.to-g.from), r.Max.X-width(g)))
		return g
	}
	for i := range on {
		g := place(run{from: i, to: i + 1})
		for len(runs) > 0 && runs[len(runs)-1].start+width(runs[len(runs)-1])+apart > g.start {
			g = place(run{from: runs[len(runs)-1].from, to: g.to})
			runs = runs[:len(runs)-1]
		}
		runs = append(runs, g)
	}
	for _, g := range runs {
		x := g.start
		for _, b := range on[g.from:g.to] {
			b.x = x + b.wide/2
			x += b.wide + apart
		}
		if x-apart > r.Max.X {
			return false
		}
	}
	return true
}
