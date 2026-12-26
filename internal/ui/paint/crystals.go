package paint

import (
	"fmt"
	"image"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkgem/internal/application"
	"inkgem/internal/domain/crystals"
	"inkgem/internal/ui/theme"
)

// What a tap on a page of crystals asks for.
const (
	OpenSystems atlas.Act = CrystalsActs + iota
	OpenLattices
	OpenStructures
	OpenStructure // the one in place At of them all
	SeeFrom       // a corner for 1, straight on for 0
	AnotherSize   // one cell or several
	OpenMineral
)

// The buttons between the pages of the crystals.
const (
	toSystems    = "Seven systems"
	toLattices   = "Fourteen lattices"
	toStructures = "Structures"
)

// The sizes of the words on the cards.
const (
	cardPx    = atlas.LongPx
	cardTitle = 54
	underPx   = 36
	smallPx   = atlas.AxisPx
	smallest  = atlas.LeastPx
)

// chosen draws a button whose label may be smaller than other buttons' where its place is
// narrow or on two lines where it is narrower; one that is on is white on black.
func (s *sheet) chosen(r image.Rectangle, label string, on bool, act atlas.Act, at int) {
	const inside = 15
	room := r.Dx() - inside - inside
	px := s.Fitting(label, room, canvas.SansBold, cardPx, smallest)
	switch fits := s.WidthOf(label, px, canvas.SansBold) <= room; {
	case on:
		if !fits {
			s.Cut = append(s.Cut, label)
		}
		screens.ButtonOn(s.Canvas, r, label, px)
	case fits:
		screens.Button(s.Canvas, r, label, px)
	default:
		s.card(r)
		s.inTwo(label, image.Pt(r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2), room, px, canvas.SansBold, canvas.Middle)
	}
	s.Spot(r, act, at)
}

// card draws the box of one thing on a page of them.
func (s *sheet) card(r image.Rectangle) {
	s.Panel(r, 0, screens.ButtonEdge, theme.White, theme.Black)
}

// crystalsTitle draws a page's title; it answers where it ends.
func (s *sheet) crystalsTitle(words string) int {
	at := s.g.Crystals.Title
	return s.Label(words, image.Pt(at.X, at.TitleY), at.Room, cardTitle, canvas.SansBold, canvas.Start)
}

// Systems draws a cell of each of the seven systems with its rule and its gemstones
// (FR-060).
func (p *Painter) Systems(h worded.Head, title string, of []application.SystemCard) atlas.Drawn {
	s, at := p.head(h), p.g.Crystals
	s.crystalsTitle(title)
	for i, card := range of {
		r := at.Systems[i]
		s.card(r)
		if at.Beside > 0 {
			s.systemBeside(r, card, at.Beside)
		} else {
			s.systemOver(r, card)
		}
	}
	s.chosen(at.Halves[0], toLattices, false, OpenLattices, 0)
	s.chosen(at.Halves[1], toStructures, false, OpenStructures, 0)
	return s.Finish(h)
}

// systemOver is a card with its drawing over its words.
func (s *sheet) systemOver(r image.Rectangle, of application.SystemCard) {
	const side, top, words, nameUp, ruleUp, gemsUp, edge = 30, 20, 206, 148, 98, 42, 20
	DrawSystem(s.Canvas, image.Rect(r.Min.X+side, r.Min.Y+top, r.Max.X-side, r.Max.Y-words), of.System)
	mid, room := r.Min.X+r.Dx()/2, r.Dx()-edge
	s.Label(of.System.String(), image.Pt(mid, r.Max.Y-nameUp), room, cardPx, canvas.SansBold, canvas.Middle)
	s.Label(strings.Join(of.Rule, "; "), image.Pt(mid, r.Max.Y-ruleUp), room, smallPx, canvas.Sans, canvas.Middle)
	s.Shrunk(of.Gemstones, image.Pt(mid, r.Max.Y-gemsUp), room, canvas.Sans, canvas.Middle, smallPx, smallest)
}

// systemBeside is a card with its drawing at the left of its words.
func (s *sheet) systemBeside(r image.Rectangle, of application.SystemCard, wide int) {
	const (
		side, top, to, edge            = 14, 20, 20, 16
		nameUp, ruleUp, ruleStep, gems = 84, 26, 50, 84 // from the card's middle
		most, step                     = 2, 42
	)
	art := image.Rect(r.Min.X+side, r.Min.Y+top, r.Min.X+side+wide, r.Max.Y-top)
	DrawSystem(s.Canvas, art, of.System)
	x, y := art.Max.X+to, r.Min.Y+r.Dy()/2
	room := r.Max.X - edge - x
	s.Label(of.System.String(), image.Pt(x, y-nameUp), room, cardPx, canvas.SansBold, canvas.Start)
	for i, rule := range of.Rule {
		s.Label(rule, image.Pt(x, y-ruleUp+i*ruleStep), room, underPx, canvas.Sans, canvas.Start)
	}
	s.Para(of.Gemstones, image.Pt(x, y+gems), room, most, smallPx, step)
}

// Lattices draws the fourteen lattices and says that a crystal's system and its lattice
// are two things (FR-061).
func (p *Painter) Lattices(h worded.Head, of application.LatticesPage) atlas.Drawn {
	const side, top, words, nameUp, wayUp, edge = 16, 12, 100, 58, 18, 12
	s, at := p.head(h), p.g.Crystals
	end := s.crystalsTitle(of.Title)
	for i, l := range of.Of {
		r := at.Lattices[i]
		s.card(r)
		DrawLattice(s.Canvas, image.Rect(r.Min.X+side, r.Min.Y+top, r.Max.X-side, r.Max.Y-words), l)
		mid, room := r.Min.X+r.Dx()/2, r.Dx()-edge
		s.Label(l.System.String(), image.Pt(mid, r.Max.Y-nameUp), room, underPx, canvas.SansBold, canvas.Middle)
		s.Label(strings.ToLower(l.Centring.String()), image.Pt(mid, r.Max.Y-wayUp), room, smallPx, canvas.Sans, canvas.Middle)
	}
	const most, step = 2, 44
	if at.Words.Room > 0 {
		s.Para(of.Words, image.Pt(at.Words.X, at.Words.TitleY), at.Words.Room, most, smallPx, step)
	} else {
		const to, lineUp, near = 50, 32, 38 // from the title, over its line and between two lines
		x := end + to
		s.Para(of.Brief, image.Pt(x, at.Title.TitleY-lineUp), at.Title.X+at.Title.Room-x, most, smallest, near)
	}
	s.chosen(at.Halves[0], toSystems, false, OpenSystems, 0)
	s.chosen(at.Halves[1], toStructures, false, OpenStructures, 0)
	return s.Finish(h)
}

// Structures draws a page of the structures, the one that has the structure last looked at
// where page is less than nought (FR-062). After the last page comes the first.
func (p *Painter) Structures(h worded.Head, of application.StructuresPage, page int) atlas.Drawn {
	const side, top, words, nameUp, placeDown = 16, 14, 86, 28, 64
	s, at := p.head(h), p.g.Crystals
	s.crystalsTitle(of.Title)
	each := len(at.Structures)
	pages := screens.Pages(len(of.Of), each)
	if page < 0 {
		page = of.Chosen / each
	}
	page = min(page, pages-1)
	from, to := screens.OnPage(len(of.Of), each, page)
	for i := from; i < to; i++ {
		r, one := at.Structures[i-from], &of.Of[i]
		s.card(r)
		DrawCrystal(s.Canvas, image.Rect(r.Min.X+side, r.Min.Y+top, r.Max.X-side, r.Max.Y-words), crystals.Drawing{Structure: one, System: one.System, Crystal: true})
		s.Label(one.Name, image.Pt(r.Min.X+r.Dx()/2, r.Max.Y-nameUp), r.Dx()-side, cardPx, canvas.SansBold, canvas.Middle)
		s.Spot(r, OpenStructure, i)
	}
	s.chosen(at.Quarters[0], toSystems, false, OpenSystems, 0)
	s.chosen(at.Quarters[1], toLattices, false, OpenLattices, 0)
	place := at.Quarters[2] // it answers no tap, so it is no button
	s.Label(fmt.Sprintf("%d of %d", page+1, pages), image.Pt(place.Min.X+place.Dx()/2, place.Min.Y+placeDown), place.Dx(), cardPx, canvas.SansBold, canvas.Middle)
	if page < pages-1 {
		s.chosen(at.Quarters[3], "Next", false, atlas.Turn, page+1)
	} else {
		s.chosen(at.Quarters[3], "First page", false, atlas.Turn, 0)
	}
	return s.Finish(h)
}

// DrawCrystal draws how a mineral is built into r as a card shows it: its structure from a
// corner, else the cell of its system, of which it answers true for Schematic (FR-065).
// Nothing is drawn of one that is no crystal.
func DrawCrystal(c canvas.Canvas, r image.Rectangle, of crystals.Drawing) (schematic bool) {
	switch {
	case of.Structure != nil:
		DrawStructure(c, r, of.Structure, of.Structure.Sheets(), FromCorner)
	case of.Crystal:
		DrawSystem(c, r, of.System)
		return true
	}
	return false
}

// Crystal draws one mineral's crystal with its figures and the rule it is drawn by (FR-062,
// FR-064), else the cell of its system (FR-065). says is what came of asking for the
// article, empty for nothing.
func (p *Painter) Crystal(h worded.Head, of application.CrystalPage, says string) atlas.Drawn {
	const (
		inside, keyDown, rowsDown  = 30, 76, 156 // the last two from the name's line
		rowPx, rowStep, wordsAfter = atlas.KeyPx, 58, 14
		rowLeast                   = 48
	)
	s, at := p.head(h), p.g.Crystals
	s.card(at.Drawing)
	r := at.Drawing.Inset(inside)
	s.crystalNamed(of, at.Of)
	y := at.Of.TitleY + rowsDown
	if of.Structure == nil {
		DrawCrystal(s.Canvas, r, of.Drawing)
		y -= KeyStep // there is no key
	} else {
		view := StraightOn
		if of.Corner {
			view = FromCorner
		}
		DrawStructure(s.Canvas, r, of.Structure, of.Several, view)
		y += KeyStep * (DrawAtomKey(s.Canvas, image.Pt(at.Of.X, at.Of.TitleY+keyDown), at.Of.Room, of.Structure) - 1)
	}
	rows := s.besideAll(of.Rows, at.Of.Room, rowPx)
	step := rowStep // nearer where a long key leaves the words too little room
	under := func() image.Point { return image.Pt(at.Of.X, y+len(rows)*step+wordsAfter) }
	for step > rowLeast && !s.settles(of.Words, under(), at.Of.Room, at.Foot, smallest) {
		step--
	}
	s.Rows(rows, at.Of, y, step, at.Foot, rowPx)
	s.settled(of.Words, under(), at.Of.Room, at.Foot)
	s.crystalButtons(of, says)
	return s.Finish(h)
}

// crystalNamed draws whose crystal it is and how it is seen, on one line.
func (s *sheet) crystalNamed(of application.CrystalPage, at atlas.Column) {
	const from, to, apart, seenPx = 60, 40, 40, atlas.SmallPx
	px := from
	for px > to && s.WidthOf(of.Name, px, canvas.SansBold)+apart+s.WidthOf(of.Seen, smallest, canvas.Sans) > at.Room {
		px--
	}
	x := s.Label(of.Name, image.Pt(at.X, at.TitleY), at.Room, px, canvas.SansBold, canvas.Start) + apart
	s.Shrunk(of.Seen, image.Pt(x, at.TitleY), at.X+at.Room-x, canvas.Sans, canvas.Start, seenPx, smallest)
}

// besideAll are rows whose figures all stand beside their names: a name of several words
// is cut to its first where it leaves too little room.
func (s *sheet) besideAll(rows []worded.Row, room, px int) (out []worded.Row) {
	const least = 24 // from a name to its figure
	for _, r := range rows {
		if s.WidthOf(r.Label, px, canvas.Sans)+least+s.WidthOf(r.Value, px, canvas.SansBold) > room {
			r.Label, _, _ = strings.Cut(r.Label, " ")
		}
		out = append(out, r)
	}
	return out
}

// settled draws a passage as large as ends over foot.
func (s *sheet) settled(words string, at image.Point, room, foot int) {
	px := underPx
	for px > smallest && !s.settles(words, at, room, foot, px) {
		px--
	}
	s.Para(words, at, room, linesTo(foot-at.Y, px), px, settledStep(px))
}

// settles says that a passage of a size ends over foot.
func (s *sheet) settles(words string, at image.Point, room, foot, px int) bool {
	return len(s.Broken(words, room, px, canvas.Sans)) <= linesTo(foot-at.Y, px)
}

// linesTo is how many lines of a size have room below the first one's foot.
func linesTo(high, px int) int {
	const under = 10 // what a last line's letters reach below it
	return 1 + (high-under)/settledStep(px)
}

// settledStep is from line to line, which are closer the smaller they are.
func settledStep(px int) int {
	const loose = 48 // of the largest
	return loose - (underPx-px)*5/3
}

// crystalButtons draws those of one mineral's crystal: how it is seen and to its mineral
// or to its article where the atlas has no page of that.
func (s *sheet) crystalButtons(of application.CrystalPage, says string) {
	at := s.g.Crystals
	strip := at.Quarters
	if of.Structure == nil {
		s.chosen(strip[0], toSystems, false, OpenSystems, 0)
		s.chosen(strip[1], toLattices, false, OpenLattices, 0)
		s.chosen(strip[2], toStructures, false, OpenStructures, 0)
	} else {
		strip = at.Strip
		s.Arrow(at.Earlier, -1, of.Earlier, atlas.Move, -1)
		s.Arrow(at.Later, 1, of.Later, atlas.Move, 1)
		s.chosen(strip[0], "From a corner", of.Corner, SeeFrom, 1)
		s.chosen(strip[1], "Straight on", !of.Corner, SeeFrom, 0)
		s.chosen(strip[2], of.Size, false, AnotherSize, 0)
	}
	if last := strip[len(strip)-1]; of.Mineral != "" {
		s.chosen(last, of.Mineral, false, OpenMineral, 0)
	} else {
		s.ReadIt(last, says)
	}
}

// crystalsTile draws a lattice, its points larger beside its edges than on its own page.
func (s *sheet) crystalsTile(r image.Rectangle, of application.CrystalsTile) {
	drawCell(s.Canvas, r, of.Lattice.System, of.Lattice.Cell(), weights{point: 20, round: 3, line: 5, behind: 4, on: 12, off: 9})
}
