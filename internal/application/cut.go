package application

import (
	"fmt"
	"slices"

	"remarkablepro-common/application/atlas"

	"inkgem/internal/domain/cut"
	"inkgem/internal/domain/optics"
)

// CutView is which of the pages of the cut stones shows. What is kept has its number, so a
// new one goes at the end.
type CutView int

const (
	WholeCut CutView = iota
	EachColour
	CutStones
	cutViews
)

// CutAt is where the reader is among the cut stones. What is kept has the names of its
// fields, so a new one is added and none is renamed.
type CutAt struct {
	View CutView
	// From is the page that the list of stones goes back to.
	From  CutView
	Stone string
	// Settings are in the order of the domain's, to which a new one is added at the end.
	Settings cut.Settings
	Wave     optics.Nanometres
}

// CutTile is what the subject's tile shows.
type CutTile struct{}

func (d *Desk) cutTile() CutTile { return CutTile{} }

// cutTopic is the desk as this subject uses it.
type cutTopic struct{ subject }

func (t cutTopic) Basis() string { return workedOut }

func (t cutTopic) Credits() string {
	return credit(" A flat slice, not a real stone.", t.lit(t.page.Cut.Stone))
}

// Mend puts back what a later or an earlier version cannot show.
func (t cutTopic) Mend(p *Page) {
	at := &p.Cut
	if !at.Settings.Valid() {
		at.Settings = cut.Usual()
	}
	if !slices.Contains(waves, at.Wave) {
		at.Wave = optics.Sodium
	}
	if at.View < 0 || at.View >= cutViews {
		at.View = WholeCut
	}
	if at.From < 0 || at.From > EachColour {
		at.From = WholeCut
	}
	if !t.isLit(at.Stone) {
		at.Stone = opensOn
	}
}

func (t cutTopic) Enter() { t.page.Cut.View = WholeCut }

func (t cutTopic) Lead() {
	if at := &t.page.Cut; at.View != CutStones {
		at.From, at.View = at.View, CutStones
	}
}

func (t cutTopic) Called() string {
	name := t.lit(t.page.Cut.Stone).name
	switch t.page.Cut.View {
	case WholeCut:
		return "Cut: " + name
	case EachColour:
		return "Each colour: " + name
	}
	return chooseAStone
}

// Matter is the stone, whose notebook is that of the pages of light.
func (t cutTopic) Matter() (atlas.Thing, bool) {
	if t.page.Cut.View == CutStones {
		return atlas.Thing{}, false
	}
	return t.lit(t.page.Cut.Stone).onStone(), true
}

func (t cutTopic) Behind() (heading string, words []string) {
	return Cut.String(), append([]string{
		fmt.Sprintf("A stone is drawn as a flat slice, which explains the angles; it is not a real round brilliant and its shares are no grade. %s rays spread evenly over it are followed through it: at each surface Snell's law gives the angles and Fresnel's equations the share thrown back.", atlas.Count(cut.Rays)),
		"The light is not polarised at any surface it meets. A ray is followed until one part in ten thousand of it is left. What a stone soaks up is left out; around it is air, whose own index counts as 1.",
	}, t.behindTheIndex()...)
}

// SeeCut goes to one of the pages of the cut stones.
func (d *Desk) SeeCut(v CutView) { d.page.Subject, d.page.Cut.View = Cut, v }

// RayOfCut goes to one ray in the stone that is cut, in the same light.
func (d *Desk) RayOfCut() {
	d.page.Light.Stone, d.page.Light.Wave = d.page.Cut.Stone, d.page.Cut.Wave
	d.SeeLight(OneRay)
}

// PickCut chooses the stone at a place of the list; ResetCut puts back all but the stone.
func (d *Desk) PickCut(i int) {
	at := &d.page.Cut
	at.Stone, at.View = d.Optics.Stones[i].Key, at.From
}

func (d *Desk) ResetCut() {
	d.page.Cut.Settings, d.page.Cut.Wave = cut.Usual(), optics.Sodium
}

// TheCutStones is the list of stones.
func (d *Desk) TheCutStones() Stones { return d.stones(chooseAStone, thoseHeld, d.page.Cut.Stone) }

// CutStepper is one of the page's steppers. At is what it changes: a setting, else the light.
type CutStepper struct {
	Stepper
	At int
}

// inLight stands for the wavelength among what the steppers change.
const inLight = int(cut.Kinds)

// MoveCut changes a setting of the slice or its light by so many steps.
func (d *Desk) MoveCut(what, steps int) {
	at := &d.page.Cut
	if what == inLight {
		at.Wave = waved(at.Wave, steps)
		return
	}
	at.Settings, _ = at.Settings.Moved(cut.Setting(what), steps)
}

// cutWords names the settings, each with what is said after its figure.
var cutWords = [cut.Kinds]struct{ label, after string }{
	cut.Crown: {"Crown", "°"}, cut.Pavilion: {"Pavilion", "°"}, cut.Table: {"Table", "%"}, cut.Girdle: {"Girdle", "% thick"}, cut.Tilt: {"Tilt of the light", "°"},
}

// CutPage is a slice with the paths of a few rays (FR-050). Colours says that they are one
// ray in three colours. Paths are empty where the stone's record does not reach the light.
type CutPage struct {
	Title    string
	Colours  bool
	Steppers []CutStepper
	Outline  []cut.Point
	Paths    []CutPath
	Heading  string
	Rows     []atlas.Row
	Words    string
}

// CutPath is one ray: Which is its place among those there may be, Name what it is called
// among the colours.
type CutPath struct {
	Which  int
	Name   string
	Pieces []cut.Piece
}

// notABrilliant says what a slice is not (FR-053).
const notABrilliant = "A slice through a stone explains the angles; it is not a real round brilliant, whose facets send light out of the page. It is no grade of any stone."

// TheCut is the page the subject opens on; with Each colour it is one ray in three.
func (d *Desk) TheCut() CutPage {
	at := d.page.Cut
	l := d.lit(at.Stone)
	outline := at.Settings.Outline()
	page := CutPage{Title: upper(l.within) + " lit from above", Colours: at.View == EachColour, Outline: outline[:], Words: notABrilliant + " " + l.followed()}
	for _, of := range []cut.Setting{cut.Crown, cut.Pavilion, cut.Table, cut.Girdle, cut.Tilt} {
		if of == cut.Tilt && !page.Colours { // the light's own stands before it
			page.Steppers = append(page.Steppers, CutStepper{waveStepper(at.Wave), inLight})
		}
		_, less := at.Settings.Moved(of, -1)
		_, more := at.Settings.Moved(of, 1)
		page.Steppers = append(page.Steppers, CutStepper{Stepper{cutWords[of].label, bare(at.Settings[of]) + cutWords[of].after, less, more}, int(of)})
	}
	if page.Colours {
		page.inColours(at.Settings.Colours(l.record, cut.Shown()[0]))
		return page
	}
	page.Heading = "Where " + atlas.Count(cut.Rays) + " rays end up, by power"
	index, held := l.record.Index(at.Wave)
	if !held {
		page.Rows = []atlas.Row{atlas.Plain("The index at "+inNanometres(at.Wave), NotMeasured)}
		return page
	}
	for i, across := range cut.Shown() {
		page.Paths = append(page.Paths, CutPath{Which: i, Pieces: at.Settings.Path(index, across).Pieces})
	}
	all := at.Settings.Account(index)
	shares := [...]string{inHundredths(all.Top), inHundredths(all.Near), inHundredths(all.Below), inHundredths(all.Thrown), inHundredths(all.Left)}
	for i, label := range []string{"Back out of the top", "of it, within " + bare(float64(cut.Near)) + "° of straight up", "Lost through the bottom and sides", "Thrown back before going in", "Not followed to its end"} {
		page.Rows = append(page.Rows, atlas.Plain(label, shares[i]))
	}
	return page
}

// theColours names the light a ray is shown in, in the order of the domain's (FR-054).
var theColours = [...]string{"Red", "Green", "Violet"}

// inColours is the page with one ray in each colour, drawn as far as where the colours are
// told apart by the angle they leave at.
func (p *CutPage) inColours(fan cut.Fan) {
	p.Heading = "One ray: its angle from straight up"
	for i, c := range fan.Of {
		row := atlas.Row{Label: theColours[i], Note: inNanometres(c.At), Value: NotMeasured}
		if c.Held {
			row.Note += ", index " + fourPlaces(c.Index)
			row.Value = "they part inside"
			if fan.Meeting > 0 {
				row.Value = leaning(c.Leaves)
			}
			p.Paths = append(p.Paths, CutPath{Which: i, Name: theColours[i], Pieces: upTo(c.Path.Pieces, fan.Meeting)})
		}
		row.Short = row.Value
		p.Rows = append(p.Rows, row)
	}
}

// upTo is a path as far as the light that leaves at a meeting; all of it for 0.
func upTo(path []cut.Piece, meeting int) (out []cut.Piece) {
	for _, p := range path {
		if meeting == 0 || p.Kind == cut.Arriving || p.Kind == cut.Inside && p.Meeting <= meeting || p.Kind == cut.Leaving && p.Meeting == meeting {
			out = append(out, p)
		}
	}
	return out
}

// leaning is an angle from straight up with the side it is to.
func leaning(a optics.Degrees) string {
	if a < 0 {
		return inDegrees(-a) + " to the left"
	}
	return inDegrees(a) + " to the right"
}
