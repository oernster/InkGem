package application

import (
	"slices"

	"remarkablepro-common/application/atlas"

	"inkgem/internal/domain/gems"
)

// Find lists what the reader entered: the stones in the order the atlas finds them, a
// mineral with its gemstones after it and one found by its formula, then whatever else has
// such a name (FR-014).
func (d *Desk) Find(typed string) atlas.Search {
	found := atlas.Search{Typed: typed}
	things := d.Things()
	add := func(at int) {
		if !slices.ContainsFunc(found.Rows, func(r atlas.Listed) bool { return r.At == at }) {
			found.Rows = append(found.Rows, atlas.Listed{At: at, Name: things[at].Name, Under: things[at].Under})
		}
	}
	for _, s := range d.Stones.Find(typed) {
		for at, t := range things {
			if isOf(t.Page, s) {
				add(at)
			}
		}
	}
	for _, r := range d.Desk.Find(typed).Rows {
		add(r.At)
	}
	return found.Told()
}

// isOf says that a page is a stone's own.
func isOf(p Page, s *gems.Stone) bool {
	return p.Subject == Gemstones && p.Gemstones.Stone == s.ID || p.Subject == Minerals && p.Minerals.Mineral == s.ID
}
