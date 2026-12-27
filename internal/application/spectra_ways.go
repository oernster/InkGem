package application

import (
	"slices"

	"inkgem/internal/domain/spectra"
)

// SeeSpectra goes to a list of the subject or to its opening page.
func (d *Desk) SeeSpectra(v SpectraView) { d.page.Subject, d.page.Spectra.View = Spectra, v }

// SortBands lists what the stones take away in another order.
func (d *Desk) SortBands(by BandOrder) { d.page.Spectra.Order = by }

// OpenRow shows the stone in place i of the paper's rows or puts it under the one showing
// where that is what is being chosen.
func (d *Desk) OpenRow(i int) {
	at := &d.page.Spectra
	if key := d.Spectra.Rows[i].Key(); at.View == RowBeside {
		at.Beside = key
	} else {
		at.Row = key
	}
	at.View = OneRow
}

// OpenWhy shows what gives the stone in place i of the atlas's its colour, OpenRaman the first
// of its records and OpenReflected the light it sends back.
func (d *Desk) OpenWhy(i int) {
	d.SeeSpectra(OneWhy)
	d.page.Spectra.Stone = d.Stones.Stones[i].ID
}

func (d *Desk) OpenRaman(i int) {
	d.SeeSpectra(OneRaman)
	d.page.Spectra.Record = d.Spectra.RecordsOf(d.Stones.Stones[i].ID)[0].Key
}

func (d *Desk) OpenReflected(i int) {
	d.SeeSpectra(OneReflected)
	d.page.Spectra.Sample = d.Stones.Stones[i].ID
}

// WhyThisStone goes from a stone's bands to why it has its colour, ItsBands the other way: to
// the row of the paper last looked at where that is one of the stone's.
func (d *Desk) WhyThisStone() {
	at := &d.page.Spectra
	at.View, at.Stone = OneWhy, d.Spectra.Row(at.Row).Stone
}

func (d *Desk) ItsBands() { d.openBands(d.page.Spectra.Stone) }

func (d *Desk) openBands(stone string) {
	at := &d.page.Spectra
	rows := d.Spectra.RowsOf(stone)
	if !slices.ContainsFunc(rows, func(r *spectra.Row) bool { return r.Key() == at.Row }) {
		at.Row = rows[0].Key()
	}
	d.SeeSpectra(OneRow)
}

// ElementAt shows the stones the element in place i is named for; ElementOf those of the first
// that is named for the stone showing.
func (d *Desk) ElementAt(i int) {
	d.page.Spectra.View, d.page.Spectra.Element = ByElement, d.Spectra.Elements[i].Name
}

func (d *Desk) ElementOf() {
	if of := d.Spectra.ElementsOf(d.page.Spectra.Stone); len(of) > 0 {
		d.page.Spectra.Element = of[0].Name
	}
	d.page.Spectra.View = ByElement
}

// AnotherRecord goes round the records of the mineral showing.
func (d *Desk) AnotherRecord() {
	at := &d.page.Spectra
	all := d.Spectra.RecordsOf(d.Spectra.Record(at.Record).Stone)
	i := slices.IndexFunc(all, func(r *spectra.Raman) bool { return r.Key == at.Record })
	at.Record = all[(i+1)%len(all)].Key
}

// SeePeaks lists the peaks of a record or takes the list away; SeePastRed shows the light sent
// back past red or the light we see.
func (d *Desk) SeePeaks()            { d.page.Spectra.Peaks = !d.page.Spectra.Peaks }
func (d *Desk) SeePastRed(past bool) { d.page.Spectra.Infrared = past }
