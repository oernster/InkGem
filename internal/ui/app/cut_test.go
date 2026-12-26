package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"inkgem/internal/application"
	"inkgem/internal/domain/cut"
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
