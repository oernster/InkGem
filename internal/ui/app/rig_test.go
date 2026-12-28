package app

import (
	"slices"
	"testing"
	"time"

	worded "remarkablepro-common/application/atlas"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"
	"remarkablepro-common/ui/screens"

	"inkgem/internal/application"
	"inkgem/internal/ui/layout"
	"inkgem/internal/ui/paint"
	"inkgem/testkit"
)

// drawn is the real painter with the places it draws, its frames saying what
// was drawn in place of the drawing. Each subject's pages are in its own test.
type drawn struct {
	*paint.Painter
	atlaskit.Saying
}

func (p drawn) Front(of application.FrontPage) atlas.Drawn {
	return p.Said(p.Painter.Front(of), "front")
}

// rig is the app over what is built in and the tablet it runs on. Its store
// may be changed only between a frame seen and the next tap.
type rig struct {
	*atlaskit.Rig
	store *commonkit.Kept[worded.State[application.Page]]
	mine  *testkit.Stones
	after func(time.Duration) <-chan time.Time // nil for the clock's
}

func newRig(t *testing.T) *rig {
	return &rig{Rig: atlaskit.NewRig(t), store: &commonkit.Kept[worded.State[application.Page]]{}, mine: &testkit.Stones{}}
}

// start runs the app until the test ends.
func (r *rig) start() {
	painter := func(g layout.Geometry) Painter {
		p := paint.New(g, r.Fonts, screens.About{}).Showing(atlas.Pictures{Read: commonkit.Picture, Log: r.Log})
		return drawn{p, atlaskit.Says(p.Painter, r.Places)}
	}
	tablet := r.Tablet()
	if r.after != nil {
		tablet.After = r.after
	}
	r.Runs(New(Deps{
		Tablet: tablet, Desk: application.Open(testkit.Sources(), r.store, r.Books, r.mine.Cabinet(), r.Log),
		Painters: loop.Painters[Painter]{Landscape: painter(layout.Landscape), Portrait: painter(layout.Portrait)},
	}))
}

// opened is the app running, on the page a subject opens on.
func opened(t *testing.T, s application.Subject) *rig {
	r := newRig(t)
	r.start()
	r.Sees("front")
	if s != application.Front {
		r.Does(atlas.Open, slices.Index(application.Subjects, s))
	}
	return r
}
