package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Cut is where the parts of the pages of the cut stones sit. A stone is Wide at most and
// its light is followed Lead of that outside it. Slots are the places of the steppers.
type Cut struct {
	Box     image.Rectangle
	Wide    int
	Lead    float64
	Title   atlas.Column
	Slots   []image.Rectangle
	Head    image.Rectangle
	Rows    Figured
	Words   Told // TitleY is that under all the rows there may be
	Buttons []image.Rectangle
}

func (g *Geometry) cut() {
	const (
		headH, first, slotsDown, headDown = 52, 48, 30, 10
		each                              = 98 // from one row of steppers to the next
		steppers, rows                    = 6, 5
	)
	c := Cut{Box: rect(atlas.Margin, atlas.PageTop, 1120, 1112), Wide: 960, Lead: 0.2, Title: atlas.Column{X: 1200, Room: 920, TitleY: 206}, Buttons: g.buttonsUp(4)}
	over, step, under := 2, 58, Told{Lines: 7, Px: atlas.KeyPx, Step: 50}
	gap := 24
	if !g.Wide() {
		c.Box, c.Wide, c.Lead = rect(atlas.Side, atlas.PageTop, atlas.SideRoom, 860), 1060, 0.16
		c.Title = atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: 1072}
		over, step, under = 3, 52, Told{Lines: 4, Px: 36, Step: 44}
		gap = 2
	}
	x, w, down := c.Title.X, c.Title.Room, steppers/over
	y := c.Title.TitleY + slotsDown
	c.Slots = atlas.Grid(rect(x, y, w, down*each-(each-stepH)), over, down, each-stepH)
	y += down*each + headDown
	c.Head = rect(x, y, w, headH)
	y += headH + first
	c.Rows = Figured{atlas.Column{X: x, Room: w, TitleY: y}, step, y + rows*step}
	under.Column = atlas.Column{X: x, Room: w, TitleY: y + rows*step + gap}
	c.Words = under
	g.Cut = c
}
