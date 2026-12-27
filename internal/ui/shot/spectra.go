package shot

import (
	"slices"

	"inkgem/internal/application"
	"inkgem/internal/domain/gems"
	"inkgem/internal/ui/paint"
)

// spectra are the six pages of the approved drawings, then the lists and what no drawing has: a
// stone with more bands than labels have room for, one whose bands nobody saw, the element that
// colours stones, a mixture and the light past red.
func spectra(add adds, p *paint.Painter, d *application.Desk) {
	const first = 0
	named := func(id string) int {
		return slices.IndexFunc(d.Stones.Stones, func(s gems.Stone) bool { return s.ID == id })
	}
	rowOf := func(stone string) int {
		key := d.Spectra.RowsOf(stone)[0].Key()
		for i := range d.Spectra.Rows {
			if d.Spectra.Rows[i].Key() == key {
				return i
			}
		}
		return first
	}
	d.Show(application.Spectra)
	add("spectra", p.Spectra(d.Head(), d.TheSpectra()))
	d.SeeSpectra(application.AllBands)
	add("bands", p.Bands(d.Head(), d.TheBands(), first))
	d.OpenRow(rowOf("ruby"))
	add("absorption", p.Row(d.Head(), d.TheRow(), ""))
	d.OpenRow(rowOf("zircon"))
	add("absorption-many", p.Row(d.Head(), d.TheRow(), ""))
	d.OpenWhy(named("alexandrite"))
	add("why-colour", p.Why(d.Head(), d.TheWhy(), ""))
	d.OpenWhy(named("larimar"))
	add("why-colour-plain", p.Why(d.Head(), d.TheWhy(), ""))
	d.SeeSpectra(application.WhyStones)
	add("why-stones", p.Held(d.Head(), d.TheWhyStones(), first, paint.OpenWhy, paint.WhyButtons...))
	d.SeeSpectra(application.ByElement)
	add("elements", p.Held(d.Head(), d.TheElement(), first, paint.OpenWhy, paint.ElementButtons...))
	d.OpenRaman(named("quartz"))
	add("spectrum", p.Raman(d.Head(), d.TheRaman(), ""))
	d.OpenRaman(named("diamond"))
	add("spectrum-mixture", p.Raman(d.Head(), d.TheRaman(), ""))
	d.OpenReflected(named("malachite"))
	add("reflected", p.Reflected(d.Head(), d.TheReflected(), ""))
	d.SeePastRed(true)
	add("reflected-infrared", p.Reflected(d.Head(), d.TheReflected(), ""))
	d.SeePastRed(false)
	for name, id := range map[string]string{"colours-iolite": "iolite", "colours-tanzanite": "tanzanite", "colours-listed": "zircon", "colours-rays": "benitoite"} {
		d.OpenTurned(named(id))
		add(name, p.Colours(d.Head(), d.TheColours(), ""))
	}
	d.SortTurned(application.StrongestFirst)
	add("colours-strongest", p.Turned(d.Head(), d.TheTurned(), first))
	d.SortTurned(application.NoChange)
	add("colours-none", p.Held(d.Head(), d.TheUnturned(), first, paint.OpenGemstone, paint.TurnedButtons(application.NoChange)...))
	d.SortTurned(application.TurnedByName)
	add("colours-list", p.Turned(d.Head(), d.TheTurned(), first))
}
