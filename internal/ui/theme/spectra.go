package theme

import (
	shared "remarkablepro-common/ui/theme"

	"inkgem/internal/domain/faceted"
)

// What a stone does to light: Kept is the light it takes away, NotTold a part of it that no
// source says anything of. Shifted is the line of a laser's light, SentBack that of the light
// a mineral returns.
var (
	Kept     = shared.Black
	NotTold  = shared.Line
	Shifted  = shared.Red
	SentBack = shared.Black
	Greyish  = Fates[faceted.FromHead] // a stone called grey
)
