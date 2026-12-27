package sources

import (
	"errors"
	"fmt"
	"image"
	"slices"
	"strings"

	"remarkablepro-common/domain/passage"

	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/photo"
	"inkgem/internal/domain/treatments"
)

// WrittenShot is a photograph that is no stone's own as it is kept by hand: its key, the words
// that stand under it and what stands there for a maker the panel has no letters for.
type WrittenShot struct {
	Key, Words, Shown string
	WrittenPicture
}

// told is what the atlas says of it.
func (w WrittenShot) told() photo.Picture {
	return photo.Picture{Key: w.Key, Words: w.Words, File: w.File, Page: w.Page, Maker: w.Maker, Licence: w.Licence, Shown: w.Shown}
}

// Album is what the atlas says of some.
func Album(of []WrittenShot) (out photo.Album) {
	for _, w := range of {
		out = append(out, w.told())
	}
	return out
}

// WrittenTreatments is the list of the treatments, the grown stones, the imitations and the
// inclusions as it is kept by hand.
type WrittenTreatments struct {
	treatments.Atlas
	Pictures []WrittenShot
}

// ErrTreatments is a list that does not hold together.
var ErrTreatments = errors.New("the list of the treatments")

// The rooms these photographs are made for: a page's own width and a place in a list.
var (
	ShotRoom      = image.Pt(1500, 1000)
	SmallShotRoom = image.Pt(640, 480)
)

// Treatments are what is built in, made from the list. Every stone must be among those of the
// atlas, every photograph named must be there and used; no sentence passed on may say what
// treating or growing a stone takes (FR-104).
func Treatments(in WrittenTreatments, stones *gems.Atlas) (out treatments.Atlas, err error) {
	out = in.Atlas
	out.Pictures, out.Otherwise = Album(in.Pictures), slices.Clone(in.Otherwise)
	for i, s := range out.Otherwise {
		if s.Mixture {
			out.Otherwise[i].Says.Text = "" // its article stays, its words do not
		}
	}
	fault := func(form string, of ...any) {
		err = errors.Join(err, fmt.Errorf("%w: "+form, append([]any{ErrTreatments}, of...)...))
	}
	used, stands := map[string]bool{}, map[string]bool{}
	for _, p := range in.Pictures {
		used[p.Key] = false
	}
	known := func(id, where string) {
		if id != "" && stones.Stone(id) == nil {
			fault("%s names the stone %q", where, id)
		}
	}
	shown := func(where string, keys ...string) {
		for _, key := range keys {
			if _, there := used[key]; key != "" && !there {
				fault("%s names the photograph %q", where, key)
			}
			used[key] = true
		}
	}
	of := func(where string, all []treatments.Stone) {
		for _, s := range all {
			known(s.ID, where)
		}
	}
	for _, all := range [][]treatments.Kind{out.Treatments, out.Ways, out.Inclusions} {
		for _, k := range all {
			if stands[k.ID] {
				fault("%s stands there twice", k.ID)
			}
			stands[k.ID] = true
			known(k.Stands, k.ID)
			of(k.ID, k.Stones)
			shown(k.ID, k.Pictures...)
		}
	}
	of("grown otherwise", out.Otherwise)
	of("never grown", out.Never)
	for _, p := range out.Pairs {
		known(p.Stone, p.By)
		known(p.Is, p.By)
		shown(p.By, p.Picture)
		if f := p.Figures; f != nil && !(strings.Contains(f.Says.Text, f.Index) && strings.Contains(f.Says.Text, f.Gravity)) {
			fault("the figures of %s are not in their sentence", p.By)
		}
	}
	shown("grown or imitated", out.Apart.Pictures...)
	for key, by := range used {
		if !by {
			fault("no page shows the photograph %q", key)
		}
	}
	out.Sayings(func(about string, s treatments.Saying) {
		// How many of the animals in amber are insects is no figure of a treatment.
		if found := treatments.Recipe(s.Text); found != "" && about != "life, " {
			fault("%s: %q tells what it takes", about, found)
		}
	})
	return out, err
}

// TreatmentPassages are every sentence of the list by its article at its revision, so that
// each article is read once. Those that are not passed on are held to theirs as well.
func TreatmentPassages(in WrittenTreatments) map[string]passage.Passage {
	out := map[string]passage.Passage{}
	hold := func(_ string, s treatments.Saying) {
		key := fmt.Sprintf("%s at %d", s.Article, s.Revision)
		p := out[key]
		p.Article, p.Revision, p.Sentences = s.Article, s.Revision, append(p.Sentences, s.Text)
		out[key] = p
	}
	in.Sayings(hold)
	for _, s := range in.Otherwise {
		if s.Mixture {
			hold(s.ID, s.Says)
		}
	}
	return out
}
