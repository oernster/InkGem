package app

import (
	"slices"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"inkgem/internal/application"
	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/optics"
	"inkgem/internal/ui/paint"
	"inkgem/testkit"
)

func (p drawn) Light(h worded.Head, of application.RayPage) atlas.Drawn {
	return p.Said(p.Painter.Light(h, of), "light: %s, %s, %s", of.Title, of.Angle.Value, of.Wave.Value)
}

func (p drawn) ThrownBack(h worded.Head, of application.ThrownPage) atlas.Drawn {
	return p.Said(p.Painter.ThrownBack(h, of), "thrown back: %s", of.In)
}

func (p drawn) ByColour(h worded.Head, of application.ColourPage) atlas.Drawn {
	names := ""
	for _, s := range of.Stones {
		names += s.Name + "; "
	}
	return p.Said(p.Painter.ByColour(h, of), "by colour: %sat %s", names, of.At)
}

func (p drawn) LightStones(h worded.Head, of application.Stones) atlas.Drawn {
	return p.Said(p.Painter.LightStones(h, of), "light's stones: %s", of.Title)
}

func (p drawn) TwoRays(h worded.Head, of application.TwoRaysPage) atlas.Drawn {
	return p.Said(p.Painter.TwoRays(h, of), "two rays: %s, %s, rays %v", of.Stone, of.Steppers[2].Value, of.Rays != nil)
}

func (p drawn) Doubled(h worded.Head, of application.DoubledPage) atlas.Drawn {
	return p.Said(p.Painter.Doubled(h, of), "doubled: %s", of.Says)
}

func (p drawn) Polarisers(h worded.Head, of application.PolarisersPage) atlas.Drawn {
	return p.Said(p.Painter.Polarisers(h, of), "polarisers: %s, %s", of.Under, of.Stepper.Value)
}

func placeOf(key string) int {
	return slices.IndexFunc(testkit.Sources().Optics.Stones, func(s optics.Stone) bool { return s.Key == key })
}

// FR-001, FR-008, FR-040: the subject opens from its tile, each arrow and button does what
// it says, the angle outlives a turn of the tablet and the front page (FR-009).
func TestTheLightOpen(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Light)
	r.Sees("light: Light leaving a diamond, 20.0°, 589.3 nm")
	r.Does(paint.TurnLight, 1)
	r.Sees("light: Light leaving a diamond, 21.0°, 589.3 nm")
	r.Does(paint.TurnLight, -1)
	r.Sees("20.0°")
	r.Does(paint.ShiftLight, -1)
	r.Sees("580 nm")
	r.Does(paint.SendLight, 1)
	r.Sees("light: Light going into a diamond, 20.0°, 580 nm")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("light: Light going into a diamond, 20.0°, 580 nm")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
	r.Does(atlas.Open, slices.Index(application.Subjects, application.Light))
	r.Sees("light: Light going into a diamond, 20.0°, 580 nm")
	r.Does(paint.SendLight, 0)
	r.Sees("leaving")
	r.Does(paint.ResetLight, 0)
	r.Sees("light: Light leaving a diamond, 20.0°, 589.3 nm")
}

// FR-091, FR-111 to FR-113: the pages of the two rays lead to one another, to a stone of the
// reader's choice and from the list back to the page it was asked for from.
func TestTheTwoRaysOpen(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Light)
	r.Sees("light: ")
	r.Does(paint.SplitLight, 0)
	r.Sees("two rays: Calcite, 45°, rays true")
	r.Does(paint.LessTwo, application.TwoLean)
	r.Sees("two rays: Calcite, 40°, rays true")
	r.Does(paint.ResetTwo, 0)
	r.Sees("two rays: Calcite, 45°, rays true")
	r.Does(paint.SeeLight, int(application.SeenDouble))
	r.Sees("doubled: 20 mm of calcite: 2.18 mm apart")
	r.Does(paint.MoreTwo, application.TwoStone)
	r.Sees("doubled: 20 mm of rutile")
	r.Does(paint.SeeLight, int(application.Polarisers))
	r.Sees("polarisers: Rutile, with the ways its two rays swing, 30°")
	r.Does(paint.MoreTwo, application.TwoTurn)
	r.Sees("40°")
	r.Does(paint.SeePlain, 1)
	r.Sees("polarisers: A stone of one index")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("held: ")
	r.Does(paint.PickTwo, slices.IndexFunc(testkit.Sources().Stones.Stones, func(s gems.Stone) bool { return s.ID == "zircon" }))
	r.Sees("polarisers: ")
	r.Does(paint.SeeLight, int(application.TwoRays))
	r.Sees("two rays: Zircon")
}

// FR-042, FR-043: the pages of light lead to one another and to a stone of the reader's
// choice.
func TestThePagesOfLight(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Light)
	r.Sees("light: ")
	r.Does(paint.SeeLight, int(application.ThrownBack))
	r.Sees("thrown back: Diamond in air")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("light's stones: Choose a stone")
	r.Does(paint.PickLight, placeOf("spinel"))
	r.Sees("thrown back: Spinel in air")
	r.Does(paint.SeeLight, int(application.ByColour))
	r.Sees("by colour: Diamond; Colourless sapphire; Quartz; at 589.3 nm")
	r.Does(paint.ShiftLight, 1)
	r.Sees("at 600 nm")
	r.Does(paint.SeeLight, int(application.ColourStones))
	r.Sees("light's stones: Choose stones")
	r.Does(paint.PickLight, placeOf("ruby"))
	r.Sees("light's stones: Choose stones")
	r.Does(paint.SeeLight, int(application.ByColour))
	r.Sees("by colour: Colourless sapphire; Quartz; Ruby; at 600 nm")
	r.Does(paint.SeeLight, int(application.OneRay))
	r.Sees("light: Light leaving a spinel")
	r.Does(paint.CutLight, 0)
	r.Sees("cut: A spinel lit from above")
}
