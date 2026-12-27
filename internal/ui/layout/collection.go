package layout

import (
	"image"
	"math"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/writing"

	"inkgem/internal/application"
	"inkgem/internal/domain/collection"
	"inkgem/internal/domain/gems"
)

// PerMM is how many pixels of the panel a millimetre takes: it is 11.8 inches from corner to
// corner.
var PerMM = perMM()

func perMM() float64 {
	const inches, mm = 11.8, 25.4
	g := atlas.For(surface.Portrait)
	return math.Hypot(float64(g.Width), float64(g.Height)) / (inches * mm)
}

// Collection is where the parts of the pages of the reader's own stones sit.
type Collection struct {
	Title   atlas.Column // the title of a page
	Cells   []StoneCell  // the stones on a page of the list
	Empty   Told
	One     OneStone
	Shapes  []image.Rectangle
	Colours []image.Rectangle
	Words   TypedWords
	Removal Removal
	Copied  Copied
	// Two are the buttons of a page that sets one thing.
	Two []image.Rectangle
}

// StoneCell is a stone on the list: its outline, its name over a rule and what it is.
type StoneCell struct {
	Box, Face, Name     image.Rectangle
	RuleY, KindY, MassY int
}

// OneStone is the page of a stone. Half is how much of the drawing's width the one at life size
// has; Rows are the lines and Lower those under a warning.
type OneStone struct {
	Boxes       [application.StoneBoxes]writing.Box
	Drawing     image.Rectangle
	Half        int
	Warning     atlas.Column
	Bar, Under  image.Rectangle
	Rows, Lower []image.Rectangle
}

// TypedWords is the page a few words are typed on.
type TypedWords struct {
	Typed image.Rectangle
	Says  Told
	Keys  []keys.Key
}

// Removal asks before a stone is removed.
type Removal struct {
	Name         image.Rectangle
	Called, Bare atlas.Column // Bare is where there is no name over it
	With         Told
}

// Copied says where the copy is; Says are each on lines of their own from the first of them.
type Copied struct {
	Title, Where atlas.Column
	Path         image.Rectangle
	PathPx       int
	Says         Told
	Apart        int
}

// The size of a stone's boxes in their own units, the same both ways up so that what is written
// in one fits the other.
const (
	boxWide = 960
	boxTall = 237
)

func (g *Geometry) collection() {
	const title = 200
	x, w := g.Across()
	g.Collection = Collection{
		Title: atlas.Column{X: x, Room: w, TitleY: title}, Cells: g.stoneCells(), One: g.oneStone(), Words: g.typedWords(),
		Empty:   Told{atlas.Column{X: x, Room: w, TitleY: 300}, 4, atlas.ReadPx, 72},
		Removal: Removal{Name: rect(x, 250, w, 260), Called: atlas.Column{X: x, Room: w, TitleY: 590}, Bare: atlas.Column{X: x, Room: w, TitleY: 300}, With: Told{atlas.Column{X: x, Room: w, TitleY: 80}, 3, atlas.LongPx, atlas.LongStep}},
		Copied:  g.copied(), Two: g.Along(2),
	}
	const top, apart, shapesTall, coloursTall = 250, 18, 1000, 460
	shapes, colours, tall := 5, 4, 1
	if !g.Wide() {
		shapes, colours, tall = 2, 2, 2
	}
	down := (int(collection.Shapes) + shapes - 1) / shapes
	g.Collection.Shapes = atlas.Grid(rect(x, top, w, min(shapesTall*tall, g.End()-top)), shapes, down, apart)[:collection.Shapes]
	g.Collection.Colours = atlas.Grid(rect(x, top, w, coloursTall*tall), colours, int(gems.Colours)/colours, apart)
}

func (g *Geometry) stoneCells() (cells []StoneCell) {
	const (
		top, apart, inside       = 232, 18, 12
		words                    = 210 // under the outline
		nameTall, rule, kind, by = 98, 98, 60, 20
	)
	across, down := 4, 2
	if !g.Wide() {
		across, down = 2, 4
	}
	x, w := g.Across()
	for _, r := range atlas.Grid(image.Rect(x, top, x+w, g.End()), across, down, apart) {
		foot := r.Max.Y
		cells = append(cells, StoneCell{
			Box: r, Face: image.Rect(r.Min.X+inside, r.Min.Y+inside, r.Max.X-inside, foot-words),
			Name:  image.Rect(r.Min.X+inside+inside, foot-rule-nameTall, r.Max.X-inside-inside, foot-rule-inside/2),
			RuleY: foot - rule, KindY: foot - kind, MassY: foot - by,
		})
	}
	return cells
}

func (g *Geometry) oneStone() OneStone {
	const (
		top, apart, head       = 156, 24, 94 // head is over a box
		wideBox, tallBox       = 960, 730
		right, rightW, linesAt = 1040, 1080, 150
		tallLines, warned      = 1010, 104
		baseline               = 34
	)
	x, w := g.Across()
	at := OneStone{Half: 330}
	columns, lines, linesW, y := 1, right, rightW, linesAt
	name := g.stoneBox(x, top, wideBox)
	from := g.stoneBox(x, name.Area.Max.Y+apart, wideBox)
	drawing := image.Rect(x, from.Area.Max.Y+apart, x+wideBox, g.End())
	if !g.Wide() {
		columns, lines, linesW, y, at.Half = 2, x, w, tallLines, 420
		name = g.stoneBox(x, top, tallBox)
		from = g.stoneBox(x+w-tallBox, top, tallBox)
		drawing = image.Rect(x, name.Area.Max.Y+apart, x+w, tallLines-apart)
	}
	at.Boxes = [application.StoneBoxes]writing.Box{application.NameBox: name, application.FromBox: from}
	at.Drawing = drawing
	at.Warning = atlas.Column{X: lines, Room: linesW, TitleY: y + baseline}
	at.Bar = rect(lines, y, linesW, atlas.HeadBar)
	at.Under = at.Bar.Add(image.Pt(0, warned))
	at.Rows, at.Lower = g.stoneLines(at.Bar, columns), g.stoneLines(at.Under, columns)
	return at
}

// stoneLines are the lines of a stone under a bar, down one column and then the next.
func (g *Geometry) stoneLines(bar image.Rectangle, columns int) (out []image.Rectangle) {
	const apart = 24
	n := (int(collection.Figures) + 3) / columns // with its kind, its shape and its colour
	for _, c := range atlas.Grid(image.Rect(bar.Min.X, bar.Max.Y, bar.Max.X, g.End()), columns, 1, apart) {
		out = append(out, atlas.Grid(c, 1, n, 0)...)
	}
	return out
}

// stoneBox is a box to write in with its head over it, w wide.
func (g *Geometry) stoneBox(x, y, w int) (b writing.Box) {
	const head, buttonTall, typeWide, clearWide, apart, labelDown = 94, 80, 170, 180, 16, 56
	b.Clear = rect(x+w-clearWide, y, clearWide, buttonTall)
	b.Type = rect(b.Clear.Min.X-apart-typeWide, y, typeWide, buttonTall)
	b.Label = image.Pt(x, y+labelDown)
	b.Scale = float64(w) / boxWide
	b.Area = rect(x, y+head, w, int(math.Round(boxTall*b.Scale)))
	b.Look = writing.BoxLook{Px: atlas.LongPx, Step: 50, Most: 2, Inside: 24, Rule: 46, Over: 12}
	return b
}

func (g *Geometry) typedWords() TypedWords {
	const typed, tall, says, over = 246, 150, 470, 30
	x, w := g.Across()
	board := keys.Tall(keys.Writing)
	return TypedWords{Typed: rect(x, typed, w, tall), Says: Told{atlas.Column{X: x, Room: w, TitleY: says}, 2, atlas.LongPx, atlas.LongStep},
		Keys: keys.Board(image.Pt(x, g.End()-over-board), w, keys.Writing)}
}

func (g *Geometry) copied() Copied {
	const title, where, path, tall, says, px = 230, 330, 414, 130, 634, 52
	x, w := g.Across()
	at := Copied{Title: atlas.Column{X: x, Room: w, TitleY: title}, Where: atlas.Column{X: x, Room: w, TitleY: where}, Path: rect(x, path, w, tall), PathPx: px,
		Says: Told{atlas.Column{X: x, Room: w, TitleY: says}, 4, atlas.LongPx, 60}, Apart: 92}
	if !g.Wide() {
		at.PathPx = 48
	}
	return at
}
