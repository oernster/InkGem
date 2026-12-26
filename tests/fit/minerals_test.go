package fit

import (
	"strings"
	"testing"

	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"

	"inkgem/internal/application"
	"inkgem/internal/ui/paint"
)

// FR-030: every page of the list holds its words in both orders.
func TestTheMineralsFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Minerals)
		for range 2 {
			for _, row := range r.TheMinerals().Rows {
				r.Letters(row.Name, row.Name+row.Formula+row.System+row.None+strings.Join(row.Gemstones, ""))
			}
			r.EachPage("the minerals", func(page int) atlas.Drawn {
				of := r.p.Minerals(r.Head(), r.TheMinerals(), page)
				r.apart("the minerals", of)
				return of
			})
			r.SortMinerals()
		}
	})
}

// FR-031: every mineral's page and all its figures hold their words, whichever of its
// gemstones are showing and whatever comes of asking for its article.
func TestEveryMineralFits(t *testing.T) {
	over(t, func(r rig) {
		for i, s := range r.Stones.Minerals() {
			r.SeeMineral(s.ID)
			page := r.TheMineral()
			r.titled(page.Name)
			r.Letters(s.ID, page.Class+page.Credit+page.None+page.More+page.Formula.Value+strings.Join(page.Words, " ")+r.Head().Credit)
			for first := r.Page(); ; {
				r.fitting(s.ID, r.p.Mineral(r.Head(), r.TheMineral(), atlaskit.Coming[i%len(atlaskit.Coming)]), page.Rows...)
				if r.MoreGemstones(); r.Page() == first {
					break
				}
			}
			r.SeeMinerals(application.MineralFigures)
			r.sheet(s, r.TheMineralFigures(), paint.MineralSheet)
		}
	})
}
