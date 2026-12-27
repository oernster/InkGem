package theme

import (
	"image/color"
	"math"

	"remarkablepro-common/domain/hues"
	shared "remarkablepro-common/ui/theme"

	"inkgem/internal/domain/faceted"
)

// facets are the colours the kinds of facet are drawn in: no two beside each other in one
// view of a stone share one. The girdle, which is no facet, is a pale grey.
var facets = [faceted.Kinds]color.RGBA{
	faceted.Table: shared.White, faceted.Star: shared.Yellow, faceted.Kite: shared.Cyan, faceted.UpperGirdle: shared.Green,
	faceted.Girdle: Girdle, faceted.LowerGirdle: shared.Orange, faceted.Main: shared.Red, faceted.Culet: shared.Blue,
	faceted.Step: shared.Yellow, faceted.Chevron: shared.Yellow, faceted.OctahedronFace: shared.Cyan,
	faceted.CrownTriangle: shared.Yellow, faceted.CrossFacet: shared.Cyan, faceted.Base: shared.White,
}

// Girdle is the band round a stone.
var Girdle = shared.Named("cccccc")

// Facet is the colour of a facet; a step under the girdle is told from one over it.
func Facet(f faceted.Plane) color.RGBA {
	if f.Kind == faceted.Step && !f.Crown {
		return shared.Orange
	}
	return facets[f.Kind]
}

// Tone is the colour of a square of a face.
func Tone(t faceted.Tone) color.RGBA {
	if t.Hue != hues.Infrared {
		return Hue(t.Hue)
	}
	const full = 0xff
	g := uint8(full * t.Grey / (faceted.Greys - 1))
	return color.RGBA{g, g, g, full}
}

// Seen is the grey where two images of a black drawing lie over each other, each with half the
// light: how much of the place each of them covers, from nothing to one.
func Seen(first, second float64) color.RGBA {
	const full, left = 0xff, 0.6 // what is left of the light where one of them is
	g := uint8(math.Round(full * (1 - (1-left)*first) * (1 - (1-left)*second)))
	return color.RGBA{g, g, g, full}
}

// Share is the grey of so much light.
func Share(of float64) color.RGBA {
	const full = 0xff
	g := uint8(math.Round(full * of))
	return color.RGBA{g, g, g, full}
}

// The two rays, told apart by their dashes too.
var (
	Ordinary      = shared.Blue
	Extraordinary = shared.Red
)

// Fates are the colours of where light comes from.
var Fates = [faceted.Fates]color.RGBA{faceted.FromAbove: shared.White, faceted.FromHead: shared.Named("a0a0a0"), faceted.FromBelow: shared.Black}

// Bright is a stone where light comes to the eye; Dark is one where none does.
var Bright, Dark = []color.RGBA{shared.White}, []color.RGBA{shared.Black}

// Fire is the hues that a stone shows where only part of the light comes one way.
var Fire = []color.RGBA{shared.Red, shared.Yellow, shared.Cyan, shared.Blue}
