package theme

import (
	"image/color"

	shared "remarkablepro-common/ui/theme"
)

// Those of the maps: how many gemstones a country has, the sea of a map of a part of the
// world, the borders of the whole world, the bar of a way and the mark of a place.
var (
	NoGemstones = shared.White
	Few         = shared.Yellow
	Many        = shared.Orange
	Most        = shared.Red
	Sea         = shared.Cyan
	Border      = shared.Idle
	OfWay       = shared.Cyan
	Mark        = shared.Blue
)

// Those of the drawing of how gemstones form: grey rock with the lines of what was laid down
// in it, what is molten under it and in it and what comes of each.
var (
	Rock      = color.RGBA{0xdd, 0xdd, 0xdd, 0xff}
	Smoke     = color.RGBA{0xbb, 0xbb, 0xbb, 0xff}
	Mantle    = shared.Orange
	Molten    = shared.Red
	Pegmatite = shared.Yellow
	HotWater  = shared.Blue
	Folded    = shared.Purple
	Pipe      = shared.Green
	Falling   = shared.Orange
	Weather   = shared.Idle
)

// Ways are the nine ways' own, in their order.
var Ways = []color.RGBA{Mantle, Molten, Pegmatite, HotWater, Folded, Weather, Sea, White, White}
