package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// TwoRays is where the parts of the page of a ray that becomes two sit. The stone lies in Box
// from Top to Low; the ray meets it at Cross and its axis stands about Axis, Reach each way.
type TwoRays struct {
	Box                        image.Rectangle
	Top, Low, Cross            int
	Axis, Reach                int
	Title                      atlas.Column
	Slots                      []image.Rectangle
	Head                       image.Rectangle
	Ordinary, Extraordinary, Y int // where the columns of figures end, with their heads' baseline
	Rows                       Figured
	Words                      Told
	Checked                    image.Rectangle
	Checks                     Figured
	Three                      Figured // the three indices of a stone with two axes
	Long                       Told    // the words of it
	Buttons                    []image.Rectangle
}

// Doubled is where those of the page of what is seen twice sit. Told are the passages beside
// the zircon; the stones are ranked in Columns of Each.
type Doubled struct {
	Photo, Worked, Table image.Rectangle
	Caption              image.Point
	Letter               int // the size of the letter
	Rhomb                int // from the middle of the worked-out stone to its corners
	Told                 atlas.Column
	Title                atlas.Column
	Slots                []image.Rectangle
	Head                 image.Rectangle
	Columns              []atlas.Column
	Each, Step           int
	Buttons              []image.Rectangle
}

// Polarisers is where those of a stone between two of them sit.
type Polarisers struct {
	Box                image.Rectangle
	Middle             image.Point
	Ring, Small, Stone int // from the middle to the small stones, how large they are and the one in it
	Title              atlas.Column
	Tabs               []image.Rectangle
	Slot               image.Rectangle
	Curve              image.Rectangle
	Rows               Figured
	Quoted             Told
	Buttons            []image.Rectangle
}

const (
	twoSlots = 28 // from a title to the steppers under it
	twoHead  = 4  // and from those to the bar
)

func (g *Geometry) twoRays() {
	const headDown, rows, checks, first, three = 48, 5, 2, 46, 3
	at := TwoRays{Box: rect(atlas.Margin, atlas.PageTop, 1040, 1112), Title: atlas.Column{X: 1120, Room: 1000, TitleY: 206}, Buttons: g.buttonsUp(4), Reach: 120}
	air, foot, cross, axis, step, down, lines := 300, 230, 0.44, 0.17, 56, 66, 3
	words := Told{Px: atlas.KeyPx, Step: 50}
	if !g.Wide() {
		at.Box, at.Reach = rect(atlas.Side, atlas.PageTop, atlas.SideRoom, 690), 105
		at.Title = atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: 900}
		air, foot, cross, axis, step, down, lines = 170, 150, 0.5, 0.16, 52, 60, 2
		words.Step = 46
	}
	at.Top, at.Low = at.Box.Min.Y+air, at.Box.Max.Y-foot
	across := func(part float64) int { return at.Box.Min.X + int(part*float64(at.Box.Dx())) }
	at.Cross, at.Axis = across(cross), across(axis)
	x, w := at.Title.X, at.Title.Room
	var y int
	at.Slots, y = slots(at.Title, at.Title.TitleY+twoSlots, 4, 2)
	at.Head = rect(x, y+twoHead, w, barH)
	const ordinary = 0.69
	at.Ordinary, at.Extraordinary, at.Y = x+int(ordinary*float64(w)), x+w, at.Head.Max.Y+headDown
	col := func(y int) atlas.Column { return atlas.Column{X: x, Room: w, TitleY: y} }
	at.Rows = Figured{col(at.Y + step), step, at.Y + (rows+1)*step}
	at.Three = Figured{col(at.Y), step, at.Y + three*step}
	at.Long = words
	at.Long.Column, at.Long.Lines = col(at.Y+(three-1)*step+down), 10
	words.Column, words.Lines = col(at.Y+rows*step+down), lines
	at.Words = words
	at.Checked = rect(x, words.TitleY+lines*words.Step-18, w, barH)
	y = at.Checked.Max.Y + first
	at.Checks = Figured{col(y), 54, y + checks*54}
	g.TwoRays = at
}

func (g *Geometry) doubled() {
	const apart, caption, tableDown, slotsN, first = 24, 42, 66, 2, 44
	at := Doubled{Photo: rect(atlas.Margin, atlas.PageTop, 477, 540), Letter: 190, Rhomb: 205, Buttons: g.buttonsUp(4),
		Title: atlas.Column{X: 1200, Room: 920, TitleY: 206}, Each: 19, Step: 45}
	x, w, table, high, columns, between := atlas.Margin, 1120, 477, 506, 1, 0
	if !g.Wide() {
		at.Photo, at.Letter, at.Rhomb = rect(atlas.Side, atlas.PageTop, 397, 450), 160, 190
		at.Title = atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: 1134}
		at.Each, at.Step = 10, 46
		x, w, table, high, columns, between = atlas.Side, atlas.SideRoom, 560, 400, 2, 40
	}
	at.Caption = image.Pt(x, at.Photo.Max.Y+caption)
	at.Worked = rect(at.Photo.Max.X+apart, atlas.PageTop, x+w-at.Photo.Max.X-apart, at.Photo.Dy())
	at.Table = rect(x, at.Photo.Max.Y+tableDown, table, high)
	at.Told = atlas.Column{X: at.Table.Max.X + apart, Room: x + w - at.Table.Max.X - apart, TitleY: at.Table.Min.Y + 44}
	var y int
	at.Slots, y = slots(at.Title, at.Title.TitleY+twoSlots, slotsN, slotsN)
	at.Head = rect(at.Title.X, y+twoHead, at.Title.Room, barH)
	room := (at.Title.Room - between*(columns-1)) / columns
	for i := range columns {
		at.Columns = append(at.Columns, atlas.Column{X: at.Title.X + (room+between)*i, Room: room, TitleY: at.Head.Max.Y + first})
	}
	g.Doubled = at
}

func (g *Geometry) polarisers() {
	const half, slotDown, curveDown, left, right, rows = 2, 126, 226, 110, 20, 3
	at := Polarisers{Box: rect(atlas.Margin, atlas.PageTop, 1040, 1112), Ring: 400, Small: 96, Stone: 205, Buttons: g.buttonsUp(4),
		Title: atlas.Column{X: 1120, Room: 1000, TitleY: 206}, Quoted: Told{Lines: 7, Px: 36, Step: 48}}
	up, high, down, step := 14, 250, 104, 56
	if !g.Wide() {
		at.Box, at.Ring, at.Small, at.Stone = rect(atlas.Side, atlas.PageTop, atlas.SideRoom, 820), 296, 72, 140
		at.Title = atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: 1034}
		up, high, down, step = 20, 120, 92, 50
		at.Quoted.Lines, at.Quoted.Step = 4, 44
	}
	at.Middle = image.Pt(at.Box.Min.X+at.Box.Dx()/half, at.Box.Min.Y+at.Box.Dy()/half-up)
	x, y, w := at.Title.X, at.Title.TitleY, at.Title.Room
	at.Tabs = atlas.Row(x, y+twoSlots, w, stepH, half)
	at.Slot = rect(x, y+slotDown, w, stepH)
	at.Curve = rect(x+left, y+curveDown, w-left-right, high)
	y = at.Curve.Max.Y + down
	at.Rows = Figured{atlas.Column{X: x, Room: w, TitleY: y}, step, y + rows*step}
	at.Quoted.Column = atlas.Column{X: x, Room: w, TitleY: y + rows*step + 16}
	g.Polarisers = at
}
