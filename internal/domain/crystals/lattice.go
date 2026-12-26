package crystals

import (
	"slices"
	"strings"

	"remarkablepro-common/domain/solid"
)

// Centring is where a lattice has points besides the corners of its cell.
type Centring int

const (
	Simple Centring = iota
	BodyCentred
	FaceCentred
	BaseCentred // in the middle of the face the first two edges make
	Rhombohedral
	centrings
)

// The points of a lattice's cell by where they are.
const (
	Corner = "corner"
	Middle = "middle"
)

// extra are the points besides the corners, in parts of the edges.
var extra = [centrings][][3]float64{
	BodyCentred: {{.5, .5, .5}},
	FaceCentred: {{0, .5, .5}, {.5, 0, .5}, {.5, .5, 0}},
	BaseCentred: {{.5, .5, 0}},
}

var centringNames = [centrings]string{"Simple", "Body-centred", "Face-centred", "Base-centred", "Rhombohedral"}

func (c Centring) String() string { return centringNames[c] }

// Lattice is one of the fourteen ways in which points can repeat through space with
// each seeing the same about it (FR-061).
type Lattice struct {
	System   System
	Centring Centring
}

// Lattices are the fourteen in the order they are shown.
var Lattices = [...]Lattice{
	{Cubic, Simple}, {Cubic, BodyCentred}, {Cubic, FaceCentred},
	{Tetragonal, Simple}, {Tetragonal, BodyCentred},
	{Orthorhombic, Simple}, {Orthorhombic, BaseCentred}, {Orthorhombic, BodyCentred}, {Orthorhombic, FaceCentred},
	{Hexagonal, Simple},
	{Trigonal, Rhombohedral},
	{Monoclinic, Simple}, {Monoclinic, BaseCentred},
	{Triclinic, Simple},
}

// Cell is the lattice's cell with its points for atoms, Corner and Middle.
func (l Lattice) Cell() solid.Cell {
	c := l.System.Cell()
	c.Atoms = []solid.Atom{{Element: Corner}}
	for _, at := range extra[l.Centring] {
		c.Atoms = append(c.Atoms, solid.Atom{Element: Middle, At: at})
	}
	return c
}

// Points is how many are drawn on the cell: a corner's is drawn at all eight and a
// face's on both sides.
func (l Lattice) Points() int {
	c := l.Cell()
	return len(c.Model(nil).Balls)
}

// letters are what the name of a crystal's symmetry begins with by its centring: a base
// may be on any of the three sides.
var letters = [centrings]string{"P", "I", "F", "ABC", "R"}

// latticeOf is the lattice a crystal repeats on by the name of its symmetry and by its
// cell; false for a name that is none.
func latticeOf(s System, group string, c *solid.Cell) (l Lattice, ok bool) {
	if group == "" {
		return l, false
	}
	at := slices.IndexFunc(letters[:], func(of string) bool { return strings.Contains(of, group[:1]) })
	if at < 0 {
		return l, false
	}
	l = Lattice{s, Centring(at)}
	switch {
	case s == Trigonal && l.Centring == Simple && c.System() == solid.HexagonalCell:
		l.System = Hexagonal
	case s == Monoclinic && l.Centring == BodyCentred: // the same points on other edges
		l.Centring = BaseCentred
	}
	return l, slices.Contains(Lattices[:], l)
}
