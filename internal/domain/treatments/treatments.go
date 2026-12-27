// Package treatments is what the atlas knows of what happened to a stone (FR-082, FR-104 to
// FR-108): how people change stones, how they grow them, what stands in for them and what
// lies inside them. Every sentence is one of an article's, unchanged.
package treatments

import (
	"regexp"
	"slices"
)

// Saying is a sentence with the article it is in and that article's revision.
type Saying struct {
	Text     string `json:",omitzero"`
	Article  string
	Revision int64
}

// Part is some sentences under a heading; one with none is not known.
type Part struct {
	Title     string
	Sentences []Saying
}

// Stone is a stone by its ID with what is said of it there. Mixture says that its sentence
// tells what to mix, which is not passed on (FR-104).
type Stone struct {
	ID      string
	Says    Saying
	Mixture bool `json:",omitzero"`
}

// Kind is a treatment, a way of growing a stone or a kind of inclusion. Article is the one to
// read about it, Pictures the keys of its photographs, the one that stands for it first.
// Stands is the ID of the stone that stands for it where it has no photograph.
type Kind struct {
	ID, Name, Line string
	Article        string
	Parts          []Part
	Stones         []Stone
	Pictures       []string `json:",omitempty"`
	Stands         string   `json:",omitzero"`
}

// Of is what is said of a stone there; false where nothing is.
func (k *Kind) Of(stone string) (Stone, bool) { return among(k.Stones, stone) }

func among(all []Stone, id string) (Stone, bool) {
	if i := slices.IndexFunc(all, func(s Stone) bool { return s.ID == id }); i >= 0 {
		return all[i], true
	}
	return Stone{}, false
}

// Figures are those a sentence gives of a material that is not among the atlas's stones, in
// its own digits; an empty one it does not give.
type Figures struct {
	Index   string `json:",omitzero"`
	Gravity string `json:",omitzero"`
	Says    Saying
}

// Pair is a stone with something that stands in for it. By is what that is called, Is the ID
// of the stone it is, whose figures it has; empty where it is none of the atlas's. Picture is
// the key of a photograph of it.
type Pair struct {
	Stone, By string
	Is        string `json:",omitzero"`
	Picture   string `json:",omitzero"`
	Says      Saying
	Figures   *Figures `json:",omitempty"`
}

// Apart is what parts a grown stone from a copied one, with the one name that is said of both.
// Pictures are the keys of the photographs of each, those of the grown first.
type Apart struct {
	Grown, Copied Saying
	Twice         []Saying
	Pictures      []string
}

// Picture is a photograph: what it shows, then its file's name and page on Wikimedia Commons,
// who made it and the licence it is passed on under. Shown stands on the page for a maker
// whose name the panel has no letters for.
type Picture struct {
	Key, Words                 string
	File, Page, Maker, Licence string
	Shown                      string `json:",omitzero"`
}

// Atlas is all of it. Otherwise are the stones grown in ways that have no page of their own,
// Never those never grown.
type Atlas struct {
	Treatments, Ways []Kind
	Otherwise, Never []Stone
	Inclusions       []Kind
	Pairs            []Pair
	Apart            Apart
	Pictures         []Picture
}

// Find is where a kind stands among some; -1 where it does not.
func Find(among []Kind, id string) int {
	return slices.IndexFunc(among, func(k Kind) bool { return k.ID == id })
}

// Picture is the photograph with a key; false where there is none.
func (a *Atlas) Picture(key string) (Picture, bool) {
	if i := slices.IndexFunc(a.Pictures, func(p Picture) bool { return p.Key == key }); i >= 0 {
		return a.Pictures[i], true
	}
	return Picture{}, false
}

// Said is a kind with what is said of one stone there.
type Said struct {
	Kind *Kind
	Says Saying
}

// Known is all that is told of one stone.
type Known struct {
	Treatments, Ways, Inclusions []Said
	// Otherwise is how it is grown where that has no page, Never that it never was.
	Otherwise, Never *Stone
	Pairs            []Pair
}

// Of is what is told of a stone.
func (a *Atlas) Of(stone string) (k Known) {
	in := func(all []Kind) (out []Said) {
		for i := range all {
			if s, has := all[i].Of(stone); has {
				out = append(out, Said{&all[i], s.Says})
			}
		}
		return out
	}
	one := func(all []Stone) *Stone {
		if s, has := among(all, stone); has {
			return &s
		}
		return nil
	}
	return Known{
		Treatments: in(a.Treatments), Ways: in(a.Ways), Inclusions: in(a.Inclusions),
		Otherwise: one(a.Otherwise), Never: one(a.Never), Pairs: a.Imitations(stone),
	}
}

// Grown says whether people have grown it.
func (k Known) Grown() bool { return len(k.Ways) > 0 || k.Otherwise != nil }

// Any says whether anything is told of it.
func (k Known) Any() bool {
	return len(k.Treatments) > 0 || len(k.Inclusions) > 0 || len(k.Pairs) > 0 || k.Grown() || k.Never != nil
}

// Imitations are what stands in for a stone.
func (a *Atlas) Imitations(stone string) (out []Pair) {
	for _, p := range a.Pairs {
		if p.Stone == stone {
			out = append(out, p)
		}
	}
	return out
}

// Imitated are the IDs of the stones that something stands in for, in the order of the pairs.
func (a *Atlas) Imitated() (out []string) {
	for _, p := range a.Pairs {
		if !slices.Contains(out, p.Stone) {
			out = append(out, p.Stone)
		}
	}
	return out
}

// Sayings are every sentence with what it is about; one that is not passed on is left out.
func (a *Atlas) Sayings(each func(about string, s Saying)) {
	stones := func(about string, all []Stone) {
		for _, s := range all {
			if !s.Mixture {
				each(about+", "+s.ID, s.Says)
			}
		}
	}
	for _, all := range [][]Kind{a.Treatments, a.Ways, a.Inclusions} {
		for _, k := range all {
			for _, p := range k.Parts {
				for _, s := range p.Sentences {
					each(k.ID+", "+p.Title, s)
				}
			}
			stones(k.ID, k.Stones)
		}
	}
	stones("grown", a.Otherwise)
	stones("never grown", a.Never)
	for _, p := range a.Pairs {
		each(p.Stone+" and "+p.By, p.Says)
		if p.Figures != nil {
			each(p.Stone+" and "+p.By, p.Figures.Says)
		}
	}
	for _, s := range append([]Saying{a.Apart.Grown, a.Apart.Copied}, a.Apart.Twice...) {
		each("grown or imitated", s)
	}
}

// recipe is a figure of what treating or growing a stone takes: a temperature, a pressure or
// so much of something in a mixture. lasting is how long it takes; since is a year or an age,
// which is no such time.
var (
	recipe  = regexp.MustCompile(`(?i)\d\s*(?:°|℃|℉|K\b|degrees\b|[MGk]?Pa\b|k?bars?\b|atm\b|atmospheres\b|psi\b|tons?\b|tonnes?\b|%|per ?cent\b|mol\b|ppm\b|parts\b|grams?\b|m?g\b|ml\b)`)
	lasting = regexp.MustCompile(`(?i)(?:\d|\b(?:an?|one|two|three|four|five|six|several|few|some|many))\s+(?:seconds?|minutes?|hours?|days?|weeks?|months?|years?)\b(?:\s+(?:old|ago|after|later)\b)?`)
	since   = regexp.MustCompile(`(?i)(?:old|ago|after|later)$`)
)

// Recipe is the first figure in some words of what treating or growing a stone takes; empty
// where there is none (FR-104).
func Recipe(words string) string {
	if found := recipe.FindString(words); found != "" {
		return found
	}
	for _, found := range lasting.FindAllString(words, -1) {
		if !since.MatchString(found) {
			return found
		}
	}
	return ""
}
