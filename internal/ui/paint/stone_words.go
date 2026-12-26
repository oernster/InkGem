package paint

import (
	"image"
	"slices"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkgem/internal/ui/layout"
	"inkgem/internal/ui/theme"
)

// joined is passages one after another.
func joined(of []string) string { return strings.Join(of, " ") }

// inTwo draws words about the height at.Y: on one line as large as px where that has room, on
// two smaller ones where it has not: broken between words, else after a hyphen too, else in
// a narrower hand.
func (s *sheet) inTwo(words string, at image.Point, room, px int, st canvas.Style, a canvas.Anchor) {
	const near, air = 32, 12 // from line to line; what one line leaves free
	if s.WidthOf(words, smallPx, st) <= room-air {
		px = s.Fitting(words, room-air, st, px, smallPx)
		s.Label(words, image.Pt(at.X, at.Y+screens.LabelDrop(px)), room, px, st, a)
		return
	}
	var lines []string
	for _, try := range []struct {
		words string
		in    canvas.Style
	}{{words, st}, {strings.ReplaceAll(words, "-", "- "), st}, {words, canvas.Sans}, {strings.ReplaceAll(words, "-", "- "), canvas.Sans}} {
		st, lines = try.in, s.Broken(try.words, room, smallest, try.in)
		if len(lines) <= listLines && !slices.ContainsFunc(lines, func(l string) bool { return s.WidthOf(l, smallest, st) > room }) {
			break
		}
	}
	if len(lines) > listLines {
		s.Cut = append(s.Cut, words)
	}
	for i, l := range lines {
		lines[i] = strings.ReplaceAll(l, "- ", "-")
	}
	for i, l := range lines {
		s.Label(l, image.Pt(at.X, at.Y+screens.LabelDrop(smallest)+(i+i+1-len(lines))*near/2), room, smallest, st, a)
	}
}

// lineOf is from a line of a size to the next; tallOf from the first line's foot to what the
// last one's letters reach below it.
func lineOf(px int) int { return px * 4 / 3 }

func (s *sheet) tallOf(words string, room, px int) int {
	const under = 10
	return (len(s.Broken(words, room, px, canvas.Sans))-1)*lineOf(px) + under
}

// parted is words in lines no longer than room. One that is longer still, as a formula is, is
// broken before a bracket or after a comma or what closes one with how many there are of it.
func (s *sheet) parted(words string, room, px int, st canvas.Style) (lines []string) {
	const before, after, many = "([", ",)]", "₀₁₂₃₄₅₆₇₈₉"
	for _, line := range s.Broken(words, room, px, st) {
		for s.WidthOf(line, px, st) > room {
			cut, last := 0, 0
			for i, r := range line {
				at := i
				if strings.ContainsRune(after, r) {
					at = len(line) - len(strings.TrimLeft(line[i+1:], many))
				} else if !strings.ContainsRune(before, r) {
					at = 0
				}
				if s.WidthOf(line[:i], px, st) <= room {
					if last = i; at > 0 && s.WidthOf(line[:at], px, st) <= room {
						cut = at
					}
				}
			}
			if cut == 0 {
				cut = max(last, 1)
			}
			lines, line = append(lines, strings.TrimSpace(line[:cut])), strings.TrimSpace(line[cut:])
		}
		lines = append(lines, line)
	}
	return lines
}

// ruled draws a thin rule across a page.
func (s *sheet) ruled(from, to, y int) {
	const wide = 2
	s.Fill(image.Rect(from, y, to, y+wide), theme.Line)
}

// sheets draws a page of everything held of a stone (FR-023): each figure's name, whose it is
// and what its source says of it.
func (s *sheet) sheets(groups []worded.Group, columns []atlas.Column, foot, page int) turn {
	all, pages := s.laid(groups, columns, foot)
	page = min(max(0, page), pages-1)
	for _, l := range all {
		if l.page == page {
			l.draw(s)
		}
	}
	return turn{page: page, pages: pages}
}

// The sizes of that page.
const (
	sheetPx, sheetStep = atlas.KeyPx, 46
	sheetNotePx        = atlas.AppNamePx
	sheetGap           = 14  // under a row
	valueAt            = 400 // where a long value starts beside its name
	mostBeside         = 3   // lines of one that do; a longer one has the whole width under it
)

// laidRow is a heading or a figure in its place: y is its top.
type laidRow struct {
	page   int
	at     atlas.Column
	y      int
	title  string
	row    worded.Row
	values []string
	under  bool
}

func (r laidRow) tall() int {
	lines := max(1, len(r.values))
	if r.under {
		lines++
	}
	return lines*sheetStep + sheetGap
}

// laid places groups down columns, page after page. A heading never stands at the foot of a
// column without a figure under it.
func (s *sheet) laid(groups []worded.Group, columns []atlas.Column, foot int) (out []laidRow, pages int) {
	const headed = 62 // what a heading takes
	page, column, y := 0, 0, columns[0].TitleY
	for _, g := range groups {
		for i, r := range g.Rows {
			row := s.laidRow(r, columns[0].Room)
			tall := row.tall()
			if i == 0 {
				tall += headed
			}
			if y+tall > foot && y > columns[column].TitleY {
				if column++; column == len(columns) {
					column, page = 0, page+1
				}
				y = columns[column].TitleY
			}
			if i == 0 {
				out = append(out, laidRow{page: page, at: columns[column], y: y, title: g.Title})
				y += headed
			}
			row.page, row.at, row.y = page, columns[column], y
			out, y = append(out, row), y+row.tall()
		}
	}
	return out, page + 1
}

func (s *sheet) laidRow(r worded.Row, room int) laidRow {
	const apart = 24 // from a name to its value
	name := s.WidthOf(r.Label, sheetPx, canvas.SansBold) + apart
	if r.Note != "" {
		name += toNote + s.WidthOf(r.Note, sheetNotePx, canvas.Sans)
	}
	out := laidRow{row: r}
	if s.WidthOf(r.Value, sheetPx, canvas.Sans) <= room-name {
		return out
	}
	from := max(valueAt, name)
	if out.values = s.parted(r.Value, room-from, sheetPx, canvas.Sans); len(out.values) > mostBeside {
		out.values, out.under = s.parted(r.Value, room, sheetPx, canvas.Sans), true
	}
	return out
}

// toNote is from a name to the note beside it.
const toNote = 14

func (r laidRow) draw(s *sheet) {
	const down, ruleUp = 38, 6 // the first line from its top; the rule from the next row
	x, y := r.at.X, r.y+down
	if r.title != "" {
		s.barred(image.Rect(x, r.y, x+r.at.Room, r.y+layout.HeadBar), r.title)
		return
	}
	end := s.Label(r.row.Label, image.Pt(x, y), r.at.Room, sheetPx, canvas.SansBold, canvas.Start)
	if r.row.Note != "" {
		end = s.Label(r.row.Note, image.Pt(end+toNote, y), r.at.X+r.at.Room-end-toNote, sheetNotePx, canvas.Sans, canvas.Start)
	}
	if r.values == nil {
		s.Label(r.row.Value, image.Pt(x+r.at.Room, y), r.at.Room, sheetPx, canvas.Sans, canvas.End)
	}
	const apart = 24
	from := max(x+valueAt, end+apart)
	if r.under {
		from, y = x, y+sheetStep
	}
	for i, l := range r.values {
		s.Label(l, image.Pt(from, y+i*sheetStep), x+r.at.Room-from, sheetPx, canvas.Sans, canvas.Start)
	}
	s.ruled(x, x+r.at.Room, r.y+r.tall()-ruleUp)
}
