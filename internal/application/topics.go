package application

import "remarkablepro-common/application/atlas"

// topic is a subject as the shared desk uses it; nil for the front page.
func (d *Desk) topic(s Subject) atlas.Topic[Page] {
	rest := subject{d, s}
	switch s {
	case Gemstones:
		return gemstonesTopic{rest}
	case Minerals:
		return mineralsTopic{rest}
	case Light:
		return lightTopic{rest}
	case Cut:
		return cutTopic{rest}
	case Crystals:
		return crystalsTopic{rest}
	case Identify:
		return identifyTopic{rest}
	case Spectra:
		return spectraTopic{rest}
	case Origins:
		return originsTopic{rest}
	case Treatments:
		return treatmentsTopic{rest}
	case Collection:
		return collectionTopic{rest}
	}
	return nil
}

// subject answers for one what its own topic does not: its name over the page, a page about
// no one thing, with no article, nothing to be found and nowhere further to go.
type subject struct {
	*Desk
	of Subject
}

func (t subject) Heading() string                 { return t.of.String() }
func (t subject) Reading() string                 { return "" }
func (t subject) Step(int)                        {}
func (t subject) Matter() (atlas.Thing, bool)     { return atlas.Thing{}, false }
func (t subject) Entries() []atlas.Findable[Page] { return nil }
