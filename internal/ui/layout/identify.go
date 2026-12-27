package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/keys"

	"inkgem/internal/domain/gems"
)

// Identify is where the parts of the pages of what fits a reader's measurements sit.
type Identify struct {
	Title    atlas.Column
	Readings []Measured
	Rays     Rayed
	Colour   Coloured
	Buttons  []image.Rectangle
	Offered  []image.Rectangle // the buttons with one more, for what was set before
	Pad      NumberPad
	Fits     Fits
}

// Measured is the box of a reading: its name over how it is read, the steppers beside them.
type Measured struct {
	Box        image.Rectangle
	Name       atlas.Column
	HowY       int
	Value, Off image.Rectangle
	Clear      image.Rectangle // empty in portrait, where the number pad clears one
}

// Rayed is the box of the rays inside with a button for each answer.
type Rayed struct {
	Box     image.Rectangle
	Name    atlas.Column
	Answers []image.Rectangle
}

// Coloured is the box of the colours. NoteX is where its note starts.
type Coloured struct {
	Box   image.Rectangle
	Name  atlas.Column
	NoteX int
	Each  []image.Rectangle
}

// NumberPad is the page a figure is typed on.
type NumberPad struct {
	Title   atlas.Column
	Typed   image.Rectangle
	RangeY  int
	Board   image.Rectangle
	How     Told
	Refused atlas.Column
	Buttons []image.Rectangle
}

// Keys are those of the pad.
func (p NumberPad) Keys() []keys.Key { return keys.Figures(p.Board, false) }

func (g *Geometry) identify() {
	x, w := g.Across()
	at := Identify{Title: atlas.Column{X: x, Room: w, TitleY: 206}, Buttons: g.buttonsUp(2), Offered: g.buttonsUp(3), Pad: g.numberPad(), Fits: g.fits()}
	g.measured(&at)
	g.Identify = at
}

// measured places the boxes of what is measured down the page.
func (g *Geometry) measured(at *Identify) {
	const (
		top, inside, right   = 250, 24, 16
		readings, apart, gap = 4, 10, 16 // gap is between the boxes of two sorts
		raysH, button        = 130, 90
		wordsDown, noteX     = 66, 260
		coloursDown, between = 90, 14
		clearW, clearH       = 180, 88
		figureH              = 92 // of a stepper whose figure is a button
	)
	x, w := g.Across()
	// How tall the readings are together, where a reading's words stand in it and where its
	// steppers start; then the colours in a row.
	tall, nameY, howY, value, valueW, off, offW, answers, colours := 692, 62, 112, 660, 430, 442, 380, 440, 4
	if g.Wide() {
		tall, nameY, howY, value, valueW, off, offW, answers, colours = 542, 54, 102, 820, 560, 580, 460, 560, 6
	}
	for _, box := range atlas.Grid(rect(x, top, w, tall), 1, readings, apart) {
		y := box.Min.Y + (box.Dy()-figureH)/2
		m := Measured{
			Box: box, Name: atlas.Column{X: x + inside, Room: value - inside - inside, TitleY: box.Min.Y + nameY}, HowY: box.Min.Y + howY,
			Value: rect(x+value, y, valueW, figureH), Off: rect(x+value+off, y, offW, figureH),
		}
		if g.Wide() {
			m.Clear = rect(box.Max.X-right-clearW, box.Min.Y+(box.Dy()-clearH)/2, clearW, clearH)
		}
		at.Readings = append(at.Readings, m)
	}
	y := top + tall + gap
	at.Rays = Rayed{
		Box: rect(x, y, w, raysH), Name: atlas.Column{X: x + inside, Room: answers - inside - inside, TitleY: y + raysH/2 + inside*3/4},
		Answers: atlas.Grid(rect(x+answers, y+(raysH-button)/2, w-answers-right, button), int(gems.Two)+1, 1, between),
	}
	y += raysH + gap
	box := image.Rect(x, y, x+w, g.End())
	at.Colour = Coloured{Box: box, Name: atlas.Column{X: x + inside, Room: noteX - inside, TitleY: y + wordsDown}, NoteX: x + noteX}
	in := image.Rect(x+inside, y+coloursDown, x+w-inside, box.Max.Y-between)
	at.Colour.Each = atlas.Grid(in, colours, int(gems.Colours)/colours, between)
}

func (g *Geometry) numberPad() NumberPad {
	const left, half, title, typed, tall, ranged = 1110, 1010, 206, 246, 150, 460
	x, w := g.Across()
	p := NumberPad{
		Title: atlas.Column{X: x, Room: w, TitleY: title}, Typed: rect(x, typed, w, tall), RangeY: ranged, Buttons: g.buttonsUp(3),
		Board: rect(x, 510, w, 640), How: Told{atlas.Column{X: x, Room: w, TitleY: 1230}, 3, atlas.LongPx, atlas.LongStep},
		Refused: atlas.Column{X: x, Room: w, TitleY: 1430},
	}
	if g.Wide() {
		p.Board = rect(x, 510, 1000, 640)
		p.How = Told{atlas.Column{X: left, Room: half, TitleY: 556}, 4, atlas.LongPx, atlas.LongStep}
		p.Refused = atlas.Column{X: left, Room: half, TitleY: 820}
	}
	return p
}

// Fits is the list of the gemstones: a black head over rows that reach from Top to Foot,
// with the names in Names and a cell for each measurement in the rest of their width.
type Fits struct {
	Title      atlas.Column
	Top, Foot  int
	Names      int // how wide they are where there are few cells
	Many       int // and where there are many
	Mark       int // how wide an answer is with its figure beside it
	Colour     int // how wide the column of the colour is then
	MostBeside int // the most cells that have it there
	Row        int // the least a row takes
	Words      Told
	Change     image.Rectangle
}

func (g *Geometry) fits() Fits {
	const title, top, words, over = 200, 226, 38, 56 // over is from the rows to the words
	x, w := g.Across()
	f := Fits{Title: atlas.Column{X: x, Room: w, TitleY: title}, Top: top, Foot: g.End() - 220, Names: 380, Many: 300, Mark: 206, Colour: 230, MostBeside: 3, Row: 100, Change: g.Pager.Rest}
	lines := 3
	if g.Wide() {
		f.Foot, f.Names, f.Many, f.Mark, f.Colour, f.Row, lines = g.End()-170, 520, 440, 220, 520, 90, 2
	}
	f.Words = Told{atlas.Column{X: x, Room: w, TitleY: f.Foot + over}, lines, words, 50}
	return f
}
