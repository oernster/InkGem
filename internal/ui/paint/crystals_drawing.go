package paint

import (
	"cmp"
	"image"
	"image/color"
	"slices"

	"remarkablepro-common/domain/solid"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/solids"
	shared "remarkablepro-common/ui/theme"

	"inkgem/internal/domain/crystals"
	"inkgem/internal/ui/theme"
)

// How a structure may be looked at (FR-062).
const (
	FromCorner = solids.FromCorner
	StraightOn = solids.AlongEdge // along the third edge of its cell
)

// look is how the atoms of a structure are drawn. Those there are many of between the
// others are smaller, to be told apart by more than their colour.
var look = solids.Look{
	Colour: theme.Atom, Edges: theme.CellLine, Least: leastBall,
	Smaller: func(element string) bool { return slices.Contains(small, element) },
}

// leastBall is a ball's radius where the atoms seen lie one before another, in pixels.
const leastBall = 13

var small = []string{"O", "F", "H"}

// DrawSystem draws a cell of a crystal system into r with a point at each corner, its
// hidden edges dashed (FR-060). It is Schematic, as it is for a mineral whose atoms are not
// held (FR-065).
func DrawSystem(c canvas.Canvas, r image.Rectangle, s crystals.System) {
	cell := s.Cell()
	cell.Atoms = []solid.Atom{{Element: crystals.Corner}}
	drawCell(c, r, s, cell, weightsIn(r))
}

// DrawLattice draws a lattice's cell into r with its points (FR-061).
func DrawLattice(c canvas.Canvas, r image.Rectangle, l crystals.Lattice) {
	drawCell(c, r, l.System, l.Cell(), weightsIn(r))
}

// weights are how heavily a cell is drawn, in pixels: a point's radius and the edge round
// it; how wide an edge of the cell is and a hidden one with its dashes.
type weights struct{ point, round, line, behind, on, off float64 }

// weightsIn are those of a drawing as large as r.
func weightsIn(r image.Rectangle) weights {
	const (
		share, least, most  = .042, 8, 24 // the radius, of the drawing's shorter side and in pixels
		round, line, behind = .26, .45, .36
		on, off             = 1.1, .8
	)
	point := min(max(share*float64(min(r.Dx(), r.Dy())), least), most)
	return weights{point, round * point, line * point, behind * point, on * point, off * point}
}

func drawCell(c canvas.Canvas, r image.Rectangle, s crystals.System, cell solid.Cell, as weights) {
	const (
		about, ofRhombus, tilt = .5, .12, .3 // radians; a rhombus shows its shape from nearer its front
		rim                    = 1.2         // left round the points, of their radius
	)
	turn := solids.Turned(about, tilt)
	if s == crystals.Hexagonal {
		turn = solids.Turned(ofRhombus, tilt)
	}
	m := cell.Model(nil)
	points, edges := make([]solids.Place, len(m.Balls)), make([][2]solids.Place, len(m.Edges))
	all := []solids.Place{}
	for i, b := range m.Balls {
		points[i] = turn(b.At)
	}
	for i, e := range m.Edges {
		edges[i] = [2]solids.Place{turn(e[0]), turn(e[1])}
		all = append(all, edges[i][0], edges[i][1])
	}
	_, at := solids.Fit(r, rim*as.point, all)
	hidden := turn(cell.Place(behindAll(edges)))
	for _, dashed := range []bool{true, false} {
		for _, e := range edges {
			switch met := near(e[0], hidden) || near(e[1], hidden); {
			case met != dashed:
			case dashed:
				screens.Dashed(c, [][2]float64{at(e[0]), at(e[1])}, as.behind, screens.Dashes{On: as.on, Off: as.off}, shared.Black)
			default:
				screens.Strokes(c, shared.Black, as.line, [][2]float64{at(e[0]), at(e[1])})
			}
		}
	}
	order := make([]int, len(points))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(i, j int) int { return cmp.Compare(points[i][2], points[j][2]) })
	for _, i := range order {
		col := theme.CornerPoint
		if m.Balls[i].Element == crystals.Middle {
			col = theme.MiddlePoint
		}
		screens.Dot(c, at(points[i]), as.point, as.round, col, shared.Black)
	}
}

// near says that two places are one but for rounding.
func near(a, b solids.Place) bool {
	const hair = 1e-6
	for i := range a {
		if d := a[i] - b[i]; d > hair || d < -hair {
			return false
		}
	}
	return true
}

// behindAll is the corner of a cell that the rest of it hides, in parts of its edges: the
// one whose three faces all look away from the reader. It need not be the farthest off.
func behindAll(edges [][2]solids.Place) (corner [3]float64) {
	var way [3]solids.Place // of the three edges that meet at the first corner
	for w := range way {
		for i := range way[w] {
			way[w][i] = edges[w][1][i] - edges[w][0][i]
		}
	}
	cross := func(a, b solids.Place) solids.Place {
		return solids.Place{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
	}
	for w := range way {
		out := cross(way[(w+1)%len(way)], way[(w+2)%len(way)])
		along := out[0]*way[w][0] + out[1]*way[w][1] + out[2]*way[w][2]
		if out[2]*along < 0 { // the face at the edge's end looks away
			corner[w] = 1
		}
	}
	return corner
}

// DrawStructure draws a structure into r: one cell or several, seen from a corner or
// straight on. The balls show places, not sizes (FR-062, FR-064). It answers the elements
// that have no colour, of which there are none.
func DrawStructure(c canvas.Canvas, r image.Rectangle, s *crystals.Structure, several bool, v solids.View) (plain []string) {
	times := [3]int{}
	if several {
		times = s.Several
	}
	return look.Draw(c, r, solid.Undrawn, s.Model(times), v)
}

// The key of a structure's colours, in pixels.
const (
	KeyPx   = 34 // the size of its words
	KeyStep = 58 // from one line of it to the next
	keyBall = 17
	keyWord = 46 // from a ball's left edge to its name
	keyNext = 30 // from a name to the next ball
	keyUp   = 12 // from the words' line to a ball's middle
)

// DrawAtomKey names the element of each colour of a structure from at, the left end of its
// first line, in as many lines as room asks. It answers how many.
func DrawAtomKey(c canvas.Canvas, at image.Point, room int, s *crystals.Structure) (lines int) {
	const last = "O" // most of the balls are oxygen's, so the others are told first
	x, lines := at.X, 1
	elements := s.Elements()
	slices.SortStableFunc(elements, func(a, b string) int {
		switch {
		case a == b:
			return 0
		case a == last:
			return 1
		case b == last:
			return -1
		}
		return cmp.Compare(a, b)
	})
	for _, element := range elements {
		name := crystals.ElementName(element)
		if wide := keyWord + c.TextWidth(name, KeyPx, false); x > at.X && x+wide > at.X+room {
			x, lines = at.X, lines+1
		}
		y := at.Y + (lines-1)*KeyStep
		solids.Ball(c, [2]float64{float64(x + keyBall), float64(y - keyUp)}, keyBall, colourOf(element))
		x = c.Text(name, x+keyWord, y, KeyPx, false, shared.Black, canvas.Start) + keyNext
	}
	return lines
}

func colourOf(element string) color.RGBA {
	col, _ := theme.Atom(element) // a test finds one for each
	return col
}
