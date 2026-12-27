package fit

import (
	"slices"
	"testing"

	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"

	"inkgem/internal/application"
	"inkgem/internal/domain/gems"
	"inkgem/internal/ui/paint"
)

// stone is the place of one among the atlas's.
func (r rig) stone(key string) int {
	return slices.IndexFunc(r.Stones.Stones, func(s gems.Stone) bool { return s.ID == key })
}

// FR-080, FR-095, FR-096, FR-098: the page the subject opens on and each page of its lists
// hold their words.
func TestTheListsOfSpectraFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Spectra)
		r.Fits("the opening page", r.p.Spectra(r.Head(), r.TheSpectra()))
		r.Letters("the opening page", r.TheSpectra().Says+r.Head().Credit)
		for _, by := range []application.BandOrder{application.BandsByStone, application.ByItsColour, application.ByFirstBand} {
			r.SeeSpectra(application.AllBands)
			r.SortBands(by)
			r.EachPage("the bands", func(page int) atlas.Drawn { return r.p.Bands(r.Head(), r.TheBands(), page) })
			r.OpenRow(0)
			r.SeeSpectra(application.RowBeside)
			r.EachPage("another to choose", func(page int) atlas.Drawn { return r.p.Bands(r.Head(), r.TheBands(), page) })
			r.Fits("the one under it", r.p.Bands(r.Head(), r.TheBands(), -1))
		}
		for v, of := range map[application.SpectraView]func() application.HeldPage{
			application.WhyStones: r.TheWhyStones, application.RamanMinerals: r.TheRamanMinerals, application.ReflectedMinerals: r.TheReflectedMinerals,
		} {
			r.SeeSpectra(v)
			own := paint.SpectraButtons
			if v == application.WhyStones {
				own = paint.WhyButtons
			}
			r.Letters("a list", of().Says+r.Head().Credit)
			r.EachPage(r.Head().Title, func(page int) atlas.Drawn { return r.p.Held(r.Head(), of(), page, paint.OpenWhy, own...) })
		}
		for i := range r.Spectra.Elements {
			r.ElementAt(i)
			r.EachPage(r.TheElement().Says, func(page int) atlas.Drawn {
				return r.p.Held(r.Head(), r.TheElement(), page, paint.OpenWhy, paint.ElementButtons...)
			})
		}
	})
}

// FR-080, FR-100: every row of the paper holds its words over another and under one.
func TestEveryRowOfBandsFits(t *testing.T) {
	over(t, func(r rig) {
		for i := range r.Spectra.Rows {
			for range 2 { // as it is, then under the next
				page := r.TheRowAt(i)
				r.Letters(r.Head().Title, page.Seen+page.Missing+page.Listed+r.Head().Credit)
				r.Fits(r.Head().Title, r.p.Row(r.Head(), page, atlaskit.Coming[i%len(atlaskit.Coming)]))
				r.SeeSpectra(application.RowBeside)
				r.OpenRow(i)
				i = (i + 1) % len(r.Spectra.Rows)
			}
		}
	})
}

// TheRowAt is the page of the row in place i.
func (r rig) TheRowAt(i int) application.RowPage {
	r.SeeSpectra(application.AllBands)
	r.OpenRow(i)
	return r.TheRow()
}

// FR-098, FR-100: what gives every stone its colour holds its words.
func TestEveryCauseFits(t *testing.T) {
	over(t, func(r rig) {
		for i, w := range r.Spectra.Why {
			r.OpenWhy(r.stone(w.Stone))
			page := r.TheWhy()
			said := page.First + page.Missing + r.Head().Credit
			for _, s := range page.Sentences {
				said += s
			}
			r.Letters(w.Stone, said)
			r.Fits(w.Stone, r.p.Why(r.Head(), page, atlaskit.Coming[i%len(atlaskit.Coming)]))
		}
	})
}

// FR-095, FR-100: every Raman record holds its words with its facts and with its peaks.
func TestEveryRamanSpectrumFits(t *testing.T) {
	over(t, func(r rig) {
		for i := range r.Spectra.Records {
			key := r.Spectra.Records[i].Key
			r.OpenRaman(r.stone(r.Spectra.Records[i].Stone))
			for r.Page().Spectra.Record != key {
				r.AnotherRecord()
			}
			for range 2 {
				page := r.TheRaman()
				r.Letters(key, page.Mixed+page.Missing+r.Head().Credit+page.Rows[4].Value+page.Rows[5].Value)
				r.Fits(key, r.p.Raman(r.Head(), page, atlaskit.Coming[i%len(atlaskit.Coming)]))
				r.SeePeaks()
			}
		}
	})
}

// FR-096, FR-100: every sample holds its words in the light we see and past red.
func TestEveryReflectedSpectrumFits(t *testing.T) {
	over(t, func(r rig) {
		for i, one := range r.Spectra.Reflected {
			r.OpenReflected(r.stone(one.Stone))
			for _, past := range []bool{false, true} {
				r.SeePastRed(past)
				page := r.TheReflected()
				r.Letters(one.Stone, page.Says+page.Chart.Most.Words+page.Missing+r.Head().Credit)
				r.Fits(one.Stone, r.p.Reflected(r.Head(), page, atlaskit.Coming[i%len(atlaskit.Coming)]))
			}
			r.SeePastRed(false)
		}
	})
}

// NFR-USE: the subject's buttons are no smaller than the shared atlas's own.
func TestTheButtonsOfSpectraAreLargeEnough(t *testing.T) {
	const least = 76 // the buttons of a list of choices
	over(t, func(r rig) {
		r.ElementAt(0)
		drawn := []atlas.Drawn{r.p.Held(r.Head(), r.TheElement(), 0, paint.OpenWhy, paint.ElementButtons...)}
		r.OpenWhy(r.stone("alexandrite"))
		drawn = append(drawn, r.p.Why(r.Head(), r.TheWhy(), ""))
		r.SeeSpectra(application.AllBands)
		drawn = append(drawn, r.p.Bands(r.Head(), r.TheBands(), 0))
		for _, d := range drawn {
			for _, s := range d.Spots {
				if size := s.Box.Size(); s.Act.Block() == paint.SpectraActs && (size.X < least || size.Y < least) {
					t.Errorf("%d is %v", s.Act, size)
				}
			}
		}
	})
}
