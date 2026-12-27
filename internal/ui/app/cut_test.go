package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"inkgem/internal/application"
	"inkgem/internal/domain/cut"
	"inkgem/internal/domain/faceted"
	"inkgem/internal/ui/paint"
)

func (p drawn) Cut(h worded.Head, of application.CutPage) atlas.Drawn {
	set := ""
	for _, s := range of.Steppers {
		set += s.Value + " "
	}
	return p.Said(p.Painter.Cut(h, of), "cut: %s, %s: %s", of.Title, of.Heading, set)
}

func (p drawn) CutStones(h worded.Head, of application.Stones) atlas.Drawn {
	return p.Said(p.Painter.CutStones(h, of), "stones to cut")
}

// FR-001, FR-008, FR-050: the subject opens from its tile and each arrow changes what it
// stands beside; the shape outlives a turn of the tablet.
func TestTheCutOpen(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Cut)
	r.Sees("cut: A diamond lit from above", "34.5° 40.75° 57% 3% thick 589.3 nm 0° ")
	r.Does(paint.MoreCut, int(cut.Pavilion))
	r.Sees("34.5° 41° 57% 3% thick 589.3 nm 0° ")
	r.Does(paint.LessCut, int(cut.Table))
	r.Sees("34.5° 41° 56% 3% thick 589.3 nm 0° ")
	r.Does(paint.MoreCut, int(cut.Kinds)) // the light
	r.Sees("34.5° 41° 56% 3% thick 600 nm 0° ")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("34.5° 41° 56% 3% thick 600 nm 0° ")
	r.Does(paint.ResetCut, 0)
	r.Sees("34.5° 40.75° 57% 3% thick 589.3 nm 0° ")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-054: Each colour and the way back, another stone and one ray in it.
func TestThePagesOfTheCut(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Cut)
	r.Sees("cut: ", "Where 1,000 rays end up")
	r.Does(paint.SeeCut, int(application.EachColour))
	r.Sees("cut: ", "One ray: its angle")
	r.Does(paint.SeeCut, int(application.WholeCut))
	r.Sees("Where 1,000 rays end up")
	r.Does(paint.SeeCut, int(application.CutStones))
	r.Sees("stones to cut")
	r.Does(paint.PickCut, placeOf("quartz"))
	r.Sees("cut: Quartz lit from above")
	r.Does(paint.RayOfCut, 0)
	r.Sees("light: Light leaving quartz")
}

func (p drawn) Solid(h worded.Head, of application.SolidPage) atlas.Drawn {
	return p.Said(p.Painter.Solid(h, of), "solid: %s, %s at %s", of.Title, of.Words, of.Steppers[1].Value)
}

func (p drawn) SolidLit(h worded.Head, of application.SolidLightPage) atlas.Drawn {
	return p.Said(p.Painter.SolidLit(h, of), "solid light: %s, %s: %s %s lamps %s", of.Title, of.Skies[of.Sky], of.Rows[0].Value, of.Steppers[0].Value, of.Steppers[3].Value)
}

func (p drawn) Cuts(h worded.Head, of application.CutsPage) atlas.Drawn {
	return p.Said(p.Painter.Cuts(h, of), "all cuts")
}

// FR-090, FR-109: from the slice to the solid, its light and another cut; the light is worked
// out before it is drawn.
func TestTheSolidsOpen(t *testing.T) {
	t.Parallel()
	const crown, lamps, view = int(faceted.CrownAngle), int(faceted.Settings), int(faceted.Settings) + 2
	r := opened(t, application.Cut)
	r.Sees("cut: ")
	r.Does(paint.SeeCut, int(application.SolidCut))
	r.Sees("solid: The round brilliant, 57 facets", "at 14°")
	r.Does(paint.MoreSolid, view)
	r.Sees("at 24°")
	r.Does(paint.SeeCut, int(application.SolidLit))
	r.Sees("solid light: Diamond, round brilliant, Small lamps: 74.9% 34.5° lamps 0°")
	r.Does(paint.MoreSolid, lamps)
	r.Does(paint.LessSolid, crown)
	r.Sees("34° lamps 5°")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("34° lamps 5°")
	r.Does(paint.SeeSky, int(application.WhereFrom))
	r.Sees("Where from: ")
	r.Does(paint.ResetSolid, 0)
	r.Sees("Where from: 74.9% 34.5° lamps 0°")
	r.Does(paint.SeeCut, int(application.AllCuts))
	r.Sees("all cuts")
	r.Does(paint.PickSolid, 0)
	r.Sees("solid: The point cut")
	r.Does(paint.SeeCut, int(application.WholeCut))
	r.Sees("cut: A diamond lit from above")
}
