package application

// Subject is a part of the atlas with a tile of its own. What is kept has its
// number, so a new one goes at the end.
type Subject int

const (
	// Front is the front page, which is no subject.
	Front Subject = iota
	Gemstones
	Minerals
	Light
	Cut
	Crystals
	Identify
	Spectra
	Origins
	Treatments
	Collection
	subjects
)

// Subjects are those with a tile on the front page, in the order of the tiles
// (FR-001).
var Subjects = []Subject{Gemstones, Minerals, Light, Cut, Crystals, Spectra, Origins, Treatments, Identify, Collection}

// Page is what is showing with where each subject was left since the atlas
// opened. A bookmark is one with its own subject's place alone.
type Page struct {
	Subject    Subject
	Gemstones  GemstonesAt
	Minerals   MineralsAt
	Light      LightAt
	Cut        CutAt
	Crystals   CrystalsAt
	Identify   IdentifyAt
	Spectra    SpectraAt
	Origins    OriginsAt
	Treatments TreatmentsAt
	Collection CollectionAt
}

// Of is the subject showing; At the page with another in its place.
func (p Page) Of() Subject { return p.Subject }

func (p Page) At(s Subject) Page {
	p.Subject = s
	return p
}

// With is p gone to from's subject at the place from has in it.
func (p Page) With(from Page) Page {
	switch p.Subject = from.Subject; p.Subject {
	case Gemstones:
		p.Gemstones = from.Gemstones
	case Minerals:
		p.Minerals = from.Minerals
	case Light:
		p.Light = from.Light
	case Cut:
		p.Cut = from.Cut
	case Crystals:
		p.Crystals = from.Crystals
	case Identify:
		p.Identify = from.Identify
	case Spectra:
		p.Spectra = from.Spectra
	case Origins:
		p.Origins = from.Origins
	case Treatments:
		p.Treatments = from.Treatments
	case Collection:
		p.Collection = from.Collection
	}
	return p
}
