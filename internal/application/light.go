package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"

	"inkgem/internal/domain/optics"
)

// LightView is which of the pages of light shows. What is kept has its number, so a new
// one goes at the end.
type LightView int

const (
	OneRay LightView = iota
	ThrownBack
	ByColour
	LightStones  // the one a ray is followed in
	ColourStones // those side by side by colour
	TwoRays      // one ray becomes two (FR-091)
	SeenDouble   // what lies behind such a stone (FR-111)
	Polarisers   // such a stone between two of them (FR-112)
	TwoStones    // the stones that split a ray
	lightViews
)

// mostSideBySide is how many stones stand side by side by colour (FR-043).
const mostSideBySide = 3

// LightAt is where the reader is among what a stone does to light. What is kept has the names of its
// fields, so a new one is added and none is renamed.
type LightAt struct {
	View LightView
	// From is the page that the list of stones goes back to.
	From  LightView
	Stone string
	Into  bool // the light goes into the stone
	Angle optics.Degrees
	Wave  optics.Nanometres
	// Beside are the stones by colour, the first chosen first; an empty one is none.
	Beside [mostSideBySide]string
	Two    TwoAt
}

// The angles the arrows go through. One along the surface never meets it.
const (
	eachAngle optics.Degrees = 1
	mostAngle optics.Degrees = 89
)

// lightOpens is each page as it first shows, that of the approved drawings.
var lightOpens = LightAt{Stone: opensOn, Angle: 20, Wave: optics.Sodium, Beside: [mostSideBySide]string{opensOn, "sapphire-colourless", "quartz"}}

// LightTile is what the subject's tile shows.
type LightTile struct{}

func (d *Desk) lightTile() LightTile { return LightTile{} }

// lightTopic is the desk as this subject uses it.
type lightTopic struct{ subject }

func (t lightTopic) Basis() string {
	switch t.page.Light.View {
	case ByColour, ColourStones:
		return measured
	case TwoStones:
		return quoted
	}
	return workedOut
}

func (t lightTopic) Credits() string {
	switch at := t.page.Light; at.View {
	case ByColour, ColourStones:
		return credit("", t.beside()...)
	case TwoRays, SeenDouble, Polarisers, TwoStones:
		return t.creditTwo()
	}
	return credit("", t.lit(t.page.Light.Stone))
}

// Mend puts back what a later or an earlier version cannot show.
func (t lightTopic) Mend(p *Page) {
	at := &p.Light
	if !slices.Contains(waves, at.Wave) { // nothing has been set yet
		at.Angle, at.Wave = lightOpens.Angle, lightOpens.Wave
	}
	if at.View < 0 || at.View >= lightViews {
		at.View = OneRay
	}
	if at.From < 0 || at.From > ThrownBack {
		at.From = OneRay
	}
	if !t.isLit(at.Stone) {
		at.Stone = lightOpens.Stone
	}
	at.Angle = max(optics.Upright, min(at.Angle, mostAngle))
	at.Two = t.mendedTwo(at.Two)
	if at.View == SeenDouble && !t.oneAxis(at.Two.Stone) {
		at.View = TwoRays
	}
	var kept []string
	for _, key := range at.Beside {
		if t.isLit(key) && !slices.Contains(kept, key) {
			kept = append(kept, key)
		}
	}
	at.Beside = [mostSideBySide]string{}
	if copy(at.Beside[:], kept) == 0 {
		at.Beside = lightOpens.Beside
	}
}

func (t lightTopic) Enter() { t.page.Light.View = OneRay }

func (t lightTopic) Lead() {
	switch at := &t.page.Light; at.View {
	case OneRay, ThrownBack:
		at.From, at.View = at.View, LightStones
	case ByColour:
		at.View = ColourStones
	case TwoRays, SeenDouble, Polarisers:
		t.SeeLight(TwoStones)
	}
}

func (t lightTopic) Called() string {
	switch at := t.page.Light; at.View {
	case OneRay:
		return "One ray: " + t.lit(at.Stone).name
	case ThrownBack:
		return "Thrown back: " + t.lit(at.Stone).name
	case ByColour:
		said := "By colour: "
		for i, l := range t.beside() {
			if i > 0 {
				said += ", "
			}
			said += l.name
		}
		return said
	case TwoRays:
		return "Two rays: " + t.twoName()
	case SeenDouble:
		return "Seen double: " + t.twoName()
	case Polarisers:
		return "Between two polarisers: " + t.twoName()
	}
	return chooseAStone
}

// Matter is the stone; the pages of several and the lists are about no one of them.
func (t lightTopic) Matter() (atlas.Thing, bool) {
	switch at := t.page.Light; at.View {
	case OneRay, ThrownBack:
		return t.lit(at.Stone).onStone(), true
	case TwoRays, SeenDouble, Polarisers:
		return atlas.Thing{Key: twoNotes + at.Two.Stone, Name: t.twoName(), Sort: "Two rays"}, true
	}
	return atlas.Thing{}, false
}

// Keyed is the page of a ray in the stone of a notebook.
func (t lightTopic) Keyed(key string) (p Page, ok bool) {
	if two, is := strings.CutPrefix(key, twoNotes); is && t.splits(two) {
		p = Page{Subject: Light, Light: t.page.Light}
		p.Light.View, p.Light.Two.Stone = TwoRays, two
		return p, true
	}
	stone, ok := t.ofStone(key)
	if ok {
		p = Page{Subject: Light, Light: t.page.Light}
		p.Light.View, p.Light.Stone = OneRay, stone
	}
	return p, ok
}

// Entries are the pages of the two rays, which no stone's name leads to.
func (t lightTopic) Entries() (all []atlas.Findable[Page]) {
	for _, e := range []struct {
		name string
		view LightView
	}{{oneBecomesTwo, TwoRays}, {seenDouble, SeenDouble}, {betweenTwo, Polarisers}} {
		p := Page{Subject: Light, Light: t.page.Light}
		p.Light.View, p.Light.Two = e.view, twoOpens
		all = append(all, atlas.Findable[Page]{Name: e.name, Under: Light.String(), Page: p})
	}
	return all
}

func (t lightTopic) Behind() (heading string, words []string) {
	if t.page.Light.View >= TwoRays {
		return Light.String(), t.behindTwo()
	}
	return Light.String(), append(t.behindTheIndex(),
		"The angles follow from the index by Snell's law and the shares thrown back by Fresnel's equations, for a flat clean surface between the stone and air whose own index counts as 1. What a stone soaks up is left out.",
		"The spread of the colours is the index at 430.8 nm less that at 686.7 nm, the lines G and B in the light of the Sun. The colours over the drawings change where Wikipedia's table of spectral colours has it (CC BY-SA 4.0).")
}

// beside are the stones side by side by colour.
func (d *Desk) beside() (out []lit) {
	for _, key := range d.page.Light.Beside {
		if key != "" {
			out = append(out, d.lit(key))
		}
	}
	return out
}

// SeeLight goes to one of the pages of light.
// SeeLight goes to one of the pages. What is seen double needs a stone of one axis, so with
// another it goes to the list of them.
func (d *Desk) SeeLight(v LightView) {
	at := &d.page.Light
	if v == SeenDouble && !d.oneAxis(at.Two.Stone) {
		at.View, v = SeenDouble, TwoStones
	}
	if v == TwoStones && at.View >= TwoRays && at.View < TwoStones {
		at.Two.From = at.View
	}
	d.page.Subject, at.View = Light, v
}

// LightIn goes to a ray in a stone, for the pages of that stone; false where no index of
// it was measured over the colours.
func (d *Desk) LightIn(stone string) bool {
	if !d.isLit(stone) {
		return false
	}
	d.page.Light.Stone = stone
	d.SeeLight(OneRay)
	return true
}

// SendLight sets which way the ray goes; ResetLight puts back all but the stone.
func (d *Desk) SendLight(into bool) { d.page.Light.Into = into }

func (d *Desk) ResetLight() {
	at := &d.page.Light
	at.Into, at.Angle, at.Wave = lightOpens.Into, lightOpens.Angle, lightOpens.Wave
}

// TurnLight changes the angle by so many steps; ShiftLight the wavelength.
func (d *Desk) TurnLight(steps int) {
	at := &d.page.Light
	at.Angle = max(optics.Upright, min(at.Angle+optics.Degrees(steps)*eachAngle, mostAngle))
}

func (d *Desk) ShiftLight(steps int) { d.page.Light.Wave = waved(d.page.Light.Wave, steps) }

// PickLight chooses the stone at a place of the list showing. By colour it takes one that
// is there away, though never the last; where all the places are taken the stone chosen
// first gives way.
func (d *Desk) PickLight(i int) {
	key, at := d.Optics.Stones[i].Key, &d.page.Light
	if at.View != ColourStones {
		at.Stone, at.View = key, at.From
		return
	}
	var kept []string
	for _, l := range d.beside() {
		kept = append(kept, l.key)
	}
	switch place := slices.Index(kept, key); {
	case place < 0 && len(kept) == mostSideBySide:
		kept = append(kept[1:], key)
	case place < 0:
		kept = append(kept, key)
	case len(kept) > 1:
		kept = slices.Delete(kept, place, place+1)
	}
	at.Beside = [mostSideBySide]string{}
	copy(at.Beside[:], kept)
}

// CutLight goes to a cut stone of what the ray goes through, in the same light.
func (d *Desk) CutLight() {
	d.page.Cut.Stone, d.page.Cut.Wave = d.page.Light.Stone, d.page.Light.Wave
	d.page.Subject, d.page.Cut.View = Cut, WholeCut
}

// TheLightStones is the list of stones, for whichever page of light it was opened from.
func (d *Desk) TheLightStones() Stones {
	at := d.page.Light
	if at.View == ColourStones {
		return d.stones("Choose stones", "Up to three side by side; a fourth takes the place of the first chosen.", at.Beside[:]...)
	}
	return d.stones(chooseAStone, thoseHeld, at.Stone)
}
