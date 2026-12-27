// Package application is what the atlas shows and how it answers the reader: the
// page showing, where each subject was left and the words and figures of each
// page, ready to be drawn. The bookmarks, the notes and the search are the shared
// atlas's.
package application

import (
	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/logging"

	"inkgem/internal/domain/crystals"
	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/optics"
	"inkgem/internal/domain/origins"
	"inkgem/internal/domain/photo"
	"inkgem/internal/domain/spectra"
	"inkgem/internal/domain/treatments"
)

// Sources are what the pages show.
type Sources struct {
	Structures crystals.Atlas
	Optics     *optics.Atlas     // the indices, for light and the cut stones
	Stones     *gems.Atlas       // the gemstones and the minerals
	Spectra    *spectra.Atlas    // what light each takes and sends back
	Origins    *origins.Atlas    // where they are found and how they form
	Treated    *treatments.Atlas // what people do to them and grow
	Photos     photo.Album       // the photographs of light in a stone
}

// Desk is what is showing. Only the run loop uses it.
type Desk struct {
	Sources
	*atlas.Desk[Subject, Page]
	page Page
	mine *mine // the reader's own stones
}

// Open is the desk on the front page with each subject as it first shows
// (FR-009) and the bookmarks. A state that cannot be read is logged and leaves
// none of them.
func Open(from Sources, store atlas.Store[Page], books atlas.Notebooks, own Cabinet, log logging.Logger) *Desk {
	d := &Desk{Sources: from}
	d.mine = openMine(d, own, books, log)
	d.Desk = atlas.Open(atlas.Seam[Subject, Page]{
		Page: &d.page, Subjects: Subjects, Topic: d.topic, NotFor: notFor,
		On: func(p Page) atlas.Topic[Page] { return d.on(p).topic(p.Subject) },
	}, store, books, log)
	return d
}

// on is a desk of the same data showing p. It has nothing of the shared desk,
// which shows the page of the first.
func (d *Desk) on(p Page) *Desk {
	at := *d
	at.Desk, at.page = nil, p
	return &at
}
