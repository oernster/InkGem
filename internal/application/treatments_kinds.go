package application

import (
	"slices"
	"strings"

	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/treatments"
)

// TreatmentPictures starts the key of a photograph of this subject's own, LightPictures that
// of one of light in a stone; no stone's starts so.
const (
	TreatmentPictures = "treatments/"
	LightPictures     = "photos/"
)

// The photographs of light in a stone by their keys.
const (
	CalcitePicture = "calcite-double"
	IolitePicture  = "iolite-turned"
)

// shotOf is a photograph of the subject's own by its key.
func shotOf(key string) Likeness { return Likeness{Key: TreatmentPictures + key, Photographed: true} }

// TreatmentsTile is what the subject's tile shows: the photograph of a dyed stone.
type TreatmentsTile struct{ Of Likeness }

func (d *Desk) treatmentsTile() TreatmentsTile { return TreatmentsTile{shotOf(openingShots[0])} }

// openingShots stand for the four parts of the subject on its opening page, the first on its
// tile too.
var openingShots = [4]string{"treat-agate", "grown-flame", "imit-goldstone", "spinel-multiphase"}

// HappenedPart is one of the four parts of the subject on the page it opens on.
type HappenedPart struct {
	Likeness
	Name, Line, Count string
}

// HappenedPage is that page.
type HappenedPage struct {
	Words string
	Parts [4]HappenedPart
}

// WhatHappenedPage is that page with how many there are of each.
func (d *Desk) WhatHappenedPage() HappenedPage {
	treated, grown, photographs := 0, 0, 0
	for _, s := range d.told() {
		of := d.Treated.Of(s.ID)
		if len(of.Treatments) > 0 && s.Gem {
			treated++
		}
		if of.Grown() {
			grown++
		}
	}
	for _, k := range d.Treated.Inclusions {
		photographs += len(k.Pictures)
	}
	stones := func(n int) string { return ", " + howMany(n, "stone", "stones") }
	part := func(i int, name, line, count string) HappenedPart {
		return HappenedPart{shotOf(openingShots[i]), name, line, count}
	}
	return HappenedPage{
		Words: "People often change a stone. Some stones are grown in a laboratory; others only look the part. Nature leaves its own marks inside.",
		Parts: [4]HappenedPart{
			part(0, "Treatments", "Heat, dye, oil, glass, radiation and more", howMany(len(d.Treated.Treatments), "treatment", "treatments")+stones(treated)),
			part(1, "Grown stones", "The same material, made by people", howMany(len(d.Treated.Ways), "way", "ways")+stones(grown)),
			part(2, "Imitations", "Another material that looks like it", howMany(len(d.Treated.Pairs), "pair", "pairs")+stones(len(d.Treated.Imitated()))),
			part(3, "Inclusions", "What lies inside a stone", howMany(len(d.Treated.Inclusions), "kind", "kinds")+", "+howMany(photographs, "photograph", "photographs")),
		},
	}
}

// KindCard is a treatment, a way or an inclusion in a list. Drawn is the way of growing that a
// drawing shows; Of names the stone that is shown where there is no photograph of the thing.
// At is its place in the list.
type KindCard struct {
	Likeness
	Name, Line, Count string
	Drawn, Of         string
	Words             []string
	At                int
}

// card is a kind with its own photograph, else with the stone that stands for it.
func (d *Desk) card(k *treatments.Kind, at int) KindCard {
	c := KindCard{Name: k.Name, Line: k.Line, Count: howMany(len(k.Stones), "stone", "stones"), At: at}
	switch {
	case k.Stands != "":
		s := d.Stones.Stone(k.Stands)
		c.Likeness, c.Of = d.gemstoneShown(s), s.Name
	case len(k.Pictures) > 0:
		c.Likeness = shotOf(k.Pictures[0])
	default:
		s := d.Stones.Stone(k.Stones[0].ID)
		c.Likeness, c.Of = d.gemstoneShown(s), s.Name
	}
	return c
}

// TheTreatments are all of them.
func (d *Desk) TheTreatments() (out []KindCard) {
	for i := range d.Treated.Treatments {
		out = append(out, d.card(&d.Treated.Treatments[i], i))
	}
	return out
}

// WaysPage is every way of growing a stone with the stones never grown (FR-105).
type WaysPage struct {
	Ways  []KindCard
	Never []GemstoneTile
	Words string
}

// TheWays is that page.
func (d *Desk) TheWays() (page WaysPage) {
	for i := range d.Treated.Ways {
		k := &d.Treated.Ways[i]
		c := d.card(k, i)
		c.Drawn = k.ID
		page.Ways = append(page.Ways, c)
	}
	page.Never, page.Words = d.stonesOf(d.Treated.Never), "So the articles say of these two."
	return page
}

// stonesOf are buttons to what is told of some stones.
func (d *Desk) stonesOf(of []treatments.Stone) (out []GemstoneTile) {
	for _, s := range of {
		out = append(out, d.gemstoneTile(d.Stones.Stone(s.ID)))
	}
	return out
}

// photographedFirst is the inclusion of which the list with photographs has no room; it opens
// the one of those without.
const photographedFirst = "bubble"

// TheInclusions are the kinds on the list showing (FR-107): those with photographs of their
// own, then those of which none may be passed on, each with what is said of it.
func (d *Desk) TheInclusions() (out []KindCard) {
	more := d.page.Treatments.View == MoreInclusions
	for i := range d.Treated.Inclusions {
		k := &d.Treated.Inclusions[i]
		if (len(k.Pictures) == 0 || k.ID == photographedFirst) != more {
			continue
		}
		c := d.card(k, i)
		if c.Words = texts(k.Parts[0].Sentences); len(k.Pictures) > 0 {
			c.Count = howMany(len(k.Pictures), "photograph", "photographs")
		}
		out = append(out, c)
	}
	return out
}

func texts(of []treatments.Saying) (out []string) {
	for _, s := range of {
		out = append(out, s.Text)
	}
	return out
}

// Shot is a photograph with what stands under it (FR-003). At is its place among those of
// its kind.
type Shot struct {
	Likeness
	Words, Credit string
	At            int
}

func (d *Desk) shot(key string, at int) Shot {
	p := d.Treated.Pictures.Of(key)
	return Shot{shotOf(key), p.Words, p.Credit(), at}
}

// WordsPart is some sentences under a heading.
type WordsPart struct {
	Title string
	Words []string
}

// KindPage is one treatment, way or inclusion (FR-082, FR-105, FR-107). Shots are its
// photographs from the one put first round to the one before it.
type KindPage struct {
	Name, Said string
	Drawn      string
	Shots      []Shot
	Stones     []GemstoneTile
	Parts      []WordsPart
	// Shown is the stone in the place of a photograph where there is none.
	Shown Likeness
	Of    string
}

// notSaid stands under a heading of which no source tells anything.
const notSaid = "Not known: no source that InkGem may quote says so."

// TheKind is the page of the one showing.
func (d *Desk) TheKind() KindPage {
	k := d.kind()
	page := KindPage{Name: k.Name, Stones: d.stonesOf(k.Stones)}
	many := howMany(len(k.Stones), "stone", "stones")
	switch d.page.Treatments.View {
	case OneWay:
		page.Said, page.Drawn = "Grown so: "+many, k.ID
	default:
		page.Said = "Said of " + many
	}
	for i := range k.Pictures {
		at := round(d.page.Treatments.Picture+i, len(k.Pictures))
		page.Shots = append(page.Shots, d.shot(k.Pictures[at], at))
	}
	if len(k.Pictures) == 0 {
		c := d.card(k, 0)
		page.Shown, page.Of = c.Likeness, c.Of
	}
	for _, p := range k.Parts {
		words := texts(p.Sentences)
		if len(words) == 0 {
			words = []string{notSaid}
		}
		page.Parts = append(page.Parts, WordsPart{p.Title, words})
	}
	return page
}

// byName orders stones as a list of them does.
func byName(a, b *gems.Stone) int { return strings.Compare(a.Name, b.Name) }

// StonesList is a list of stones, each a button; Chosen is the place of the one last looked at.
// Kind names what all of them are of; empty for the lists of the whole subject.
type StonesList struct {
	Of     []GemstoneTile
	Chosen int
	Kind   string
}

// TheStonesList are the stones that something is told of, those that something stands in for
// or those of the kind showing.
func (d *Desk) TheStonesList() (page StonesList) {
	at := d.page.Treatments
	all, last := d.told(), at.Stone
	if at.View == ImitatedStones {
		all, last = d.imitated(), at.Imitated
		slices.SortStableFunc(all, byName)
	}
	if k := d.kind(); k != nil {
		return StonesList{Of: d.stonesOf(k.Stones), Kind: k.Name}
	}
	for i, s := range all {
		if page.Of = append(page.Of, d.gemstoneTile(s)); s.ID == last {
			page.Chosen = i
		}
	}
	return page
}
