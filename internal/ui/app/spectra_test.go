package app

import (
	"slices"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"inkgem/internal/application"
	"inkgem/internal/domain/spectra"
	"inkgem/internal/ui/paint"
	"inkgem/testkit"
)

func (p drawn) Spectra(h worded.Head, of application.SpectraPage) atlas.Drawn {
	return p.Said(p.Painter.Spectra(h, of), "spectra")
}

func (p drawn) Bands(h worded.Head, of application.BandsPage, page int) atlas.Drawn {
	return p.Said(p.Painter.Bands(h, of, page), "bands: order %d, picking %v, page %d", of.Order, of.Picking, page)
}

func (p drawn) Row(h worded.Head, of application.RowPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Row(h, of, says), "row: %s over %s", of.Name, of.Other.Name)
}

func (p drawn) Held(h worded.Head, of application.HeldPage, page int, open atlas.Act, own ...atlas.Button) atlas.Drawn {
	return p.Said(p.Painter.Held(h, of, page, open, own...), "held: %s, page %d", h.Title, page)
}

func (p drawn) Why(h worded.Head, of application.WhyPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Why(h, of, says), "why: %s", h.Title)
}

func (p drawn) Raman(h worded.Head, of application.RamanPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Raman(h, of, says), "raman: %s, %s, peaks %v", h.Title, of.Chart.Tops[0].Words, of.Listed)
}

func (p drawn) Reflected(h worded.Head, of application.ReflectedPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Reflected(h, of, says), "reflected: %s, past red %v", h.Title, of.Infrared)
}

func (p drawn) Turned(h worded.Head, of application.TurnedPage, page int) atlas.Drawn {
	return p.Said(p.Painter.Turned(h, of, page), "turned: order %d, page %d", of.Order, page)
}

func (p drawn) Colours(h worded.Head, of application.ColoursPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Colours(h, of, says), "colours: %s", h.Title)
}

// rowAt is the place of a stone's row in the paper's.
func rowAt(stone string) int {
	key := testkit.Sources().Spectra.RowsOf(stone)[0].Key()
	return slices.IndexFunc(testkit.Sources().Spectra.Rows, func(r spectra.Row) bool { return r.Key() == key })
}

// FR-001, FR-008, FR-080: the subject opens from its tile; its list is put in another order,
// turns with the tablet and opens a stone, under which another is put.
func TestTheBandsOpen(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Spectra)
	r.Sees("spectra")
	r.Does(paint.SeeSpectra, int(application.AllBands))
	r.Sees("bands: order 0, picking false, page 0")
	r.Does(atlas.Turn, 1)
	r.Sees("bands: order 0, picking false, page 1")
	r.Does(paint.SortBands, int(application.ByItsColour))
	r.Sees("bands: order 1, picking false, page 0")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("bands: order 1, picking false, page 0")
	r.opensListed("bands: ", paint.OpenRow, rowAt("ruby"))
	r.Sees("row: Ruby over Emerald")
	r.Does(atlas.Move, 1)
	r.Sees("row: ")
	r.Does(atlas.Move, -1)
	r.Sees("row: Ruby over Emerald")
	r.Does(paint.SeeSpectra, int(application.RowBeside))
	r.Sees("bands: order 1, picking true")
	r.opensListed("bands: ", paint.OpenRow, rowAt("amethyst"))
	r.Sees("row: Ruby over Amethyst")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("bands: order 1, picking false")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-098: a stone's colour is told, leads to the stones of the same element and to its bands.
func TestWhereAColourLeads(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Spectra)
	r.Sees("spectra")
	r.Does(paint.SeeSpectra, int(application.WhyStones))
	r.Sees("held: Why this colour, page 0")
	r.Does(paint.SeeSpectra, int(application.ByElement))
	r.Sees("held: By element, page 0")
	r.Does(paint.ElementAt, 1)
	r.Sees("held: By element, page 0")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("held: Why this colour")
	r.opensListed("held: ", paint.OpenWhy, stoneAt("alexandrite"))
	r.Sees("why: Alexandrite: why it changes")
	r.Does(paint.ItsBands, 0)
	r.Sees("row: Alexandrite over Emerald")
	r.Does(paint.WhyThisStone, 0)
	r.Sees("why: Alexandrite: why it changes")
	r.Does(paint.ElementOf, 0)
	r.Sees("held: By element, page")
}

// FR-095, FR-096: a mineral's spectra open from their lists, with their other records, their
// peaks and the light past red.
func TestTheMeasuredSpectraOpen(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Spectra)
	r.Sees("spectra")
	r.Does(paint.SeeSpectra, int(application.RamanMinerals))
	r.Sees("held: Laser light, page 0")
	r.opensListed("held: ", paint.OpenRaman, stoneAt("quartz"))
	r.Sees("raman: Quartz: laser light, 464.4, peaks false")
	r.Does(paint.SeePeaks, 0)
	r.Sees("raman: Quartz: laser light, 464.4, peaks true")
	r.Does(paint.AnotherRecord, 0)
	r.Sees("raman: Quartz: laser light, 468.7, peaks true")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
	r.Does(atlas.Open, slices.Index(application.Subjects, application.Spectra))
	r.Sees("spectra")
	r.Does(paint.SeeSpectra, int(application.ReflectedMinerals))
	r.Sees("held: Light sent back, page 0")
	r.opensListed("held: ", paint.OpenReflected, stoneAt("malachite"))
	r.Sees("reflected: Malachite: light sent back, past red false")
	r.Does(paint.SeePastRed, 1)
	r.Sees("reflected: Malachite: light sent back, past red true")
	r.Does(paint.SeePastRed, 0)
	r.Sees("reflected: Malachite: light sent back, past red false")
}

// FR-092: the stones that change colour open from those with a reason for theirs; one leads to
// its two rays and to why it has its colour, from where it is a button away.
func TestTheColoursOpen(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Spectra)
	r.Sees("spectra")
	r.Does(paint.SeeSpectra, int(application.WhyStones))
	r.Sees("held: Why this colour, page 0")
	r.Does(paint.SeeSpectra, int(application.TurnedStones))
	r.Sees("turned: order 0, page 0")
	r.Does(paint.SortTurned, int(application.StrongestFirst))
	r.Sees("turned: order 1, page 0")
	r.Does(paint.SortTurned, int(application.NoChange))
	r.Sees("held: More than one colour, page 0")
	r.Does(paint.SortTurned, int(application.TurnedByName))
	r.Sees("turned: order 0, page 0")
	r.opensListed("turned: ", paint.OpenTurned, stoneAt("emerald"))
	r.Sees("colours: Emerald: its colours")
	r.Does(paint.OpenWhy, stoneAt("emerald"))
	r.Sees("why: Emerald: why this colour")
	r.Does(paint.OpenTurned, stoneAt("emerald"))
	r.Sees("colours: Emerald: its colours")
	r.Does(paint.TwoRaysOf, stoneAt("emerald"))
	r.Sees("two rays")
}

// opensListed turns the pages of a list to one of its rows and taps it.
func (r *rig) opensListed(says string, open atlas.Act, at int) {
	r.T.Helper()
	const most = 40 // pages of any list
	for page := range most {
		if _, shown := r.Places.Page.Has(open, at); shown {
			break
		}
		if _, there := r.Places.Page.Has(atlas.Turn, page); there {
			r.Does(atlas.Turn, page)
			r.Sees(says)
		}
	}
	r.Does(open, at)
}
