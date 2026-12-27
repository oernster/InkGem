package application

import "remarkablepro-common/application/atlas"

// MineralAmong lets the tests find a mineral's page among pages of their own.
var MineralAmong = mineralAmong

// KeptAt lets them ask where a photograph's page is.
var KeptAt = keptAt

// Matter lets them ask what a page's notes belong to; false where it is about no one thing.
func (d *Desk) Matter() (atlas.Thing, bool) { return d.topic(d.page.Subject).Matter() }
