// Package theme is where the atlas's colours live: the shared module's pure
// hues and greys, since a muted shade reads as grey on the panel
// (NFR-COLOUR-001). Each thing coloured is named or keyed beside its colour.
package theme

import (
	"image/color"

	shared "remarkablepro-common/ui/theme"
)

// The page's ground and its ink.
var (
	White = shared.White
	Black = shared.Black
)

// Hues are those a spectrum is drawn in, from the least bent to the most.
var Hues = []color.RGBA{shared.Red, shared.Orange, shared.Yellow, shared.Green, shared.Cyan, shared.Blue, shared.Purple}

// The parts of the drawings: a stone and the light in it.
var (
	Stone = shared.Yellow
	Ray   = shared.Blue
)

// What a measurement says of a stone: it fits, it conflicts or it is not known.
var (
	Fits      = shared.Green
	Conflicts = shared.Red
	Unknown   = shared.White
)

// Line is a thin rule between figures. The bar of a stone that is ranked is Known to where
// its range starts and Reach from there to where that ends.
var (
	Line  = shared.Line
	Known = shared.Blue
	Reach = shared.Cyan
)
