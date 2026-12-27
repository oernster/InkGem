package application_test

import (
	"slices"
	"testing"

	. "inkgem/internal/application"
	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/spectra"
)

// showing is the ID of the stone that the page is about, by the page's own account.
func (d desk) showing() string {
	p := d.Page()
	switch p.Subject {
	case Gemstones:
		return p.Gemstones.Stone
	case Minerals:
		return p.Minerals.Mineral
	case Origins:
		return p.Origins.Stone
	case Treatments:
		return p.Treatments.Stone
	}
	at := p.Spectra
	switch at.View {
	case OneRow:
		return d.Spectra.Row(at.Row).Stone
	case OneRaman:
		return d.Spectra.Record(at.Record).Stone
	case OneReflected:
		return at.Sample
	case OneTurned:
		return at.Turned
	}
	return at.Stone
}

// FR-114, FR-116: every link of each gemstone leads to a page about that stone; each link
// stands on as many pages as the data has stones for it and every page has one.
func TestTheLinksOfEveryGemstone(t *testing.T) {
	t.Parallel()
	d := opened()
	counts := map[StoneLink]int{}
	leads := map[StoneLink][]Subject{ItsWhy: {Spectra}, ItsTurned: {Spectra}, ItsSpectrum: {Spectra}, ItsPlaces: {Origins}, ItsTreatments: {Treatments}}
	for _, s := range d.Stones.Gemstones() {
		d.OpenGemstone(s.ID)
		links := d.TheGemstone().Links
		same(t, s.ID+" has a link", len(links) > 0, true)
		same(t, s.ID+" has them in order, each once", slices.IsSorted(links) && len(slices.Compact(slices.Clone(links))) == len(links), true)
		for _, l := range links {
			counts[l]++
			d.OpenGemstone(s.ID)
			d.Follow(l)
			same(t, s.ID+": where "+l.String()+" leads", slices.Contains(leads[l], d.Page().Subject), true)
			same(t, s.ID+": whose page "+l.String()+" is", d.showing(), s.ID)
			again := opened(d.Page())
			again.Return(0)
			same(t, s.ID+": "+l.String()+" is a page that is there", again.Head().Title+again.showing(), d.Head().Title+s.ID)
		}
	}
	for l, want := range map[StoneLink]int{ItsWhy: 75, ItsTurned: 24, ItsSpectrum: 72, ItsPlaces: 147, ItsTreatments: 77} {
		same(t, "stones with "+l.String(), counts[l], want)
	}
}

// FR-116: a stone of which nothing is held of a kind has no link to it: iolite has its colours
// in place of why; taaffeite has its places alone.
func TestALinkThatLeadsNowhereIsLeftOut(t *testing.T) {
	t.Parallel()
	d := opened()
	for id, want := range map[string][]StoneLink{
		"emerald": {ItsWhy, ItsSpectrum, ItsPlaces, ItsTreatments}, "taaffeite": {ItsPlaces},
	} {
		d.OpenGemstone(id)
		same(t, "the links of "+id, slices.Equal(d.TheGemstone().Links, want), true)
	}
	d.OpenGemstone("iolite")
	same(t, "the first of iolite's", d.TheGemstone().Links[0], ItsTurned)
	for l, want := range map[StoneLink]string{ItsWhy: "Why this colour", ItsTurned: "Its colours", ItsSpectrum: "Its spectrum", ItsPlaces: "Where found", ItsTreatments: "Treatments"} {
		same(t, "its button", l.String(), want)
	}
}

// FR-115: from each page of spectra about one stone a button goes to the page of that stone.
func TestTheWayBackToTheStone(t *testing.T) {
	t.Parallel()
	d := opened()
	back := func(id string) {
		t.Helper()
		title := d.Head().Title
		d.ToTheStone()
		same(t, "from "+title, d.showing(), id)
		want := Minerals
		if d.Stones.Stone(id).Gem {
			want = Gemstones
		}
		same(t, "the subject from "+title, d.Page().Subject, want)
	}
	of := func(id string) int {
		return slices.IndexFunc(d.Stones.Stones, func(s gems.Stone) bool { return s.ID == id })
	}
	for i, r := range d.Spectra.Rows {
		d.SeeSpectra(AllBands)
		d.OpenRow(i)
		back(r.Stone)
	}
	for _, w := range d.Spectra.Why {
		d.OpenWhy(of(w.Stone))
		back(w.Stone)
	}
	for _, r := range d.Spectra.Records {
		d.OpenRaman(of(r.Stone))
		back(r.Stone)
	}
	for _, r := range d.Spectra.Reflected {
		d.OpenReflected(of(r.Stone))
		back(r.Stone)
	}
	for _, r := range d.Spectra.Turned {
		d.OpenTurned(of(r.Stone))
		back(r.Stone)
	}
}

// FR-114: a stone the paper has twice opens on the row last looked at; another on its first.
func TestTheSpectrumLastLookedAt(t *testing.T) {
	t.Parallel()
	d := opened()
	twice := slices.IndexFunc(d.Spectra.Rows, func(r spectra.Row) bool {
		return d.Stones.Stone(r.Stone).Gem && d.Spectra.RowsOf(r.Stone)[0].Key() != r.Key()
	})
	id := d.Spectra.Rows[twice].Stone
	follow := func(id string) string {
		d.OpenGemstone(id)
		d.Follow(ItsSpectrum)
		return d.Page().Spectra.Row
	}
	first := d.Spectra.RowsOf(id)[0].Key()
	same(t, "at first", follow(id), first)
	d.SeeSpectra(AllBands)
	d.OpenRow(twice)
	same(t, "the one last looked at", follow(id), d.Spectra.Rows[twice].Key())
	follow("emerald")
	same(t, "after another stone", follow(id), first)
}
