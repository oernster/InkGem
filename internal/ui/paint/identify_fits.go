package paint

import (
	"image"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	shared "remarkablepro-common/ui/theme"

	"inkgem/internal/application"
	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/identify"
	"inkgem/internal/ui/layout"
	"inkgem/internal/ui/theme"
)

// inTwo are the heads of the columns where a column is too narrow for one line.
var inTwo = [identify.Tests][2]string{{"Index", ""}, {"Second", "index"}, {"Specific", "gravity"}, {"Birefrin-", "gence"}, {"Rays", "inside"}, {"Colour", ""}}

// Sizes on the list of the gemstones.
const (
	rowInside = 8  // from a row's edge to what is in it
	markEdge  = 3  // of the box of an answer
	markGap   = 12 // from an answer to its figure and from a column to the next
	markTall  = 56 // an answer with its figure under it
	againstPx = atlas.AxisPx
	lineStep  = 36 // from a line of a figure to the next
)

// listing is how the columns of the list stand: Beside has a figure beside its answer, else
// under it.
type listing struct {
	at     layout.Fits
	beside bool
	names  int // how wide
	each   int // from one column to the next
	mark   int // how wide an answer is
	first  int // where the rows start
}

// listing has the figures beside their answers where there are few measurements and each
// word has room there. The colour comes last and has no figure, so it takes less.
func (s *sheet) listing(at layout.Fits, of application.FitsPage) listing {
	const one, two = 52, 88 // the head with one line and with two
	columns := len(of.Tests)
	if columns <= at.MostBeside {
		l := listing{at: at, beside: true, names: at.Names, first: at.Top + one, mark: at.Mark}
		room, figures := at.Title.Room-l.names, columns
		if of.Tests[columns-1] == identify.Colour {
			room, figures = room-at.Colour, columns-1
		}
		l.each = room / max(figures, at.MostBeside-1)
		if s.roomBeside(l, of.Rows) {
			return l
		}
	}
	l := listing{at: at, names: at.Many, first: at.Top + two}
	l.each = (at.Title.Room - l.names) / columns
	l.mark = l.each - markGap
	return l
}

func (s *sheet) roomBeside(l listing, rows []application.FitRow) bool {
	for _, r := range rows {
		for _, c := range r.Cells {
			for _, line := range s.figureLines(c, l.figures()) {
				if s.WidthOf(line, againstPx, canvas.Sans) > l.figures() {
					return false
				}
			}
		}
	}
	return true
}

// figures is how wide a figure beside its answer may be.
func (l listing) figures() int {
	const after = 6 // it
	return l.each - l.mark - markGap - after
}

// column is where the cells of a measurement start.
func (l listing) column(i int) int { return l.at.Title.X + l.names + i*l.each }

// listed is a gemstone with its words broken into lines and how tall it is with them.
type listed struct {
	name  []string
	px    int
	cells [][]string
	tall  int
}

// Fits draws a page of the gemstones held against what was measured (FR-071 to FR-075).
// Rows are as tall as their words ask, so a page holds as many as there is room for.
func (p *Painter) Fits(h worded.Head, of application.FitsPage, page int) atlas.Drawn {
	const saysDown, saysLine, saysAfter, saysLines = 54, 50, 24, 2
	s := p.head(h)
	l := s.listing(p.g.Identify.Fits, of)
	s.heldAgainst(of.Title, l.at.Title)
	s.columns(l, of.Tests)
	if of.Says != "" { // over the first of the rows
		s.Warn(of.Says, image.Pt(l.at.Title.X, l.first+saysDown), l.at.Title.Room, saysLines)
		l.first += saysAfter + saysLine*len(s.Broken(of.Says, l.at.Title.Room, atlas.SmallPx, canvas.SansBold))
	}
	rows := make([]listed, len(of.Rows))
	for i, r := range of.Rows {
		rows[i] = s.listed(l, r)
	}
	starts := paged(rows, l.at.Foot-l.first)
	page = min(page, len(starts)-1)
	to := len(rows)
	if page+1 < len(starts) {
		to = starts[page+1]
	}
	y := l.first
	for i := starts[page]; i < to; i++ {
		s.candidate(l, y, of.Rows[i], rows[i], i)
		y += rows[i].tall
	}
	s.told(of.Words, l.at.Words)
	s.Pager(page, len(starts))
	s.choice(l.at.Change, "Change what you measured", false, ChangeMeasured, 0)
	return s.Finish(h)
}

// paged is the first row of each page in the room there is.
func paged(rows []listed, room int) []int {
	starts, used := []int{0}, 0
	for i, r := range rows {
		if used+r.tall > room && used > 0 {
			starts, used = append(starts, i), 0
		}
		used += r.tall
	}
	return starts
}

// heldAgainst draws what was set over the list, in two smaller lines where it is long.
func (s *sheet) heldAgainst(words string, at atlas.Column) {
	const from, up, step, lines = 46, 31, 39, 2
	if px := s.Fitting(words, at.Room, canvas.SansBold, from, atlas.AxisPx); s.WidthOf(words, px, canvas.SansBold) <= at.Room {
		s.Label(words, image.Pt(at.X, at.TitleY), at.Room, px, canvas.SansBold, canvas.Start)
		return
	}
	all := s.Broken(words, at.Room, atlas.AxisPx, canvas.SansBold)
	if len(all) > lines {
		s.Cut = append(s.Cut, words)
	}
	for i, line := range all {
		s.Label(line, image.Pt(at.X, at.TitleY-up+i*step), at.Room, atlas.AxisPx, canvas.SansBold, canvas.Start)
	}
}

// columns draws the black head of the list.
func (s *sheet) columns(l listing, tests []identify.Test) {
	const inside, up, step = 14, 15, 36
	at := l.at
	s.Fill(image.Rect(at.Title.X, at.Top, at.Title.X+at.Title.Room, l.first), theme.Black)
	y := l.first - up
	say := func(words string, x, y, room int) {
		if s.WidthOf(words, headPx, canvas.SansBold) > room {
			s.Cut = append(s.Cut, words)
		}
		s.Say(words, image.Pt(x+inside, y), headPx, canvas.SansBold, theme.White, canvas.Start)
	}
	say("Gemstone", at.Title.X, y, l.names-inside)
	for i, t := range tests {
		x := l.column(i)
		switch two := inTwo[t]; {
		case l.beside || two[1] == "":
			say(t.String(), x, y, l.each-inside)
		default:
			say(two[0], x, y-step, l.each-inside)
			say(two[1], x, y, l.each-inside)
		}
	}
}

// listed breaks a row's words and says how tall it is.
func (s *sheet) listed(l listing, of application.FitRow) (r listed) {
	const nameStep = 6 // over the size
	from := atlas.SmallPx
	if l.beside {
		from = atlas.LongPx
	}
	r.name, r.px = s.named(of.Name, l.names-markGap, from)
	r.tall = max(l.at.Row, len(r.name)*(r.px+nameStep)+rowInside*2)
	room, over := l.each-markGap, markTall
	if l.beside {
		room, over = l.figures(), 0
	}
	for _, c := range of.Cells {
		lines := s.figureLines(c, room)
		r.cells = append(r.cells, lines)
		r.tall = max(r.tall, over+len(lines)*lineStep+rowInside*2)
	}
	return r
}

// figureLines breaks a figure into lines, a range before its second end, with the mineral
// it is of under it. A cell with no figure has none.
func (s *sheet) figureLines(c application.FitCell, room int) (out []string) {
	low, high, isRange := strings.Cut(c.Against, gems.Over)
	parts := []string{c.Against, c.Of}
	if isRange && s.WidthOf(c.Against, againstPx, canvas.Sans) > room {
		parts = []string{low, strings.TrimSpace(gems.Over) + " " + high, c.Of}
	}
	for _, words := range parts {
		if words != "" {
			out = append(out, s.Broken(words, room, againstPx, canvas.Sans)...)
		}
	}
	return out
}

// named breaks a name into lines at a size its longest word fits at, also after a hyphen.
func (s *sheet) named(name string, room, px int) (lines []string, size int) {
	const mark = "-"
	broken := func(px int) (out []string, fits bool) {
		row := ""
		fits = true
		for _, word := range strings.SplitAfter(strings.ReplaceAll(name, mark, mark+" "), " ") {
			longer := row + word
			if strings.HasSuffix(strings.TrimSpace(row), mark) {
				longer = strings.TrimSpace(row) + word
			}
			if row != "" && s.WidthOf(strings.TrimSpace(longer), px, canvas.SansBold) > room {
				out = append(out, strings.TrimSpace(row))
				longer = word
			}
			fits = fits && s.WidthOf(strings.TrimSpace(longer), px, canvas.SansBold) <= room
			row = longer
		}
		return append(out, strings.TrimSpace(row)), fits
	}
	for size = px; size > atlas.LeastPx; size-- {
		if out, fits := broken(size); fits {
			return out, size
		}
	}
	lines, _ = broken(size)
	return lines, size
}

// candidate draws a gemstone with what each measurement says of it. A tap on it opens the
// gemstone.
func (s *sheet) candidate(l listing, y int, of application.FitRow, r listed, at int) {
	const nameStep, rule = 6, 2
	x, w := l.at.Title.X, l.at.Title.Room
	row := screens.Rect(x, y, w, r.tall)
	s.lines(r.name, image.Pt(x, y+r.tall/2), l.names-markGap, r.px, r.px+nameStep, canvas.SansBold)
	for i, c := range of.Cells {
		at := l.column(i)
		box := image.Rect(at, y+rowInside, at+l.mark, y+rowInside+markTall)
		if l.beside {
			box.Max.Y = row.Max.Y - rowInside
		}
		s.answer(box, c.Answer)
		if l.beside {
			s.lines(r.cells[i], image.Pt(box.Max.X+markGap, y+r.tall/2), l.figures(), againstPx, lineStep, canvas.Sans)
			continue
		}
		mid := box.Max.Y + len(r.cells[i])*lineStep/2 + markEdge
		s.lines(r.cells[i], image.Pt(at, mid), l.mark, againstPx, lineStep, canvas.Sans)
	}
	s.Fill(image.Rect(x, row.Max.Y-rule, x+w, row.Max.Y), theme.Rule)
	s.Spot(row, OpenCandidate, at)
}

// lines draws lines one under another about a middle; one too long for its room is smaller.
func (s *sheet) lines(of []string, at image.Point, room, px, step int, st canvas.Style) {
	y := at.Y - (len(of)-1)*step/2 + screens.LabelDrop(px)
	for _, words := range of {
		s.Shrunk(words, image.Pt(at.X, y), room, st, canvas.Start, px, atlas.LeastPx)
		y += step
	}
}

// answer draws what a measurement says of a stone, in its word and in its colour.
func (s *sheet) answer(r image.Rectangle, of identify.Answer) {
	const inside = 4
	col := theme.Says[of]
	s.Panel(r, 0, markEdge, col, theme.Black)
	room := r.Dx() - inside - inside
	px := s.Fitting(of.String(), room, canvas.SansBold, atlas.KeyPx, atlas.LeastPx)
	if s.WidthOf(of.String(), px, canvas.SansBold) > room {
		s.Cut = append(s.Cut, of.String())
	}
	s.Say(of.String(), image.Pt(r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2+screens.LabelDrop(px)), px, canvas.SansBold, shared.On(col), canvas.Middle)
}
