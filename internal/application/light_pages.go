package application

import (
	"fmt"
	"math"
	"slices"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/hues"

	"inkgem/internal/domain/optics"
)

// RayPage is one ray meeting the surface of a stone (FR-040). Held is false where the
// stone's record does not reach the wavelength: nothing of the ray is then known.
type RayPage struct {
	Stone, Title string
	Into, Held   bool
	Angle, Wave  Stepper
	Meeting      optics.Meeting
	Arriving     optics.Degrees
	// Arrives and Leaves are the two angles on the drawing; Goes and Thrown the shares.
	Arrives, Leaves string
	Goes, Thrown    string
	Rows            []atlas.Row
	Words, Whose    string
}

// TheLight is that page, the one the subject opens on.
func (d *Desk) TheLight() RayPage {
	at := d.page.Light
	l := d.lit(at.Stone)
	page := RayPage{
		Stone: l.name, Title: "Light leaving " + l.within, Into: at.Into, Arriving: at.Angle, Arrives: shortDegrees(at.Angle),
		Angle: Stepper{Label: "Angle inside", Value: fmt.Sprintf("%.1f°", float64(at.Angle)), Less: at.Angle > optics.Upright, More: at.Angle < mostAngle},
		Wave:  waveStepper(at.Wave), Whose: l.followed(),
	}
	other, goes := "Angle outside", " goes out"
	if at.Into {
		page.Title, page.Angle.Label, other, goes = "Light going into "+l.within, "Angle outside", "Angle inside", " goes in"
	}
	index, held := l.record.Index(at.Wave)
	if page.Held = held; !held {
		page.Rows = []atlas.Row{{Label: "Index of the stone", Note: "at " + inNanometres(at.Wave), Value: NotMeasured, Short: NotMeasured}, atlas.Plain(other, atlas.NotKnown), atlas.Plain("Thrown back", atlas.NotKnown)}
		page.Words = l.reaches()
		return page
	}
	from, to := index, optics.Air
	if at.Into {
		from, to = to, from
	}
	m := optics.Meet(from, to, at.Angle)
	page.Meeting, page.Goes, page.Thrown = m, wholly(m.On.Unpolarised)+goes, wholly(m.Thrown.Unpolarised)+" thrown back"
	page.Leaves = shortDegrees(m.Angle)
	outside := inDegrees(m.Angle)
	if m.Past {
		page.Goes, page.Leaves, outside = "no light goes out", "", "none"
	}
	row := func(label, note, value string) {
		page.Rows = append(page.Rows, atlas.Row{Label: label, Note: note, Value: value, Short: value})
	}
	row("Index of the stone", "at "+inNanometres(at.Wave), fourPlaces(index))
	row(other, "", outside)
	row("Thrown back", "light not polarised", inHundredths(m.Thrown.Unpolarised))
	all := "One polarisation all goes in"
	critical, stops := optics.Critical(from, to)
	if stops {
		row("No light leaves past", "critical angle", inDegrees(critical))
		all = "One polarisation all leaves"
	}
	row(all, "Brewster's angle", inDegrees(optics.Brewster(from, to)))
	page.Words = l.said(m, critical, stops)
	return page
}

// diamondLike is the stone whose words are those of the approved drawing.
const diamondLike = "diamond"

// said tells what the figures of a ray mean (FR-041).
func (l lit) said(m optics.Meeting, critical optics.Degrees, stops bool) string {
	most := shortDegrees(critical)
	switch {
	case !stops:
		return "Light slows down as it goes into a stone, so it bends towards the upright; a greater index bends it more. Some of it goes in at every angle."
	case m.Past:
		return "At this angle no light leaves the stone: all of it is thrown back. It can leave only where it meets the surface at less than " + most + "."
	case l.record.Key == diamondLike:
		return "Diamond bends light so strongly that a ray meeting its surface at more than " + most + " cannot get out at all. That is why a cut diamond sends so much light back to the eye."
	}
	return "A ray that meets this surface at more than " + most + " cannot get out at all. The greater the index, the smaller that angle and the more light stays inside."
}

// reaches tells how far the record goes (FR-044).
func (l lit) reaches() string {
	return "The index of this stone was measured from " + l.record.Low.Shift(toNanometres).String() + " nm to " + l.record.High.Shift(toNanometres).String() + " nm. Nothing is drawn past the ends."
}

// Curve is a line in parts of its drawing: across from the left, up from the foot.
type Curve [][2]float64

// ThrownPage is how much a surface throws back at each angle, going in and coming out
// (FR-042). Held is as on RayPage.
type ThrownPage struct {
	Title, In    string // In is the stone with its light
	Held         bool
	Graphs       [2]ThrownGraph
	Words, Whose string
}

// ThrownGraph is one way through the surface. Each polarisation has a line; Past is how
// far across no light gets through any more, 0 where it always does.
type ThrownGraph struct {
	Name                        string
	Across, InPage, Unpolarised Curve
	Past                        float64
	PastSays                    string
}

// curvePoints is how many pieces a line of shares has.
const curvePoints = 300

// TheThrownBack is that page.
func (d *Desk) TheThrownBack() ThrownPage {
	at := d.page.Light
	l := d.lit(at.Stone)
	page := ThrownPage{Title: "How much " + l.within + "'s surface throws back", In: l.name + " in air, " + inNanometres(at.Wave), Whose: l.followed()}
	page.Graphs[0].Name, page.Graphs[1].Name = "Light going in", "Light coming out"
	index, held := l.record.Index(at.Wave)
	if page.Held = held; !held {
		page.Words = l.reaches()
		return page
	}
	page.Graphs[0].throws(optics.Air, index)
	page.Graphs[1].throws(index, optics.Air)
	page.Words = "Straight on, " + wholly(optics.Meet(optics.Air, index, optics.Upright).Thrown.Unpolarised) + " is thrown back, going in or coming out."
	return page
}

// throws draws the shares thrown back between two indices.
func (g *ThrownGraph) throws(from, to float64) {
	until := optics.Flat
	critical, stops := optics.Critical(from, to)
	if stops {
		until = critical
		g.Past, g.PastSays = float64(critical/optics.Flat), "past "+shortDegrees(critical)
	}
	for i := range curvePoints + 1 {
		left := 1 - float64(i)/curvePoints // the lines are steepest at their end, where the points are nearest
		angle := until * optics.Degrees(1-left*left)
		thrown := optics.Shares{Across: 1, InPage: 1, Unpolarised: 1}
		if i < curvePoints {
			thrown = optics.Meet(from, to, angle).Thrown
		}
		x := float64(angle / optics.Flat)
		g.Across = append(g.Across, [2]float64{x, thrown.Across})
		g.InPage = append(g.InPage, [2]float64{x, thrown.InPage})
		g.Unpolarised = append(g.Unpolarised, [2]float64{x, thrown.Unpolarised})
	}
	if stops {
		g.Unpolarised = append(g.Unpolarised, [2]float64{1, 1})
	}
}

// ColourPage is the index of some stones against the wavelength (FR-043). Bands are the
// colours over it, At where the wavelength chosen is and Ticks the wavelengths named.
type ColourPage struct {
	Title, At string
	Wave      Stepper
	Across    float64
	Bands     []ColourBand
	Ticks     []string
	Stones    []ColourGraph
	Words     string
}

// ColourBand is a colour between two places across.
type ColourBand struct {
	Hue      hues.Hue
	From, To float64
}

// ColourGraph is one stone's line. Whose names what was measured; From
// is where the record starts, 0 where it reaches the whole way (FR-044).
type ColourGraph struct {
	Name, Titled  string
	Whose         string
	Ticks         []string
	Line          Curve
	From          float64
	Held          bool
	Up            float64 // the index at the wavelength chosen
	Index, Spread string
}

// upTicks is how many steps a scale of the index has and scales what each may be: all the
// graphs have the least that holds every line, so that their steepness can be compared.
const upTicks = 4

var scales = []float64{0.02, 0.05, 0.1, 0.2}

// eachTick is from one wavelength named to the next.
const eachTick optics.Nanometres = 50

func along(at optics.Nanometres) float64 { return float64((at - shortest) / (longest - shortest)) }

// TheByColour is that page.
func (d *Desk) TheByColour() ColourPage {
	at := d.page.Light
	page := ColourPage{
		Title: "Each colour bends by its own amount", At: inNanometres(at.Wave), Wave: waveStepper(at.Wave), Across: along(at.Wave),
		Words: "The spread is the index at 430.8 nm less that at 686.7 nm. Jewellers call it fire. The scales are alike, so the steepest line has the most.",
	}
	for _, b := range hues.Bands() {
		from, to := max(shortest, optics.Nanometres(b.From)), min(longest, optics.Nanometres(b.To))
		page.Bands = append(page.Bands, ColourBand{Hue: b.Hue, From: along(from), To: along(to)})
	}
	for w := shortest; w <= longest; w += eachTick {
		page.Ticks = append(page.Ticks, bare(float64(w)))
	}
	of := d.beside()
	step := scales[slices.IndexFunc(scales, func(step float64) bool {
		return !slices.ContainsFunc(of, func(l lit) bool { return !l.fits(step) })
	})]
	for _, l := range of {
		page.Stones = append(page.Stones, l.byColour(at.Wave, step))
	}
	return page
}

// ends are the least index of the record among the wavelengths drawn and the greatest,
// which stand at the long and the short end.
func (l lit) ends() (least, most float64) {
	low, high := l.record.Range()
	most, _ = l.record.Index(max(low, shortest))
	least, _ = l.record.Index(min(high, longest))
	return least, most
}

// foot is where a scale in such steps starts, its middle about that of the line.
func (l lit) foot(step float64) float64 {
	const middle = 0.5
	least, most := l.ends()
	return math.Ceil(((least+most)*middle-upTicks*step*middle)/step) * step
}

func (l lit) fits(step float64) bool {
	least, most := l.ends()
	foot := l.foot(step)
	return least >= foot && most <= foot+upTicks*step
}

// byColour is the graph of one stone.
func (l lit) byColour(at optics.Nanometres, step float64) ColourGraph {
	g := ColourGraph{Name: l.name, Titled: l.name, Index: NotMeasured, Spread: atlas.NotKnown, Whose: l.measuredOn()}
	if ray := l.ray(); ray != "" {
		g.Titled += ", " + ray
	}
	foot := l.foot(step)
	for i := range upTicks + 1 {
		g.Ticks = append(g.Ticks, fmt.Sprintf("%.2f", foot+float64(i)*step))
	}
	up := func(index float64) float64 { return (index - foot) / (upTicks * step) }
	low, high := l.record.Range()
	low, high = max(low, shortest), min(high, longest)
	g.From = along(low)
	const pieces = 100
	for i := range pieces + 1 {
		w := low + (high-low)*optics.Nanometres(i)/pieces
		if index, ok := l.record.Index(w); ok {
			g.Line = append(g.Line, [2]float64{along(w), up(index)})
		}
	}
	if index, ok := l.record.Index(at); ok {
		g.Held, g.Up, g.Index = true, up(index), fourPlaces(index)
	}
	if spread, ok := l.record.Spread(); ok {
		g.Spread = fourPlaces(spread)
	}
	return g
}
