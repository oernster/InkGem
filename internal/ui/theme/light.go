package theme

import (
	"image/color"

	"remarkablepro-common/domain/hues"
	shared "remarkablepro-common/ui/theme"
)

// Light in the drawings: a ray, one polarised in the page and across it, one in green and
// in violet beside the first. Rule is the grid of a graph and the part nobody measured.
var (
	Lit         = shared.Red
	InPage      = shared.Red
	AcrossPage  = shared.Blue
	GreenLight  = shared.Green
	VioletLight = shared.Purple
	Rule        = shared.Line
)

// Hue is the colour of a wavelength's hue, for those that can be seen.
func Hue(h hues.Hue) color.RGBA { return Hues[hues.Red-h] }
