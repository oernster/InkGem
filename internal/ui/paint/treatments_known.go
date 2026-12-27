package paint

import (
	"fmt"
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkgem/internal/application"
	"inkgem/internal/ui/layout"
)

// linkActs are what the buttons on a stone's page ask for.
var linkActs = map[application.TreatedTo]atlas.Act{
	application.ToTreatment: OpenTreatment, application.ToInclusion: OpenInclusion, application.ToWay: OpenWay, application.ToStandIns: OpenStandIns,
}

// Treated draws all that is told of one stone.
func (p *Painter) Treated(h worded.Head, of application.TreatedPage) atlas.Drawn {
	s, at := p.head(h), p.g.Known(len(of.Groups[0].Rows))
	p.shown(s, false, []application.Likeness{of.Likeness}, at.Photo)
	for _, column := range at.Columns {
		var groups []application.TreatedGroup
		for _, i := range column.Groups {
			groups = append(groups, of.Groups[i])
		}
		s.known(groups, column)
	}
	s.Pressed(s.Between(2), atlas.Button{Label: "The stone's own page", Act: ItsOwnPage}, sees(byStone, application.ByStone))
	return s.Finish(h)
}

// The places in a column: a heading with what is under it, the buttons and what is between
// two rows.
const (
	knownBar   = 68
	knownPitch = atlas.LeadTall + 6
	knownAir   = 8
	knownAside = 24
)

// planned is a column as it will be drawn. A row whose sentence has no room keeps its button,
// which leads to it.
type planned struct {
	s          *sheet
	at         layout.KnownColumn
	groups     []application.TreatedGroup
	size, step int
}

func (c *planned) buttons(r application.TreatedRow) int {
	return len(r.Of)*knownPitch - (knownPitch - atlas.LeadTall)
}

// room is how wide a row's sentence may be.
func (c *planned) room(r application.TreatedRow) int {
	if len(r.Of) == 0 {
		return c.at.Box.Dx()
	}
	return c.at.Box.Dx() - c.at.Names - knownAside
}

func (c *planned) tall(r application.TreatedRow) int {
	const over = 6
	words := 0
	if r.Words != "" {
		words = len(c.s.Broken(r.Words, c.room(r), c.size, canvas.Sans))*c.step + over
	}
	return max(c.buttons(r), words)
}

// left is what the column has over what it needs; less than nought where it needs more.
func (c *planned) left() int {
	left := c.at.Box.Dy()
	for _, g := range c.groups {
		left -= knownBar
		for _, r := range g.Rows {
			left -= c.tall(r) + knownAir
		}
	}
	return left
}

// shorten leaves out the longest sentence that a button leads to; false where none is longer
// than its buttons are tall.
func (c *planned) shorten() bool {
	var longest *application.TreatedRow
	for i := range c.groups {
		for j := range c.groups[i].Rows {
			r := &c.groups[i].Rows[j]
			if len(r.Of) > 0 && c.tall(*r) > c.buttons(*r) && (longest == nil || c.tall(*r) > c.tall(*longest)) {
				longest = r
			}
		}
	}
	if longest == nil {
		return false
	}
	longest.Words = ""
	return true
}

// gather puts all but the first few of what stands in for a stone behind one button; false
// where there is nothing left to gather.
func (c *planned) gather(shown int) bool {
	g := &c.groups[len(c.groups)-1]
	var all []application.TreatedLink
	for _, r := range g.Rows {
		all = append(all, r.Of...)
	}
	if shown < 1 || len(all) == 0 || all[0].To != application.ToStandIns {
		return false
	}
	more := all[0]
	more.Name = fmt.Sprintf("All %d", len(all))
	g.Rows = []application.TreatedRow{{Of: append(all[:min(shown, len(all)):min(shown, len(all))], more)}}
	return true
}

// known draws groups down a column, each name a button with its sentence beside it.
func (s *sheet) known(groups []application.TreatedGroup, at layout.KnownColumn) {
	const lessPx, lessStep, down, most = 34, 41, 36, 32
	const few = 3 // of what stands in for a stone, shown however little room there is
	c := planned{s: s, at: at, size: at.Px, step: at.Step}
	for _, g := range groups { // rows are changed below, so they are copied
		c.groups = append(c.groups, application.TreatedGroup{Title: g.Title, Rows: append([]application.TreatedRow(nil), g.Rows...)})
	}
	if c.left() < 0 {
		c.size, c.step = lessPx, lessStep
	}
	last := groups[len(groups)-1]
	names := 0
	for _, r := range last.Rows {
		names += len(r.Of)
	}
	kept := c.groups[len(c.groups)-1].Rows
	for shown := names - 1; c.left() < 0 && shown >= few; shown-- { // they have a page of their own
		c.groups[len(c.groups)-1].Rows = kept
		if !c.gather(shown) {
			break
		}
	}
	for c.left() < 0 && c.shorten() {
	}
	if c.left() < 0 {
		s.Cut = append(s.Cut, last.Title)
	}
	rows := 0
	for _, g := range c.groups {
		rows += len(g.Rows)
	}
	air, y := knownAir+min(max(0, c.left()/rows), most), at.Box.Min.Y
	for _, g := range c.groups {
		s.Barred(image.Rect(at.Box.Min.X, y, at.Box.Max.X, y+atlas.HeadBar), g.Title)
		y += knownBar
		for _, r := range g.Rows {
			for i, link := range r.Of {
				s.Choice(image.Rect(at.Box.Min.X, y+i*knownPitch, at.Box.Min.X+at.Names, y+i*knownPitch+atlas.LeadTall), link.Name, false, linkActs[link.To], link.At)
			}
			if r.Words != "" {
				x := at.Box.Max.X - c.room(r)
				s.Para(r.Words, image.Pt(x, y+down), c.room(r), 1+(at.Box.Max.Y-y-down)/c.step, c.size, c.step)
			}
			y += c.tall(r) + air
		}
	}
}
