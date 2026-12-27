package application

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"

	"inkgem/internal/domain/faceted"
	"inkgem/internal/domain/optics"
	"inkgem/internal/domain/space"
)

// SkyView is how the light falls on a solid. What is kept has its number, so a new one goes
// at the end.
type SkyView int

const (
	OpenSky SkyView = iota
	SmallLamps
	WhereFrom
	skyViews
)

// SolidAt is the solid the reader looks at. Lamps is how far the lamps are turned and Turn
// how far the slanted view is.
type SolidAt struct {
	Cut         string
	Moves       faceted.Moves
	Sky         SkyView
	Lamps, Turn int
}

// How far one step turns the slanted view and the lamps; the view starts a little askew so
// that no edge hides behind another.
const (
	viewStep, viewStart = 10, 14
	lampStep            = 5
	wholeTurn           = 360
)

func usualSolid(key string) SolidAt { return SolidAt{Cut: key, Sky: SmallLamps, Turn: viewStart} }

// mended is a solid that can be shown: one of a later version is the one the pages open on.
func (at SolidAt) mended() SolidAt {
	c, known := faceted.Named(at.Cut)
	if !known {
		return usualSolid(faceted.Usually)
	}
	if _, err := c.Stone(at.Moves); err != nil {
		at.Moves = faceted.Moves{}
	}
	if at.Sky < 0 || at.Sky >= skyViews {
		at.Sky = SmallLamps
	}
	at.Lamps, at.Turn = turned(at.Lamps, 0, int(faceted.Repeats)), turned(at.Turn, 0, wholeTurn)
	return at
}

// turned is an angle some way on from another within a whole turn.
func turned(at, by, whole int) int { return ((at+by)%whole + whole) % whole }

// of is the cut with the stone it gives, which mended has seen to be one.
func (at SolidAt) of() (faceted.Cut, *faceted.Solid) {
	c, _ := faceted.Named(at.Cut)
	s, _ := c.Stone(at.Moves)
	return c, s
}

// What the arrows of a solid change after its settings.
const (
	inLamps = int(faceted.Settings) + iota
	inCut
	inView
)

// MoveSolid changes one of them by so many steps.
func (d *Desk) MoveSolid(what, steps int) {
	at := &d.page.Cut.Solid
	c, _ := at.of()
	switch what {
	case inLamps:
		at.Lamps = turned(at.Lamps, steps*lampStep, int(faceted.Repeats))
	case inView:
		at.Turn = turned(at.Turn, steps*viewStep, wholeTurn)
	case inCut:
		if to := placeOfCut(at.Cut) + steps; to >= 0 && to < len(faceted.Cuts) {
			d.takeCut(to)
		}
	default:
		at.Moves, _ = c.Moved(at.Moves, faceted.Setting(what), steps)
	}
}

func placeOfCut(key string) int {
	return slices.IndexFunc(faceted.Cuts, func(c faceted.Cut) bool { return c.Key == key })
}

// takeCut puts another cut in the place of the one showing; its angles are its own.
func (d *Desk) takeCut(i int) {
	at := &d.page.Cut.Solid
	at.Cut, at.Moves = faceted.Cuts[i].Key, faceted.Moves{}
}

// PickSolid goes to the facets of the cut at a place of the list, SeeSky to another light and
// ResetSolid puts back all but the cut, the stone and the light.
func (d *Desk) PickSolid(i int) {
	d.takeCut(i)
	d.SeeCut(SolidCut)
}

func (d *Desk) SeeSky(v SkyView) { d.page.Cut.Solid.Sky = v }

func (d *Desk) ResetSolid() {
	at := &d.page.Cut.Solid
	sky := at.Sky
	*at = usualSolid(at.Cut)
	at.Sky = sky
}

// SolidPage is a cut in four views with its facets (FR-090). Groups are the kinds of facet in
// the order of their numbers, which Rows tells of.
type SolidPage struct {
	Title    string
	Steppers []CutStepper
	Solid    *faceted.Solid
	Groups   []faceted.Group
	Views    []SolidView
	Heading  string
	Rows     []FacetRow
	Words    string
	Heights  []atlas.Row
}

// SolidView is the stone from one side.
type SolidView struct {
	Name string
	Seen faceted.Seen
}

// FacetRow tells of one kind of facet.
type FacetRow struct{ Name, Many, Lean string }

const ideal = "An ideal shape: no real stone and no grade."

// TheSolid is a cut stone in three dimensions.
func (d *Desk) TheSolid() SolidPage {
	at := d.page.Cut.Solid
	c, s := at.of()
	place := placeOfCut(at.Cut)
	page := SolidPage{
		Title: "The " + strings.ToLower(c.Name), Solid: s, Groups: s.Groups(), Heading: "Its facets: how many and how they lean",
		Steppers: []CutStepper{
			{Stepper{"Cut", c.Name, place > 0, place < len(faceted.Cuts)-1}, inCut},
			{Stepper{"Turn of the slanted view", fmt.Sprintf("%d°", at.Turn), true, true}, inView},
		},
		Words: countedFacets(s) + " " + ideal,
	}
	for _, v := range []struct {
		name string
		from space.View
	}{{"From above", above}, {"At a slant", space.View{Turn: optics.Degrees(at.Turn), Lean: slant}}, {"From below", space.View{Lean: 180}}, {"From the side", sideways}} {
		page.Views = append(page.Views, SolidView{v.name, s.Seen(v.from)})
	}
	for _, g := range page.Groups {
		row := FacetRow{Name: g.Kind.String(), Many: atlas.Count(g.Many), Lean: leans(g)}
		if g.Kind == faceted.Girdle && rounded(s) {
			row.Many = "round"
		}
		page.Rows = append(page.Rows, row)
	}
	band := c.Usual.Girdle / 2 // the girdle is no part of either
	for _, h := range []struct {
		label string
		high  float64
	}{{"Height of the crown", s.High.Z - band}, {"Depth of the pavilion", -s.Low.Z - band}} {
		value := inHundredths(math.Abs(h.high))
		page.Heights = append(page.Heights, atlas.Row{Label: h.label, Note: "of the width", Value: value, Short: value})
	}
	return page
}

// Where a stone is looked at from.
const slant optics.Degrees = 58

var above, sideways = space.View{}, space.View{Lean: 90}

// countedFacets says how many facets a stone has, as cutters count them: the culet apart and
// the girdle not at all.
func countedFacets(s *faceted.Solid) string {
	up, down := s.Counted()
	all, girdle := up+down, false
	said := atlas.Count(all) + " facets"
	for _, g := range s.Groups() {
		switch g.Kind {
		case faceted.Culet:
			said = fmt.Sprintf("%d facets, %d with the culet", all-g.Many, all)
		case faceted.Girdle:
			girdle = true
		}
	}
	if girdle {
		return fmt.Sprintf("%s: %d above the girdle and %d below it. The girdle is not counted.", said, up, down)
	}
	return fmt.Sprintf("%s: %d above and %d below. It has no girdle.", said, up, down)
}

// rounded says that the girdle goes round in a circle, whose pieces are as far out as each
// other and too many to count.
func rounded(s *faceted.Solid) bool {
	const few, alike = 8, 1e-6
	many, least, most := 0, math.Inf(1), 0.0
	for _, f := range s.Facets {
		if f.Kind == faceted.Girdle {
			many, least, most = many+1, min(least, f.At), max(most, f.At)
		}
	}
	return many > few && most-least < alike
}

// leans is how a kind of facet leans, with both ends to one digit behind the point where it
// is not all the same.
func leans(g faceted.Group) string {
	const upright optics.Degrees = 90
	least, most := roundly(g.Least), roundly(g.Most)
	short := func(a optics.Degrees) string { return strings.TrimSuffix(shortDegrees(a), "°") }
	switch {
	case most == "0":
		return "level"
	case least == roundly(upright):
		return "upright"
	case least == most:
		return most + "°"
	}
	return short(g.Least) + " to " + short(g.Most) + "°"
}

// roundly is an angle with two digits behind its point at the most and no nought it does
// not need.
func roundly(a optics.Degrees) string {
	const hundredths = 100
	return bare(math.Round(float64(a)*hundredths) / hundredths)
}

// CutChoice is a cut on the list of them.
type CutChoice struct {
	Name, Many  string
	Solid       *faceted.Solid
	Above, Side faceted.Seen
}

// CutsPage is the list of cuts.
type CutsPage struct {
	Words string
	Cuts  []CutChoice
}

// TheCuts are the ways of cutting, each in its usual shape.
func (d *Desk) TheCuts() CutsPage {
	page := CutsPage{Words: "Fourteen ways to cut a stone. Tap one to see its facets and the light in it."}
	for _, c := range faceted.Cuts {
		_, s := usualSolid(c.Key).of()
		up, down := s.Counted()
		page.Cuts = append(page.Cuts, CutChoice{Name: c.Name, Many: atlas.Count(up+down) + " facets", Solid: s, Above: s.Seen(above), Side: s.Seen(sideways)})
	}
	return page
}
