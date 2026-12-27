package fit

import (
	"testing"

	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"

	"inkgem/internal/application"
	"inkgem/internal/ui/paint"
)

// FR-092: the stones that change colour in each order, those that do not and the page of every
// one of them hold their words.
func TestTheColoursFit(t *testing.T) {
	over(t, func(r rig) {
		for _, by := range []application.TurnOrder{application.TurnedByName, application.StrongestFirst} {
			r.SortTurned(by)
			r.EachPage("the stones that change", func(page int) atlas.Drawn { return r.p.Turned(r.Head(), r.TheTurned(), page) })
			r.Letters("the stones that change", r.TheTurned().Says+r.Head().Credit)
		}
		r.SortTurned(application.NoChange)
		r.EachPage("those that do not", func(page int) atlas.Drawn {
			return r.p.Held(r.Head(), r.TheUnturned(), page, paint.OpenGemstone, paint.TurnedButtons(application.NoChange)...)
		})
		for i, of := range r.Spectra.Turned {
			r.OpenTurned(r.stone(of.Stone))
			page := r.TheColours()
			r.Letters(r.Head().Title, page.First+page.ShownOf+page.NotKnown+page.Heated+page.Title+page.Foot+r.Head().Credit)
			r.Fits(r.Head().Title, r.p.Colours(r.Head(), page, atlaskit.Coming[i%len(atlaskit.Coming)]))
		}
	})
}
