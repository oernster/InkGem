// Package app is the atlas's own pages as the shared run loop shows them: which
// frame is drawn for what the desk is on and what a tap on one of them does.
package app

import (
	"image"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"

	"inkgem/internal/application"
	"inkgem/internal/ui/layout"
	"inkgem/internal/ui/paint"
)

// InternalFault titles the screen that says the app itself failed.
const InternalFault = "InkGem hit a problem"

// Painter draws the atlas's frames in one layout.
type Painter interface {
	loop.Painter
	Geometry() layout.Geometry

	Front(of application.FrontPage) atlas.Drawn
	gemstonesPainter
	mineralsPainter
	lightPainter
	cutPainter
	crystalsPainter
	identifyPainter
	spectraPainter
	originsPainter
	treatmentsPainter
	collectionPainter
}

// Deps are the collaborators the composition root hands over.
type Deps struct {
	loop.Tablet
	Desk     *application.Desk
	Painters loop.Painters[Painter]
}

// view is what is showing with all it needs to be drawn again as it was left:
// the page of a list.
type view struct{ page int }

// pages are the atlas's own.
type pages struct {
	desk     *application.Desk
	painters loop.Painters[Painter]
	view     view
}

// New builds the run loop, opening on the front page (FR-009).
func New(d Deps) *loop.Loop {
	return loop.New(d.Tablet, loop.Atlas{
		Fault: InternalFault, Desk: d.Desk, Pages: &pages{desk: d.Desk, painters: d.Painters},
		Painter: func(l surface.Layout) loop.Painter { return d.Painters.For(l) },
	})
}

// Turn goes to a page of the list showing; Leave back to the desk's own page.
func (a *pages) Turn(page int) { a.view.page = page }
func (a *pages) Leave()        { a.view = view{} }

// Page is what is showing, drawn; says is what came of asking for its article.
func (a *pages) Page(l surface.Layout, says string) atlas.Drawn {
	p := a.painters.For(l)
	switch a.desk.Page().Subject {
	case application.Gemstones:
		return a.gemstones(p, says)
	case application.Minerals:
		return a.minerals(p, says)
	case application.Light:
		return a.light(p, says)
	case application.Cut:
		return a.cut(p, says)
	case application.Crystals:
		return a.crystals(p, says)
	case application.Identify:
		return a.identify(p, says)
	case application.Spectra:
		return a.spectra(p, says)
	case application.Origins:
		return a.origins(p, says)
	case application.Treatments:
		return a.treatments(p, says)
	case application.Collection:
		return a.collection(p, says)
	}
	return p.Front(a.desk.TheFront())
}

// Tap answers a tap on a page of a subject.
func (a *pages) Tap(l surface.Layout, s atlas.Spot, at image.Point) {
	p := a.painters.For(l)
	switch s.Act.Block() {
	case paint.GemstonesActs:
		a.gemstonesTap(p, s, at)
	case paint.MineralsActs:
		a.mineralsTap(p, s, at)
	case paint.LightActs:
		a.lightTap(p, s, at)
	case paint.CutActs:
		a.cutTap(p, s, at)
	case paint.CrystalsActs:
		a.crystalsTap(p, s, at)
	case paint.IdentifyActs:
		a.identifyTap(p, s, at)
	case paint.SpectraActs:
		a.spectraTap(p, s, at)
	case paint.OriginsActs:
		a.originsTap(p, s, at)
	case paint.TreatmentsActs:
		a.treatmentsTap(p, s, at)
	case paint.CollectionActs:
		a.collectionTap(p, s, at)
	}
}
