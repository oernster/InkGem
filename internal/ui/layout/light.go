package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Light is where the parts of the pages of what a stone does to light sit.
type Light struct {
	Ray      Ray
	Thrown   Thrown
	ByColour ByColour
}

// Told is a passage: where it goes, how many lines it may take, its size and how far one
// line is from the next. TitleY is the baseline of its first.
type Told struct {
	atlas.Column
	Lines, Px, Step int
}

// Figured is a list of figures: the baseline of the first, how far apart they are and the
// lowest they may reach.
type Figured struct {
	atlas.Column
	Step, Limit int
}

// Ray is the page of one ray.
type Ray struct {
	Box      image.Rectangle
	Surface  int // how far down the box's height it is
	Inner    int // from the surface to the arc of the angle the light comes at
	Title    atlas.Column
	Ways     []image.Rectangle
	Steppers []image.Rectangle
	Rows     Figured
	Words    Told // under the figures: TitleY is the space over them
	Buttons  []image.Rectangle
}

// Thrown is the page of how much a surface throws back.
type Thrown struct {
	Title   atlas.Column
	Graphs  [2]image.Rectangle
	Keys    [4]image.Point // the three lines, then what they are of
	Words   Told
	Buttons []image.Rectangle
}

// ByColour is the page of the index by colour. Heads and Rows are the lists beside the
// graphs; in portrait each stone has a column of Under in their place.
type ByColour struct {
	Title   atlas.Column
	Stepper image.Rectangle
	Band    image.Rectangle
	Graphs  [3]image.Rectangle
	Heads   []image.Rectangle
	Rows    []Figured
	Under   []atlas.Column
	Words   Told
	Buttons []image.Rectangle
}

// The parts pages of light and of the cut stones share.
const (
	stepH   = 84
	beside  = 20 // between two steppers
	buttonH = 96
)

// across is where a page's parts start and how wide they are.
func (g *Geometry) across() (x, w int) {
	if g.Wide() {
		return atlas.Margin, g.Room()
	}
	return atlas.Side, atlas.SideRoom
}

// buttonsUp are n buttons along the foot of a page.
func (g *Geometry) buttonsUp(n int) []image.Rectangle {
	x, w := g.across()
	return atlas.Row(x, g.Pager.Earlier.Min.Y, w, buttonH, n)
}

// end is the lowest a page's parts over its buttons reach.
func (g *Geometry) end() int {
	const over = 22
	return g.Pager.Earlier.Min.Y - over
}

func (g *Geometry) light() {
	g.Light = Light{Ray: g.ray(), Thrown: g.thrown(), ByColour: g.byColour()}
}

func (g *Geometry) ray() (r Ray) {
	const (
		surface, parts            = 52, 100
		titleDown, wayH, way      = 30, 88, 24
		stepsDown, rowsDown       = 134, 286
		wideStep, tallStep, count = 66, 60, 5
	)
	r = Ray{Box: rect(atlas.Margin, atlas.PageTop, 1040, 1112), Inner: 340, Title: atlas.Column{X: 1120, Room: 1000, TitleY: 206},
		Words: Told{Column: atlas.Column{TitleY: 40}, Lines: 7, Px: atlas.SmallPx, Step: 54}, Buttons: g.buttonsUp(4)}
	step := wideStep
	if !g.Wide() {
		r.Box, r.Inner = rect(atlas.Side, atlas.PageTop, atlas.SideRoom, 800), 260
		r.Title = atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: 1016}
		r.Words.Column.TitleY, r.Words.Lines, r.Words.Px, r.Words.Step = 8, 5, atlas.KeyPx, 48
		step = tallStep
	}
	r.Surface = r.Box.Min.Y + r.Box.Dy()*surface/parts
	at := r.Title
	r.Ways = atlas.Row(at.X, at.TitleY+titleDown, at.Room, wayH, 2)
	r.Steppers = atlas.Grid(rect(at.X, at.TitleY+stepsDown, at.Room, stepH), 2, 1, beside)
	r.Rows = Figured{Column: atlas.Column{X: at.X, Room: at.Room, TitleY: at.TitleY + rowsDown}, Step: step, Limit: at.TitleY + rowsDown + count*step}
	r.Words.X, r.Words.Room, r.Words.TitleY = at.X, at.Room, r.Rows.TitleY+count*step+r.Words.TitleY
	return r
}

func (g *Geometry) thrown() Thrown {
	at := Thrown{Title: atlas.Column{X: atlas.Margin, Room: g.Room(), TitleY: 206}, Buttons: g.buttonsUp(3),
		Graphs: [2]image.Rectangle{rect(150, 300, 880, 760), rect(1220, 300, 880, 760)},
		Keys:   [4]image.Point{{X: 60, Y: 1160}, {X: 460, Y: 1160}, {X: 1020, Y: 1160}, {X: 1530, Y: 1160}},
		Words:  Told{atlas.Column{X: 60, Room: 2060, TitleY: 1214}, 2, atlas.AxisPx, 44}}
	if !g.Wide() {
		at.Title.X, at.Title.Room = atlas.Side, atlas.SideRoom
		at.Graphs = [2]image.Rectangle{rect(190, 320, 1370, 510), rect(190, 980, 1370, 510)}
		at.Keys = [4]image.Point{{X: 60, Y: 1612}, {X: 560, Y: 1612}, {X: 60, Y: 1676}, {X: 800, Y: 1676}}
		at.Words = Told{atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: 1732}, 3, atlas.AxisPx, 42}
	}
	return at
}

func (g *Geometry) byColour() ByColour {
	const headH, band, nameUp = 52, 44, 44
	if !g.Wide() {
		at := ByColour{Title: atlas.Column{X: atlas.Side, Room: 1040, TitleY: 206}, Stepper: rect(1120, atlas.PageTop, 440, stepH),
			Band: rect(190, 250, 1330, band), Words: Told{atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: 1750}, 2, atlas.AxisPx, 46},
			Buttons: g.buttonsUp(4)}
		for i := range at.Graphs {
			at.Graphs[i] = rect(190, 330+404*i, 1330, 330)
			at.Under = append(at.Under, atlas.Column{X: atlas.Side + 510*i, Room: 480, TitleY: 1590})
		}
		return at
	}
	const x, w, rows, first, step = 1430, 690, 3, 50, 60
	at := ByColour{Title: atlas.Column{X: atlas.Margin, Room: g.Room(), TitleY: 206}, Stepper: rect(x, 250, w, stepH),
		Band: rect(190, 250, 1170, band), Words: Told{atlas.Column{X: x, Room: w, TitleY: 944}, 7, 36, 47}, Buttons: g.buttonsUp(4)}
	for i := range at.Graphs {
		at.Graphs[i] = rect(190, 330+306*i, 1170, 246)
	}
	for _, y := range []int{362, 638} {
		at.Heads = append(at.Heads, rect(x, y, w, headH))
		at.Rows = append(at.Rows, Figured{atlas.Column{X: x, Room: w, TitleY: y + headH + first}, step, y + headH + first + rows*step})
	}
	return at
}

// Choices are the buttons of a page where a stone is chosen, n of them under its title and
// its words; Buttons are those along its foot.
type Choices struct {
	Title, Words atlas.Column
	Stones       []image.Rectangle
	Buttons      []image.Rectangle
}

// Choices places them.
func (g Geometry) Choices(n, buttons int) Choices {
	const title, words, top, wide, tall, tallest = 206, 262, 300, 4, 3, 130
	x, w := g.across()
	c := Choices{Title: atlas.Column{X: x, Room: w, TitleY: title}, Words: atlas.Column{X: x, Room: w, TitleY: words}, Buttons: g.buttonsUp(buttons)}
	over := tall
	if g.Wide() {
		over = wide
	}
	down := (n + over - 1) / over
	h := min(tallest*down, g.end()-top)
	c.Stones = atlas.Grid(rect(x, top, w, h), over, down, beside)[:n]
	return c
}
