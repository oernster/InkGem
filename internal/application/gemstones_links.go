package application

import "inkgem/internal/domain/gems"

// StoneLink is what another subject holds of a gemstone, as a button on its page (FR-114).
type StoneLink int

const (
	ItsWhy      StoneLink = iota // what gives it its colour
	ItsTurned                    // its colours as it is turned, where nothing says why
	ItsSpectrum                  // its bands, else the light it sends back, else its laser light
	ItsPlaces
	ItsTreatments
)

func (l StoneLink) String() string {
	return [...]string{"Why this colour", "Its colours", "Its spectrum", "Where found", "Treatments"}[l]
}

// linksOf are the links of a gemstone; what nothing is held of has none (FR-116).
func (d *Desk) linksOf(s *gems.Stone) (links []StoneLink) {
	switch {
	case d.Spectra.WhyOf(s.ID) != nil:
		links = append(links, ItsWhy)
	case d.Spectra.TurnedOf(s.ID) != nil:
		links = append(links, ItsTurned)
	}
	if len(d.Spectra.RowsOf(s.ID)) > 0 || d.Spectra.ReflectedBy(s.ID) != nil || len(d.Spectra.RecordsOf(s.ID)) > 0 {
		links = append(links, ItsSpectrum)
	}
	if of := d.Origins.Stone(s.ID); of != nil && of.Any() {
		links = append(links, ItsPlaces)
	}
	if d.Treated.Of(s.ID).Any() {
		links = append(links, ItsTreatments)
	}
	return links
}

// Follow goes to what a link of the gemstone showing leads to. Each is a button only where
// there is something.
func (d *Desk) Follow(l StoneLink) {
	s := d.gemstone()
	i := d.numbered(s)
	switch l {
	case ItsWhy:
		d.OpenWhy(i)
	case ItsTurned:
		d.OpenTurned(i)
	case ItsSpectrum:
		d.openSpectrum(s.ID, i)
	case ItsPlaces:
		d.OpenOriginOf(i)
	case ItsTreatments:
		d.OpenTreated(i)
	}
}

// openSpectrum shows the first kind of spectrum that is held of a stone.
func (d *Desk) openSpectrum(id string, i int) {
	switch {
	case len(d.Spectra.RowsOf(id)) > 0:
		d.openBands(id)
	case d.Spectra.ReflectedBy(id) != nil:
		d.OpenReflected(i)
	default:
		d.OpenRaman(i)
	}
}

// openPage goes to a stone's own page among the gemstones or the minerals.
func (d *Desk) openPage(s *gems.Stone) {
	if s.Gem {
		d.OpenGemstone(s.ID)
		return
	}
	d.SeeMineral(s.ID)
}

// ToTheStone goes from a page of spectra to that of the stone it is about (FR-115).
func (d *Desk) ToTheStone() { d.openPage(d.spectrumStone()) }
