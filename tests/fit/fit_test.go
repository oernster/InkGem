// Package fit lays the pages of everything built in and holds their words to
// their places.
package fit

import (
	"testing"

	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/screens"

	"inkgem"
	"inkgem/internal/application"
	"inkgem/internal/ui/layout"
	"inkgem/internal/ui/paint"
	"inkgem/testkit"
)

// rig is a painter of one layout over what is built in.
type rig struct {
	atlaskit.Fit
	*application.Desk
	p *paint.Painter
	g layout.Geometry
}

// over is a desk over what is built in with own as its reader's stones.
func (rig) over(own application.Cabinet) *application.Desk {
	return application.Open(testkit.Sources(), shots.Nowhere[application.Page]{}, &shots.Notebooks{}, own, &commonkit.Log{})
}

// over runs a test over what is built in, in each layout, beside the others.
func over(t *testing.T, test func(rig)) {
	atlaskit.Over(t, 1, func(f atlaskit.Fit, l surface.Layout, _ int) {
		g := layout.For(l)
		p := paint.New(g, f.Fonts, screens.About{Title: "InkGem"}).Showing(atlas.Pictures{Read: commonkit.Picture, Log: &commonkit.Log{}})
		test(rig{f, rig{}.over(new(testkit.Stones).Cabinet()), p, g})
	})
}

// FR-001: the front page holds its words, whose letters the font has.
func TestTheFrontPageFits(t *testing.T) {
	over(t, func(r rig) {
		for _, s := range application.Subjects {
			r.Letters("a tile", s.String()+s.Under())
		}
		r.Fits("the front page", r.p.Front(r.TheFront()))
	})
}

// FR-010: what About says of the atlas and its sources ends above Back, with a
// blank strip between them.
func TestAboutEndsAboveBack(t *testing.T) {
	info, err := screens.NewInfo(screens.Files{
		Manifest: inkgem.Manifest, Logo: inkgem.Logo, Subtitle: application.Subtitle, Version: inkgem.Version,
		Licence: inkgem.Licence, Address: inkgem.LicenceAddress, Credits: paint.Credits,
	})
	if err != nil {
		t.Fatal(err)
	}
	atlaskit.Over(t, 1, func(f atlaskit.Fit, l surface.Layout, _ int) {
		f.About(paint.New(layout.For(l), f.Fonts, info.About).Painter, info.About)
	})
}
