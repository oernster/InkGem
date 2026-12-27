// Package photo names the photographs built in with who made them and the terms they are
// passed on under (REQUIREMENTS.md FR-003).
package photo

import "cmp"

// Picture is a photograph: what it shows, then its file's name and page on Wikimedia Commons,
// who made it and the licence it is passed on under. Shown stands on the page for a maker
// whose name the panel has no letters for.
type Picture struct {
	Key, Words                 string
	File, Page, Maker, Licence string
	Shown                      string `json:",omitzero"`
}

// Credit is who made it and its licence, as a page says it.
func (p Picture) Credit() string { return cmp.Or(p.Shown, p.Maker) + ", " + p.Licence }

// Album is some of them.
type Album []Picture

// Of is the one with a key; one of nothing where there is none.
func (a Album) Of(key string) Picture {
	for _, p := range a {
		if p.Key == key {
			return p
		}
	}
	return Picture{}
}
