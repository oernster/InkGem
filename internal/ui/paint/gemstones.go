package paint

import (
	"fmt"
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkgem/internal/application"
	"inkgem/internal/ui/layout"
)

// What a tap on a page of the gemstones asks for.
const (
	OpenGemstone atlas.Act = GemstonesActs + iota // the one in place At of the atlas's stones
	PickGemstone                                  // the same, for those side by side
	AllFigures                                    // of the gemstone showing
	ItsMineral
	ItsLight
	Compare
	SeeRanking
	RankBy // the figure At
	TurnRanking
	TapBeside // the one in place At of those side by side
	AddBeside
	ChangeOne
	TakeOneAway
	BackToBeside
	BackToGemstone
)

// The buttons that several pages have.
const (
	allFigures   = "All its figures"
	itsLight     = "Its light"
	aboutFigures = worded.FiguresName
	rankThem     = "Rank by a figure"
)

// Families draws a page of the gemstones by their families, the one that has the gemstone
// last looked at where page is less than nought (FR-020).
func (p *Painter) Families(h worded.Head, of application.FamiliesPage, page int) atlas.Drawn {
	s, at := p.head(h), p.g.Gemstones.Families
	turn := turned(len(of.Rows), len(at), page, of.Chosen)
	act := OpenGemstone
	if of.Picking {
		act = PickGemstone
	}
	for i, row := range of.Rows[turn.from:turn.to] {
		from := 0
		for _, part := range row {
			boxes := at[i].Tiles[from : from+len(part.Of)]
			bar := at[i].Bar
			if bar.Min.X = boxes[0].Min.X; from+len(part.Of) < len(at[i].Tiles) && len(row) > 1 {
				bar.Max.X = boxes[len(boxes)-1].Max.X
			}
			s.barred(bar, part.Title)
			p.tiled(s, part.Of, boxes, atlas.LabelPx, act)
			from += len(part.Of)
		}
	}
	between := button{label: rankThem, act: SeeRanking}
	if of.Picking {
		between = button{label: screens.BackLabel, act: BackToBeside}
	}
	s.turning(turn, between)
	return s.Finish(h)
}

// turn is a page of a list: the first of its lines and the one after its last.
type turn struct{ page, pages, from, to int }

func turned(lines, each, page, chosen int) turn {
	if page < 0 {
		page = chosen / each
	}
	pages := screens.Pages(lines, each)
	page = min(page, pages-1)
	from, to := screens.OnPage(lines, each, page)
	return turn{page, pages, from, to}
}

// turning draws the buttons of a list: those that turn it round some of its own. A list of
// one page has nothing to turn to. Before the first page comes the last.
func (s *sheet) turning(t turn, own ...button) {
	if t.pages == 1 {
		s.pressed(s.g.Along(len(own)), own...)
		return
	}
	const place, down = 1, 64 // where it says which page it is
	before, after := button{"Earlier", atlas.Turn, t.page - 1}, button{"Next", atlas.Turn, t.page + 1}
	if t.page == 0 {
		before = button{"Last page", atlas.Turn, t.pages - 1}
	}
	if t.page == t.pages-1 {
		after = button{"First page", atlas.Turn, 0}
	}
	at := s.g.Along(len(own) + place + 2)
	last := len(at) - 1
	s.pressed(at[:last-place], append([]button{before}, own...)...)
	said := at[last-place] // it answers no tap, so it is no button
	s.Label(fmt.Sprintf("%d of %d", t.page+1, t.pages), image.Pt(said.Min.X+said.Dx()/2, said.Min.Y+down), said.Dx(), cardPx, canvas.SansBold, canvas.Middle)
	s.pressed(at[last:], after)
}

// pressed draws buttons whose labels may be smaller where they are narrow.
func (s *sheet) pressed(at []image.Rectangle, of ...button) {
	for i, b := range of {
		s.chosen(at[i], b.label, false, b.act, b.at)
	}
}

// Gemstone draws one gemstone (FR-022). says is what came of asking for its article, empty
// for nothing.
func (p *Painter) Gemstone(h worded.Head, of application.GemstonePage, says string) atlas.Drawn {
	const (
		look, lookPx, lookStep, lookLines = 60, atlas.SmallPx, 50, 3
		formula, rows, words              = 6, 80, 30 // from what is over each
		lastPx                            = 36
	)
	s, at := p.head(h), p.g.Gemstones.One
	p.credited(s, of.Likeness, of.Credit, at.Photo)
	what := at.What
	s.titled(of.What, what, titleOver)
	said, most := of.Look, lookLines
	if !p.g.Wide() {
		most += 2 // the figures stand under the photograph and not beside it
	}
	if len(s.Broken(said, what.Room, lookPx, canvas.Sans)) > most {
		said = of.Brief
	}
	y := what.TitleY + look
	if said != "" {
		y = s.Para(said, image.Pt(what.X, y), what.Room, most, lookPx, lookStep)
	}
	y = s.formula(of.Formula, image.Pt(what.X, y+formula), what.Room, at.FormulaPx)
	facts := at.Rows
	if facts.TitleY == 0 {
		facts.TitleY = y + rows
	}
	s.Rows(of.Rows, facts.Column, facts.TitleY, facts.Step, facts.Limit, atlas.LabelPx)
	passage := at.Words
	if passage.TitleY == 0 {
		passage.TitleY = facts.TitleY + len(of.Rows)*facts.Step + words
	}
	s.passages(of.Words, of.Must, passage)
	s.Shrunk(of.Note, image.Pt(at.Last.X, at.Last.TitleY), at.Last.Room, canvas.Sans, canvas.Start, lastPx, smallest)

	buttons := []button{{label: allFigures, act: AllFigures}}
	switch {
	case of.Mineral != "":
		buttons = append(buttons, button{label: of.Mineral, act: ItsMineral})
	case of.Light:
		buttons = append(buttons, button{label: itsLight, act: ItsLight})
	}
	s.stepped(append(buttons, button{label: "Compare", act: Compare}), says)
	return s.Finish(h)
}

// titleOver is the size of what a stone is, over its figures.
const titleOver = 52

// stepped draws buttons between the arrows to the stones before and after, then the one to
// the article.
func (s *sheet) stepped(of []button, says string) {
	earlier, later, strip := s.g.Between(len(of) + 1)
	s.Arrow(earlier, -1, true, atlas.Move, -1)
	s.Arrow(later, 1, true, atlas.Move, 1)
	s.pressed(strip, of...)
	s.ReadIt(strip[len(of)], says)
}

// formula draws what a stone is made of as large as px, on lines of its own where it is
// long; it answers the baseline of the last.
func (s *sheet) formula(of worded.Row, at image.Point, room, px int) int {
	const step = 48
	words := of.Value
	if words == worded.NotKnown {
		words = of.Label + ": " + words
	}
	if size := s.Fitting(words, room, canvas.Sans, px, smallPx); s.WidthOf(words, size, canvas.Sans) <= room {
		s.Label(words, at, room, size, canvas.Sans, canvas.Start)
		return at.Y
	}
	for i, l := range s.parted(words, room, underPx, canvas.Sans) {
		if i > 0 {
			at.Y += step
		}
		s.Label(l, at, room, underPx, canvas.Sans, canvas.Start)
	}
	return at.Y
}

// passages draws whole passages one after another: those that must stand there as large as
// they may be, then as many more as have room.
func (s *sheet) passages(of []string, must int, at layout.Passage) {
	if len(of) == 0 {
		return
	}
	fits := func(n, px int) bool {
		return s.tallOf(joined(of[:n]), at.Room, px) <= at.Foot-at.TitleY
	}
	n := max(1, must)
	for n > 1 && !fits(n, smallest) { // the rest is among all its figures
		n--
	}
	px := at.Px
	for px > smallest && !fits(n, px) {
		px--
	}
	for n < len(of) && fits(n+1, px) {
		n++
	}
	words := joined(of[:n])
	s.Para(words, image.Pt(at.X, at.TitleY), at.Room, 1+(at.Foot-at.TitleY)/lineOf(px), px, lineOf(px))
}
