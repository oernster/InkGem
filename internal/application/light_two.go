package application

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"

	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/optics"
	"inkgem/internal/domain/space"
	"inkgem/internal/domain/tworays"
)

// TwoAt is the stone that splits a ray and how it stands. What is kept has the names of its
// fields, so a new one is added and none is renamed.
type TwoAt struct {
	Stone string
	// From is the page that the list of stones goes back to.
	From LightView
	// Slant is how far from upright the light comes, Lean how far the axis does.
	Slant, Lean optics.Degrees
	// Thick is how much stone the rays go through and Seen how much lies over the letter, in mm.
	Thick, Seen int
	// Turn is how far the stone is turned between the polarisers; Plain is one that splits nothing.
	Turn  int
	Plain bool
}

// twoOpens is each of the pages as it first shows, that of the approved drawings.
var twoOpens = TwoAt{Stone: "calcite", From: TwoRays, Lean: halfway, Thick: 10, Seen: 20, Turn: 30}

const (
	halfway optics.Degrees = 45 // between along the axis and across it, near where the two part most

	eachSlant, mostSlant = 5, 40 // past it the two leave the drawing
	eachThick, mostThick = 5, 50
	eachTurn             = 10

	twoNotes      = "tworays/" // starts the key of a notebook
	oneBecomesTwo = "One ray becomes two"
	seenDouble    = "Seen double"
	betweenTwo    = "Between two polarisers"
)

// mendedTwo is a place among these pages that can be shown.
func (d *Desk) mendedTwo(at TwoAt) TwoAt {
	if !d.splits(at.Stone) {
		return twoOpens
	}
	if at.From < TwoRays || at.From >= TwoStones || at.From == SeenDouble && !d.oneAxis(at.Stone) {
		at.From = TwoRays
	}
	at.Slant = max(optics.Upright, min(at.Slant, mostSlant))
	at.Lean = max(optics.Upright, min(at.Lean, optics.Flat))
	at.Thick, at.Seen = max(eachThick, min(at.Thick, mostThick)), max(eachThick, min(at.Seen, mostThick))
	at.Turn = turned(at.Turn, 0, wholeTurn)
	return at
}

// oneAxis says that a stone has one optic axis and both its indices held.
func (d *Desk) oneAxis(key string) bool {
	_, is := d.Optics.Double(key)
	return is
}

// threeOf are the three indices of a stone with two optic axes; none of another (FR-113).
func (d *Desk) threeOf(key string) []gems.Range {
	s := d.Stones.Stone(key)
	if s == nil {
		return nil
	}
	of := s.Figures[gems.Index].Ranges
	if len(of) != 3 || of[0].Ray != gems.Least || of[1].Ray != gems.Middle || of[2].Ray != gems.Greatest {
		return nil
	}
	return of
}

func (d *Desk) splits(key string) bool { return d.oneAxis(key) || d.threeOf(key) != nil }

// doubled is the stone of one axis as the two rays meet it.
func (d *Desk) doubled(key string) tworays.Stone {
	of, _ := d.Optics.Double(key)
	o, e := d.Optics.Indices(of)
	return tworays.Stone{Ordinary: o, Extraordinary: e}
}

// oneAxisStones are those with one axis, the one that sets its rays furthest apart first.
func (d *Desk) oneAxisStones() (keys []string) {
	apart := map[string]float64{}
	for _, s := range d.Optics.Doubles {
		keys, apart[s.Key] = append(keys, s.Key), d.doubled(s.Key).Apart(halfway)
	}
	slices.SortStableFunc(keys, func(a, b string) int { return cmp.Compare(apart[b], apart[a]) })
	return keys
}

// twoStones are all that split a ray: after those with one axis come those with three indices
// by their names. On the page of what is seen double only the first are of use.
func (d *Desk) twoStones(of LightView) []string {
	keys := d.oneAxisStones()
	if of == SeenDouble {
		return keys
	}
	var three []string
	for _, s := range d.Stones.Stones {
		if d.threeOf(s.ID) != nil {
			three = append(three, s.ID)
		}
	}
	return append(keys, d.byName(three)...)
}

func (d *Desk) twoName() string { return d.Stones.Stone(d.page.Light.Two.Stone).Name }

// SplitLight goes to the two rays, in the stone of the page of one ray or in the mineral that
// is a kind of; where neither splits it, in the one last looked at.
func (d *Desk) SplitLight() {
	d.takeTwo(d.page.Light.Stone)
	d.SeeLight(TwoRays)
}

// takeTwo chooses a stone or the mineral it is of, where either splits light.
func (d *Desk) takeTwo(stone string) {
	if key := d.twoOf(stone); key != "" {
		d.page.Light.Two.Stone = key
	}
}

// twoOf is that one; empty where neither does.
func (d *Desk) twoOf(stone string) string {
	keys := []string{stone}
	if s := d.Stones.Stone(stone); s != nil {
		keys = append(keys, s.Of)
	}
	for _, key := range keys {
		if d.splits(key) {
			return key
		}
	}
	return ""
}

// PickTwo chooses the stone at a place of the atlas, from the list; ResetTwo puts back all but
// the stone.
func (d *Desk) PickTwo(at int) {
	d.page.Light.Two.Stone = d.Stones.Stones[at].ID
	d.SeeLight(d.page.Light.Two.From)
}

func (d *Desk) ResetTwo() {
	at := &d.page.Light.Two
	stone, from := at.Stone, at.From
	*at = twoOpens
	at.Stone, at.From = stone, from
}

// SeePlain changes between a stone that splits light and one that does not.
func (d *Desk) SeePlain(plain bool) { d.page.Light.Two.Plain = plain }

// What the arrows of these pages change.
const (
	TwoStone = iota
	TwoSlant
	TwoLean
	TwoThick
	TwoSeen
	TwoTurn
)

// MoveTwo changes one of them by so many steps.
func (d *Desk) MoveTwo(what, steps int) {
	at := &d.page.Light.Two
	by := optics.Degrees(steps * eachSlant)
	switch what {
	case TwoStone:
		keys := d.twoStones(d.page.Light.View)
		at.Stone = keys[max(0, min(slices.Index(keys, at.Stone)+steps, len(keys)-1))]
	case TwoSlant:
		at.Slant += by
	case TwoLean:
		at.Lean += by
	case TwoThick:
		at.Thick += steps * eachThick
	case TwoSeen:
		at.Seen += steps * eachThick
	case TwoTurn:
		at.Turn += steps * eachTurn
	}
	*at = d.mendedTwo(*at)
}

func (d *Desk) twoStepper(what int) CutStepper {
	at, now := d.page.Light.Two, Stepper{}
	reaches := func(label, value string, now, least, most float64) Stepper {
		return Stepper{Label: label, Value: value, Less: now > least, More: now < most}
	}
	switch what {
	case TwoStone:
		keys := d.twoStones(d.page.Light.View)
		now = reaches("Stone", d.twoName(), float64(slices.Index(keys, at.Stone)), 0, float64(len(keys)-1))
	case TwoSlant:
		now = reaches("Slant of the light", shortDegrees(at.Slant), float64(at.Slant), 0, mostSlant)
	case TwoLean:
		now = reaches("Lean of the axis", shortDegrees(at.Lean), float64(at.Lean), 0, float64(optics.Flat))
	case TwoThick:
		now = reaches("Thickness", inMillimetres(at.Thick), float64(at.Thick), eachThick, mostThick)
	case TwoSeen:
		now = reaches("Thickness", inMillimetres(at.Seen), float64(at.Seen), eachThick, mostThick)
	case TwoTurn:
		now = Stepper{Label: "Turn of the stone", Value: shortDegrees(optics.Degrees(at.Turn)), Less: true, More: true}
	}
	return CutStepper{now, what}
}

func inMillimetres(v int) string { return fmt.Sprintf("%d mm", v) }

// apartBy is a distance between two rays: two digits behind the point, three where it is small.
func apartBy(millimetres float64) string {
	const small = 0.1
	if millimetres < small {
		return fmt.Sprintf("%.3f mm", millimetres)
	}
	return fmt.Sprintf("%.2f mm", millimetres)
}

// TwoRaysPage is a ray that becomes two (FR-091). Of a stone with two axes it has no rays:
// Instead says so where they would be and Three are its indices (FR-113).
type TwoRaysPage struct {
	Title, Stone string
	Steppers     []CutStepper
	Slant        optics.Degrees // that the light comes at
	Rays         *SplitRays
	Instead      []string
	Heading      string
	Columns      [2]string
	Rows         []TwoRow
	Three        []atlas.Row
	Words        string
	Checked      string
	Checks       []atlas.Row
}

// TwoRow says one thing of each ray.
type TwoRow struct{ Label, Ordinary, Extraordinary string }

// SplitRays is what is drawn: how the axis leans and where the two go.
type SplitRays struct {
	Lean                    optics.Degrees
	Ordinary, Extraordinary SplitRay
	Apart                   string
}

// SplitRay is one of them: how far it goes to the right for each part down and how far its
// waves do, which it swings across.
type SplitRay struct {
	Straight, Wave float64
	Name           string
	Says           []string
}

// TheTwoRays is that page.
func (d *Desk) TheTwoRays() TwoRaysPage {
	at := d.page.Light.Two
	page := TwoRaysPage{Title: oneBecomesTwo, Stone: d.twoName(), Slant: at.Slant}
	for _, what := range []int{TwoStone, TwoSlant, TwoLean, TwoThick} {
		page.Steppers = append(page.Steppers, d.twoStepper(what))
	}
	if three := d.threeOf(at.Stone); !d.oneAxis(at.Stone) {
		return d.threeIndices(page, three)
	}
	o, e, _ := d.doubled(at.Stone).In(at.Slant, at.Lean) // the light always comes from above
	leans := func(r tworays.Ray) float64 { return -r.Wave.X / r.Wave.Z }
	apart := apartBy(float64(at.Thick) * math.Abs(e.Straight()-o.Straight()))
	page.Rays = &SplitRays{Lean: at.Lean, Apart: apart + " apart",
		Ordinary:      SplitRay{o.Straight(), leans(o), "Ordinary ray", []string{"goes straight on,", "swings in and out", "of the page"}},
		Extraordinary: SplitRay{e.Straight(), leans(e), "Extraordinary ray", []string{inDegrees(e.Aside()) + " aside,", "swings in the page"}}}
	if at.Slant > 0 {
		page.Rays.Ordinary.Says[0], page.Rays.Extraordinary.Says[0] = "keeps Snell's law,", inDegrees(e.Aside())+" off its waves,"
	}
	first, second := d.twoFigures(at.Stone)
	down := func(way space.Vec) string { return noughtOr(way.To(space.Up.Times(-1))) }
	page.Heading, page.Columns = "The two rays", [2]string{"Ordinary", "Extraordinary"}
	page.Rows = []TwoRow{
		{"Index on this way", first, fmt.Sprintf("%.*f", behindPoint(second), e.Index)},
		{"Index of the stone", first, second},
		{"Angle of its waves", down(o.Wave), down(e.Wave)},
		{"Angle of its light", down(o.Light), down(e.Light)},
		{"Swings", "across the axis", "in its plane"},
	}
	switch {
	case at.Slant > 0:
		page.Words = "The ordinary ray bends as in glass. The waves of the other bend by the index they meet on their way; its light goes aside of the way they face."
	case at.Lean == 0:
		page.Words = "The light goes along the axis. There the two are one and swing as they like: the stone splits nothing."
	case at.Lean == optics.Flat:
		page.Words = "The light goes straight across the axis. Both go one way, though one is quicker: between two polarisers it shows."
	default:
		page.Words = "One ray leaves the straight way even when it meets the stone head on. Set the axis to 0° or 90° and both go one way."
	}
	_, his, _ := tworays.Huygens.Stone.In(optics.Upright, tworays.Huygens.Lean)
	page.Checked = "Checked against Huygens, 1690"
	page.Checks = []atlas.Row{
		atlas.Plain("His ray in calcite, axis at "+inMinutes(tworays.Huygens.Lean), inMinutes(tworays.Huygens.Aside)+" aside"),
		atlas.Plain("This page's rule with his figures", inMinutes(his.Aside())+" aside"),
	}
	return page
}

// threeIndices lists those of a stone with two axes and draws no ray (FR-113).
func (d *Desk) threeIndices(page TwoRaysPage, three []gems.Range) TwoRaysPage {
	for i := range page.Steppers[1:] {
		page.Steppers[i+1].Less, page.Steppers[i+1].More = false, false
	}
	page.Heading = "Its three indices"
	for i, name := range []string{"Least", "Middle", "Greatest"} {
		page.Three = append(page.Three, atlas.Plain(name, gems.Figure{Ranges: []gems.Range{{Low: three[i].Low, High: three[i].High}}}.String()))
	}
	page.Instead = []string{"Two optic axes:", "its rays are not drawn"}
	page.Words = "A stone with three indices splits a ray too. In general neither of the two keeps Snell's law then, so this page lists the figures and follows no light."
	if says := d.Stones.Stone(d.page.Light.Two.Stone).Words[gems.Optics].Text; says != "" {
		page.Words += " Its article says: " + says + "."
	}
	return page
}

// twoFigures are the two indices with the digits their source has.
func (d *Desk) twoFigures(key string) (ordinary, extraordinary string) {
	of, _ := d.Optics.Double(key)
	if len(of.Told) > 0 {
		return of.Told[0].String(), of.Told[1].String()
	}
	o, e := d.Optics.Indices(of)
	return fourPlaces(o), fourPlaces(e)
}

// behindPoint is how many digits a figure has behind its point.
func behindPoint(figure string) int {
	_, behind, _ := strings.Cut(figure, ".")
	return len(behind)
}

// noughtOr is an angle with two digits behind the point, none where it is nothing.
func noughtOr(v optics.Degrees) string {
	if said := inDegrees(v); said != inDegrees(0) {
		return said
	}
	return shortDegrees(0)
}

// inMinutes is an angle in degrees and minutes.
func inMinutes(v optics.Degrees) string {
	all := int(math.Round(float64(v) * tworays.Minutes))
	return fmt.Sprintf("%d° %d\u2032", all/tworays.Minutes, all%tworays.Minutes)
}
