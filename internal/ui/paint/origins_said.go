package paint

import (
	"fmt"
	"image"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkgem/internal/application"
	"inkgem/internal/ui/theme"
)

// The sizes of a sentence, the first that fits being taken; its source is under it.
const (
	quotePx, quoteLeast = atlas.KeyPx, atlas.AxisPx
	quoteStep           = 10 // more than the size, from line to line
	quoteIn             = 10
	fromStep            = 38
)

// heading is a title in as many lines as it takes, no one longer than its bar.
type heading struct {
	lines []string
	px    int
}

const headIn, headStep, headUp = 16, 40, 13

func (s *sheet) heading(title string, wide int) heading {
	room := wide - headIn - headIn
	px := s.Fitting(title, room, canvas.SansBold, atlas.KeyPx, atlas.AxisPx)
	return heading{s.Broken(title, room, px, canvas.SansBold), px}
}

func (h heading) tall() int { return atlas.HeadBar + (len(h.lines)-1)*headStep }

// headed draws a title white on black over r; it answers where its bar ends.
func (s *sheet) headed(r image.Rectangle, title string) int {
	h := s.heading(title, r.Dx())
	r.Max.Y = r.Min.Y + h.tall()
	s.Fill(r, theme.Black)
	for i, l := range h.lines {
		s.Say(l, image.Pt(r.Min.X+headIn, r.Max.Y-headUp-(len(h.lines)-1-i)*headStep), h.px, canvas.SansBold, theme.White, canvas.Start)
	}
	return r.Max.Y
}

// quoted draws what a source says under its title, at a size that ends over the foot of r; it
// answers where it ends.
func (s *sheet) quoted(r image.Rectangle, of application.Quote, px int) int {
	y := s.headed(r, of.Title) + px + quoteIn
	room := r.Dx() - quoteIn - quoteIn
	lines := max(1, (r.Max.Y-y)/(px+quoteStep))
	if of.From == "" {
		lines++
	}
	y = s.Para(of.Text, image.Pt(r.Min.X+quoteIn, y), room, lines, px, px+quoteStep)
	if of.From != "" {
		s.Shrunk(of.From, image.Pt(r.Min.X+quoteIn, y), room, canvas.Sans, canvas.Start, atlas.LeastPx, atlas.LeastPx)
		y += quoteStep + quoteIn
	}
	return y
}

// tallOf is how tall quoted draws it.
func (s *sheet) tallOf(of application.Quote, wide, px int) int {
	lines := len(s.Broken(of.Text, wide-quoteIn-quoteIn, px, canvas.Sans))
	return s.heading(of.Title, wide).tall() + quoteIn + px + lines*(px+quoteStep) + quoteStep + quoteIn
}

// onlyWords names as many of the countries as so many lines hold and tells how many more there
// are.
func (s *sheet) onlyWords(of []string, wide, lines int) string {
	words := strings.Join(of, ", ") + "."
	for n := len(of) - 1; n > 0 && len(s.Broken(words, wide, onlyPx, canvas.Sans)) > lines; n-- {
		words = fmt.Sprintf("%s and %d more: see %s.", strings.Join(of[:n], ", "), len(of)-n, sourcesSay)
	}
	return words
}

// sentence is one in its place on the pages of what the sources say: the title over it,
// what it is said of in a heavier hand and its source under it.
type sentence struct {
	page, y int
	at      atlas.Column
	title   string
	of      []string
	words   []string
	from    []string
}

// tall is how high it is with the gap under it.
func (p sentence) tall() int {
	const gap = 26
	return (len(p.of)+len(p.words))*(quotePx+quoteStep) + len(p.from)*fromStep + gap
}

// passing places sentences down columns, page after page. A title never stands at the foot of
// a column without its first sentence, nor what a stone is said to form in without one.
func (s *sheet) passing(groups []worded.Group, columns []atlas.Column, foot int) (out []sentence, pages int) {
	page, column, y := 0, 0, columns[0].TitleY
	for _, g := range groups {
		for i, row := range g.Rows {
			room := columns[column].Room
			p := s.broken(row, room)
			tall, after := p.tall(), 0
			if row.Head && i+1 < len(g.Rows) {
				after = s.broken(g.Rows[i+1], room).tall()
			}
			if i == 0 {
				p.title = g.Title
				tall += s.heading(g.Title, room).tall()
			}
			if y+tall+after > foot && y > columns[column].TitleY {
				if column++; column == len(columns) {
					column, page = 0, page+1
				}
				y = columns[column].TitleY
			}
			p.page, p.at, p.y = page, columns[column], y
			out, y = append(out, p), y+tall
		}
	}
	return out, page + 1
}

// broken is a row in lines no longer than room.
func (s *sheet) broken(row worded.Row, room int) sentence {
	if row.Head {
		return sentence{of: s.Broken(row.Label, room, quotePx, canvas.SansBold)}
	}
	return sentence{words: s.Broken(row.Value, room, quotePx, canvas.Sans), from: s.Broken(row.Label, room, atlas.LeastPx, canvas.Sans)}
}

func (s *sheet) sentence(p sentence) {
	x, y := p.at.X, p.y
	if p.title != "" {
		y = s.headed(image.Rect(x, y, x+p.at.Room, y), p.title)
	}
	write := func(lines []string, px, step int, st canvas.Style) {
		for _, l := range lines {
			y += step
			s.Label(l, image.Pt(x, y), p.at.Room, px, st, canvas.Start)
		}
	}
	write(p.of, quotePx, quotePx+quoteStep, canvas.SansBold)
	write(p.words, quotePx, quotePx+quoteStep, canvas.Sans)
	write(p.from, atlas.LeastPx, fromStep, canvas.Sans)
}

// OriginsSaid draws a page of what the sources say word for word (FR-081, FR-103).
func (p *Painter) OriginsSaid(h worded.Head, of application.OriginsSaid, page int) atlas.Drawn {
	s, at := p.head(h), p.g.Gemstones
	all, pages := s.passing(of.Groups, at.Columns, at.Foot)
	turn := atlas.Place{Page: min(max(0, page), pages-1), Pages: pages}
	for _, one := range all {
		if one.page == turn.Page {
			s.sentence(one)
		}
	}
	buttons := []atlas.Button{originsTo("The nine ways", application.HowTheyForm), originsTo("The gemstones", application.StonesByWay)}
	switch of.View {
	case application.StoneSaid:
		buttons = []atlas.Button{originsTo(of.Back, application.PlacesOfStone)}
	case application.PlaceSaid:
		buttons = []atlas.Button{originsTo(of.Back, application.OnePlace)}
	}
	s.Turning(turn, buttons...)
	return s.Finish(h)
}
