package theme

import (
	"image/color"

	shared "remarkablepro-common/ui/theme"

	"inkgem/internal/domain/gems"
)

// looks are the colours of a stone that have a pure hue; the panel shows no pink and no
// brown, so those are named alone.
var looks = map[gems.Colour]color.RGBA{
	gems.Red: shared.Red, gems.Orange: shared.Orange, gems.Yellow: shared.Yellow, gems.Green: shared.Green,
	gems.Blue: shared.Blue, gems.Violet: shared.Purple, gems.Black: shared.Black,
}

// Look is the hue shown beside a colour's name; false for one that is named alone.
func Look(c gems.Colour) (color.RGBA, bool) {
	look, ok := looks[c]
	return look, ok
}

// Says is the colour behind what a measurement says of a stone, by the domain's answers.
var Says = [...]color.RGBA{Unknown, Fits, Conflicts}
