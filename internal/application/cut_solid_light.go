package application

import (
	"fmt"
	"strings"

	"remarkablepro-common/application/atlas"

	"inkgem/internal/domain/cut"
	"inkgem/internal/domain/faceted"
	"inkgem/internal/domain/optics"
)

// SolidLightPage is the face a cut stone shows from above and where light goes in it. Beside
// are the same cut in other stones; Falls says how the light falls on it (FR-110).
type SolidLightPage struct {
	Title, Heading string
	Sky            SkyView
	Skies          []string
	Steppers       []CutStepper
	Face           *faceted.Face
	Falls          string
	Rows           []atlas.Row
	Beside         []FaceBeside
}

// FaceBeside is a small face with the share of light that comes back out of its top.
type FaceBeside struct {
	Name, Up string
	Face     *faceted.Face
}

// How many squares go over the longer side of a stone: of the face, of a small one and of
// the rays that are counted.
const (
	FaceAcross, SmallAcross = 300, 72
	raysAcross              = 113
)

// besides are the stones whose faces stand under the page's own, by the names there is room
// for.
var besides = []struct{ key, name string }{{"diamond", "Diamond"}, {"cubic-zirconia", "Cubic zirconia"}, {"sapphire-colourless", "Sapphire"}, {"quartz", "Quartz"}}

// SolidLight is the page of the light in a solid as work that can be shared out: Part does
// one of Parts, none of which writes where another does. Page is whole once all are done.
type SolidLight struct {
	page  SolidLightPage
	solid *faceted.Solid
	parts []func()
	of    []account
}

// account is where rays went in a stone of an index.
type account struct {
	index float64
	all   cut.Account
	rays  int
}

// Parts is how many parts the work has; Part does one.
func (w *SolidLight) Parts() int { return len(w.parts) }

// Part does the part at a place.
func (w *SolidLight) Part(i int) { w.parts[i]() }

// skies names the lights a solid is shown in, each with how it falls (FR-110).
var skies = [skyViews]struct{ name, falls string }{
	OpenSky:    {"Open sky", "The sky is as bright all over except for 10° round straight up where your head is."},
	SmallLamps: {"Small lamps", "Rings of small lamps hang over the stone in a dark room. A hue is where only some of their colours come this way."},
	WhereFrom:  {"Where from", "Where the most of the light in each square comes from. Your head takes 10° round straight up."},
}

// TheSolidLight is the page of the light in the solid, still to be worked out.
func (d *Desk) TheSolidLight() *SolidLight {
	at := d.page.Cut.Solid
	c, s := at.of()
	l := d.lit(d.page.Cut.Stone)
	w := &SolidLight{solid: s, page: SolidLightPage{Title: l.name + ", " + strings.ToLower(c.Name), Sky: at.Sky, Falls: skies[at.Sky].falls, Steppers: at.steppers(c)}}
	for _, sky := range skies {
		w.page.Skies = append(w.page.Skies, sky.name)
	}
	w.page.Face = w.add(at, l.record, FaceAcross)
	for _, b := range besides {
		w.page.Beside = append(w.page.Beside, FaceBeside{Name: b.name, Face: w.add(at, d.lit(b.key).record, SmallAcross)})
	}
	for i := range w.of {
		w.parts = append(w.parts, func() { w.of[i].all, w.of[i].rays = s.Account(w.of[i].index, raysAcross) })
	}
	return w
}

// add puts a face of a stone of a record to the work with the account of its light.
func (w *SolidLight) add(at SolidAt, r *optics.Record, across int) *faceted.Face {
	index, _ := r.Index(optics.Sodium) // a test holds that every record reaches it
	indices := []float64{index}
	red, reachesRed := r.Index(optics.LineB)
	violet, reachesViolet := r.Index(optics.LineG)
	if at.Sky != WhereFrom && reachesRed && reachesViolet {
		indices = []float64{red, index, violet}
	}
	sky := faceted.Sky(faceted.Open)
	if at.Sky == SmallLamps {
		sky = faceted.Lamps(optics.Degrees(at.Lamps))
	}
	f := w.solid.Face(indices, sky, across)
	for row := range f.Parts() {
		w.parts = append(w.parts, func() { f.Follow(row) })
	}
	w.of = append(w.of, account{index: index})
	return f
}

// Page is the page with what the parts found.
func (w *SolidLight) Page() SolidLightPage {
	page, first := w.page, w.of[0]
	page.Heading = "Where " + atlas.Count(first.rays) + " rays from above end up"
	page.Rows = shares(first.all)
	for i, of := range w.of[1:] {
		page.Beside[i].Up = inHundredths(of.all.Top) + " up"
	}
	return page
}

// settingWords names the settings of a solid.
var settingWords = [faceted.Settings]string{"Crown", "Pavilion", "Table"}

// steppers are the arrows of the light in a solid: its settings, then the turn of the lamps.
func (at SolidAt) steppers(c faceted.Cut) (all []CutStepper) {
	shape := c.Shape(at.Moves)
	for of, value := range [faceted.Settings]string{roundly(shape.Crown) + "°", roundly(shape.Pavilion) + "°", roundly(optics.Degrees(hundred*shape.Table)) + "%"} {
		_, less := c.Moved(at.Moves, faceted.Setting(of), -1)
		_, more := c.Moved(at.Moves, faceted.Setting(of), 1)
		if !less && !more {
			value = "fixed"
		}
		all = append(all, CutStepper{Stepper{settingWords[of], value, less, more}, of})
	}
	lamps := at.Sky == SmallLamps
	return append(all, CutStepper{Stepper{"Lamps", fmt.Sprintf("%d°", at.Lamps), lamps, lamps}, inLamps})
}

// behindSolids is what About these figures says of the solids (FR-004 and FR-110).
var behindSolids = []string{
	"A solid is closed from the planes of its facets. The round brilliant has the proportions of M. Tolkowsky, 1919, as Wikipedia's article Diamond cut gives them (revision 1391144609, CC BY-SA 4.0). His star facets, at 15°, cannot meet his upper girdle facets at their points, so here they lean 24.57°.",
	"The other shapes follow G. F. Herbert Smith, Gem-Stones; H. P. Whitlock, 1926; U.S. patents 4,020,649 and 10,321,743; Wikipedia. Where none of them gives a figure it was chosen here: how far the lower girdle facets reach, where the steps of the step cut break, the pavilion of the princess, the facets that shape the mixed cut, the proportions of the rose and of the briolette.",
	"The face from above is found by following a ray back from the eye through each of its squares to where the light is from. " + skies[SmallLamps].falls + " " + skies[OpenSky].falls + " Both were chosen here; another light gives another face.",
	"Light in a solid is followed by one index, the ordinary one where a stone has two. Its share is worked out as for the flat slice.",
}
