package theme

import (
	"image/color"

	shared "remarkablepro-common/ui/theme"
)

// The points of a lattice: those at the corners of its cell and those between them.
var (
	CornerPoint = shared.Blue
	MiddlePoint = shared.Red
	// CellLine is an edge of a cell behind the atoms in it.
	CellLine = shared.Idle
)

// atoms are the colours of the elements in the structures, pure hues that the panel shows
// apart: no two that are drawn in one crystal share one.
var atoms = map[string]color.RGBA{
	"O":  shared.Red,
	"Si": shared.Yellow, "S": shared.Yellow,
	"Al": shared.Cyan, "Ti": shared.Cyan, "Zn": shared.Cyan,
	"Be": shared.Green, "B": shared.Green, "F": shared.Green,
	"Ca": shared.Blue, "Fe": shared.Blue, "Zr": shared.Blue,
	"Na": shared.Purple, "K": shared.Purple,
	"Mg": shared.Orange, "Li": shared.Orange,
	"C": shared.Black, "H": shared.White,
}

// Atom is the colour of an element's atoms; false for one that has none yet.
func Atom(symbol string) (color.RGBA, bool) {
	c, ok := atoms[symbol]
	return c, ok
}
