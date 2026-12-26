package app

import (
	"slices"
	"strings"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/keys"

	"inkgem/internal/application"
	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/identify"
	"inkgem/internal/ui/layout"
	"inkgem/internal/ui/paint"
)

func (p drawn) Measures(h worded.Head, of application.MeasuresPage) atlas.Drawn {
	var set []string
	for _, r := range of.Readings {
		set = append(set, r.Value.Value+" within "+r.Off.Value)
	}
	return p.Said(p.Painter.Measures(h, of), "measured: %s; rays %s; colour %s; %s", strings.Join(set, "; "), of.Rays, of.Colour, of.Title)
}

func (p drawn) Entry(h worded.Head, of application.EntryPage) atlas.Drawn {
	return p.Said(p.Painter.Entry(h, of), "typed: %s, %s; %s", of.Title, of.Typed, of.Refused)
}

func (p drawn) Fits(h worded.Head, of application.FitsPage, page int) atlas.Drawn {
	return p.Said(p.Painter.Fits(h, of, page), "what fits: %s, page %d", of.Title, page)
}

const allLeftOut = "measured: not set within 0.003; not set within 0.003; not set within 0.05; not set within 0.002; rays not known; colour not set"

// FR-001, FR-008, FR-070, FR-075: the subject opens from its tile, each arrow and button
// does what it says and what was set outlives a turn of the tablet and the front page.
func TestTheIdentifyOpen(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Identify)
	r.Sees(allLeftOut)
	r.Does(paint.SeeWhatFits, 0)
	r.Sees(identify.NothingSet.String())
	r.Does(paint.MoreFigure, int(application.FigureOf(identify.Index, false)))
	r.Sees("measured: 1.544 within")
	r.Does(paint.MoreFigure, int(application.FigureOf(identify.Index, false)))
	r.Sees("measured: 1.545 within")
	r.Does(paint.LessFigure, int(application.FigureOf(identify.Index, true)))
	r.Sees("measured: 1.545 within 0.002")
	r.Does(paint.SetRays, int(gems.Two))
	r.Sees("rays two; colour not set")
	r.Does(paint.SetColour, int(gems.Violet))
	r.Sees("rays two; colour violet")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("rays two; colour violet")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
	r.Does(atlas.Open, slices.Index(application.Subjects, application.Identify))
	r.Sees("rays two; colour violet")
	r.Does(paint.ClearReading, int(identify.Index))
	r.Sees("measured: not set within 0.003")
	r.Does(paint.ClearMeasured, 0)
	r.Sees(allLeftOut)
}

// FR-070: a figure is typed on the number pad; one that cannot be is refused.
func TestAFigureIsTyped(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Identify)
	gravity := int(application.FigureOf(identify.Gravity, false))
	key := func(types string, does keys.Doing) {
		t.Helper()
		r.Press(paint.FigureKey, layout.Portrait.Identify.Pad.Keys(), types, does)
	}
	r.Sees(allLeftOut)
	r.Does(paint.TypeFigure, gravity)
	r.Sees("typed: Specific gravity: what did you measure?, ;")
	shows := func(typed string) {
		t.Helper()
		r.Sees("typed: Specific gravity: what did you measure?, " + typed + ";")
	}
	typed := ""
	for _, l := range []string{"3", "5", ".", "2"} {
		key(l, keys.Typing)
		typed += l
		shows(typed)
	}
	r.Does(paint.PutTyped, 0)
	r.Sees("35.2 is not taken")
	for range 3 {
		key("", keys.Delete)
		typed = typed[:len(typed)-1]
		shows(typed)
	}
	for _, l := range []string{".", "5", "2"} {
		key(l, keys.Typing)
		typed += l
		shows(typed)
	}
	r.Does(paint.PutTyped, 0)
	r.Sees("3.52 within 0.05")
	r.Does(paint.TypeFigure, gravity)
	shows("3.52")
	key("9", keys.Typing)
	shows("9")
	r.Does(paint.LeaveTyped, 0)
	r.Sees("3.52 within 0.05")
	r.Does(paint.TypeFigure, gravity)
	shows("3.52")
	r.Does(paint.WithoutTyped, 0)
	r.Sees(allLeftOut)
}

// FR-071: the list turns its pages, goes back to what was measured, starts again at its
// first page and opens a gemstone.
func TestTheListOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Identify)
	r.Sees(allLeftOut)
	r.Does(paint.SetColour, int(gems.Red))
	r.Sees("colour red")
	r.Does(paint.SeeWhatFits, 0)
	r.Sees("what fits: Red, page 0")
	r.Does(atlas.Turn, 1)
	r.Sees("what fits: Red, page 1")
	r.Does(paint.ChangeMeasured, 0)
	r.Sees("colour red")
	r.Does(paint.SeeWhatFits, 0)
	r.Sees("what fits: Red, page 0")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("colour red")
	r.Does(paint.SeeWhatFits, 0)
	r.Sees("what fits: Red, page 0")
	r.Does(paint.OpenCandidate, 0)
	r.Sees("gemstone: ")
}
