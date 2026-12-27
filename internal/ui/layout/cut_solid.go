package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Solid is where the parts of the page of a cut's facets sit. Rows are filled down the first
// column, then down the next.
type Solid struct {
	Views   []image.Rectangle
	Title   atlas.Column
	Slots   []image.Rectangle
	Head    image.Rectangle
	Rows    []atlas.Column
	Each    int // how many rows go in a column
	Step    int
	Many    int // from a column's left side to the end of a number of facets
	Words   Told
	Heights Figured
	Buttons []image.Rectangle
}

// SolidLit is where those of the page of the light in a cut sit. Face is a square; Key are
// the baselines of what its colours mean.
type SolidLit struct {
	Box, Face image.Rectangle
	Key       []image.Point
	KeyRoom   []int
	Seen      Told // what the picture is, where there is room to say it
	Falls     Told
	Title     atlas.Column
	Skies     []image.Rectangle
	Slots     []image.Rectangle
	Head      image.Rectangle
	Rows      Figured
	Beside    []Small
	Buttons   []image.Rectangle
}

// Small is a small face with its name and its share under or beside it.
type Small struct {
	Face  image.Rectangle
	Names Told
	Up    image.Point
}

// Cuts is where the tiles of the list of cuts sit.
type Cuts struct {
	Words image.Point
	Tiles []CutTile
}

// CutTile is one of them: the stone from above and from the side, Name and Many the
// baselines of its words, which are centred in landscape.
type CutTile struct {
	Box, Above, Side image.Rectangle
	Name, Many       image.Point
	Room             int
	Centred          bool
}

const (
	barH    = 52
	slotGap = 98 // from one row of steppers to the next
)

// slots are n steppers, over beside each other, from y on; it answers where the next part
// starts.
func slots(c atlas.Column, y, n, over int) (at []image.Rectangle, next int) {
	down := (n + over - 1) / over
	return atlas.Grid(rect(c.X, y, c.Room, down*slotGap-(slotGap-stepH)), over, down, slotGap-stepH)[:n], y + down*slotGap
}

func (g *Geometry) solid() {
	const slotsDown, headDown, first, apart, views = 28, 2, 50, 20, 2
	at := Solid{Title: atlas.Column{X: 1200, Room: 920, TitleY: 206}, Buttons: g.buttonsUp(4), Each: 8, Step: 57, Many: 610}
	box, over, columns, lines, heights := rect(atlas.Margin, atlas.PageTop, 1120, 1112), 1, 1, 4, 52
	words := Told{Px: 36, Step: 44}
	if !g.Wide() {
		box, over, columns, lines, heights = rect(atlas.Side, atlas.PageTop, atlas.SideRoom, 950), 2, 2, 3, 54
		at.Title = atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: 1160}
		at.Each, at.Step, at.Many = 4, 54, 440
	}
	at.Views = atlas.Grid(box, views, views, apart)
	x, w := at.Title.X, at.Title.Room
	var y int
	at.Slots, y = slots(at.Title, at.Title.TitleY+slotsDown, 2, over)
	at.Head = rect(x, y+headDown, w, barH)
	y = at.Head.Max.Y + first
	const between = 40
	room := (w - between*(columns-1)) / columns
	for i := range columns {
		at.Rows = append(at.Rows, atlas.Column{X: x + (room+between)*i, Room: room, TitleY: y})
	}
	y += at.Each * at.Step
	words.Column, words.Lines = atlas.Column{X: x, Room: w, TitleY: y}, lines
	at.Words = words
	y += lines*words.Step + 12
	at.Heights = Figured{atlas.Column{X: x, Room: w, TitleY: y}, heights, y + 2*heights}
	g.Solid = at
}

func (g *Geometry) solidLit() {
	const (
		face, skiesDown, slotsDown, headDown, first, rows = 900, 28, 128, 2, 46, 5
		settings                                          = 4
	)
	at := SolidLit{Box: rect(atlas.Margin, atlas.PageTop, 960, 1112), Title: atlas.Column{X: 1040, Room: 1080, TitleY: 206}, Buttons: g.buttonsUp(4)}
	aside, down, over, step := 30, 20, 2, 54
	if !g.Wide() {
		at.Box, at.Title = rect(atlas.Side, atlas.PageTop, atlas.SideRoom, 920), atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: 1126}
		aside, down, over, step = 20, 10, settings, 50
	}
	at.Face = rect(at.Box.Min.X+aside, at.Box.Min.Y+down, face, face)
	x, w := at.Title.X, at.Title.Room
	at.Skies = atlas.Row(x, at.Title.TitleY+skiesDown, w, stepH, 3)
	var y int
	at.Slots, y = slots(at.Title, at.Title.TitleY+slotsDown, settings, over)
	at.Head = rect(x, y+headDown, w, barH)
	y = at.Head.Max.Y + first
	at.Rows = Figured{atlas.Column{X: x, Room: w, TitleY: y}, step, y + rows*step}
	y += rows * step
	const smalls = 4
	each := w / smalls
	for i := range smalls {
		left := x + each*i
		if g.Wide() {
			const small = 216
			top, mid := y-26, left+each/2
			at.Beside = append(at.Beside, Small{Face: rect(mid-small/2, top, small, small),
				Names: Told{atlas.Column{X: mid, Room: each - 10, TitleY: top + small + 36}, 1, atlas.AppNamePx, 0}, Up: image.Pt(mid, top+small+74)})
			continue
		}
		const small, toName = 144, 160
		top := y - 22
		at.Beside = append(at.Beside, Small{Face: rect(left, top, small, small),
			Names: Told{atlas.Column{X: left + toName, Room: each - toName, TitleY: top + 36}, 2, atlas.AxisPx, 40}, Up: image.Pt(left+toName, top+118)})
	}
	if g.Wide() {
		left, foot := at.Box.Min.X+40, at.Box.Max.Y
		at.Key = []image.Point{{X: left, Y: foot - 84}, {X: left, Y: foot - 26}, {X: left + 370, Y: foot - 84}}
		at.KeyRoom = []int{350, 350, 520}
		at.Falls = Told{atlas.Column{X: x, Room: w, TitleY: y + 306}, 2, atlas.AxisPx, 42}
	} else {
		left, top, room := at.Box.Min.X+960, at.Box.Min.Y, 520
		at.Key = []image.Point{{X: left, Y: top + 150}, {X: left, Y: top + 214}, {X: left, Y: top + 278}}
		at.KeyRoom = []int{room, room, room}
		at.Seen = Told{atlas.Column{X: left, Room: room, TitleY: top + 80}, 5, atlas.KeyPx, 46}
		at.Falls = Told{atlas.Column{X: left, Room: room, TitleY: top + 540}, 6, atlas.KeyPx, 46}
	}
	g.SolidLit = at
}

func (g *Geometry) cuts() {
	const words, top, apart, long, short, many = 192, 216, 16, 7, 2, 14
	x, w := g.Across()
	at := Cuts{Words: image.Pt(x+w/2, words)}
	if g.Wide() {
		for _, b := range atlas.Grid(rect(x, top, w, 1168), long, short, apart) {
			at.Tiles = append(at.Tiles, CutTile{Box: b, Centred: true, Room: b.Dx() - 8,
				Above: rect(b.Min.X+20, b.Min.Y+14, b.Dx()-40, 236), Side: rect(b.Min.X+20, b.Min.Y+264, b.Dx()-40, 200),
				Name: image.Pt(b.Min.X+b.Dx()/2, b.Max.Y-62), Many: image.Pt(b.Min.X+b.Dx()/2, b.Max.Y-18)})
		}
	} else {
		for _, b := range atlas.Grid(rect(x, top, w, 1724), short, long, apart)[:many] {
			const words, down = 470, 8
			mid := b.Min.Y + b.Dy()/2
			at.Tiles = append(at.Tiles, CutTile{Box: b, Room: b.Dx() - words - 10,
				Above: rect(b.Min.X+23, b.Min.Y+14, 212, b.Dy()-28), Side: rect(b.Min.X+261, b.Min.Y+14, 190, b.Dy()-28),
				Name: image.Pt(b.Min.X+words, mid-down), Many: image.Pt(b.Min.X+words, mid+44-down)})
		}
	}
	g.Cuts = at
}
