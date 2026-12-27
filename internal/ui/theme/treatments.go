package theme

import shared "remarkablepro-common/ui/theme"

// The parts of the drawings of ways to grow a stone. Each is named beside its drawing.
var (
	Metal   = shared.Idle // a vessel, a holder, a powder
	Melt    = shared.Orange
	Heat    = shared.Yellow // a furnace, a gas that burns, what is hot
	Boule   = shared.Red    // a crystal as it comes from a melt
	Seed    = shared.Cyan   // also what a crystal grows in or out of
	Chilled = shared.Blue
	Plasma  = shared.Purple
	Crystal = shared.Green
)

// What stands in for a stone is Copied beside the figure of the stone itself.
var (
	Itself = shared.Blue
	Copied = shared.Orange
)
