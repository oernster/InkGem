package application_test

import (
	"strings"
	"testing"

	"remarkablepro-common/domain/hues"

	. "inkgem/internal/application"
	"inkgem/internal/domain/faceted"
	"inkgem/internal/domain/optics"
)

// The arrows of a solid after its settings.
const (
	inLamps = int(faceted.Settings) + iota
	inCut
	inView
)

// worked is the page of the light in a solid with all of its parts done.
func worked(d desk) SolidLightPage {
	w := d.TheSolidLight()
	for i := range w.Parts() {
		w.Part(i)
	}
	return w.Page()
}

func pickCut(t *testing.T, d desk, key string) {
	t.Helper()
	for i, c := range faceted.Cuts {
		if c.Key == key {
			d.PickSolid(i)
			return
		}
	}
	t.Fatalf("no cut %q", key)
}

// FR-090, FR-110: the round brilliant as it is drawn.
func TestTheSolid(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Cut)
	d.SeeCut(SolidCut)
	page := d.TheSolid()
	same(t, "the title", page.Title, "The round brilliant")
	same(t, "its source", d.Head().Credit, "Proportions: M. Tolkowsky, 1919, in Wikipedia, Diamond cut, revision 1391144609, CC BY-SA 4.0.")
	same(t, "its count", page.Words, "57 facets, 58 with the culet: 33 above the girdle and 25 below it. The girdle is not counted. An ideal shape: no real stone and no grade.")
	var said []string
	for _, r := range page.Rows {
		said = append(said, r.Name+" "+r.Many+" "+r.Lean)
	}
	same(t, "its facets", strings.Join(said, "; "),
		"Table 1 level; Star 8 24.57°; Kite 8 34.5°; Upper girdle 16 42.03°; Girdle round upright; Lower girdle 16 42.78°; Main 8 40.75°; Culet 1 level")
	same(t, "its crown", page.Heights[0].Value, "16.2%")
	same(t, "its pavilion", page.Heights[1].Value, "42.7%")
	same(t, "the views", len(page.Views), 4)
	for _, v := range page.Views {
		if len(v.Seen.Facets) == 0 {
			t.Errorf("nothing is seen %s", v.Name)
		}
	}
}

// FR-090: how the facets of the other cuts are told of.
func TestTheOtherCuts(t *testing.T) {
	t.Parallel()
	for key, want := range map[string]string{
		"rose":    "25 facets: 24 above and 1 below. It has no girdle.",
		"table":   "9 facets, 10 with the culet: 5 above and 5 below. It has no girdle.",
		"cushion": "33 above the girdle and 25 below it.",
	} {
		d := opened()
		pickCut(t, d, key)
		page := d.TheSolid()
		same(t, key, strings.Contains(page.Words, want), true)
		same(t, key+" is credited", strings.HasPrefix(d.Head().Credit, "Shapes: Smith"), true)
		if key == "cushion" {
			same(t, "its kites", page.Rows[2].Lean, "37.2 to 40°")
			same(t, "its girdle is no circle", page.Rows[4].Many != "round", true)
		}
	}
}

// FR-090: the light in a diamond cut as a round brilliant, beside the same cut in others.
func TestTheLightInASolid(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeCut(SolidLit)
	page := worked(d)
	same(t, "the title", page.Title, "Diamond, round brilliant")
	same(t, "the rays", page.Heading, "Where 9,957 rays from above end up")
	for i, want := range []string{"74.9%", "43.8%", "7.7%", "17.5%", "0.0%"} {
		same(t, page.Rows[i].Label, page.Rows[i].Value, want)
	}
	for i, want := range []string{"Diamond 74.9% up", "Cubic zirconia 81.3% up", "Sapphire 85.8% up", "Quartz 73.6% up"} {
		same(t, "beside", page.Beside[i].Name+" "+page.Beside[i].Up, want)
	}
	same(t, "it is ideal", strings.Contains(d.Head().Credit, "An ideal shape: no real stone and no grade."), true)

	hued := func() bool {
		for _, p := range worked(d).Face.Pixels {
			if tone := p.Tone(); tone.Hue != hues.Infrared {
				return true
			}
		}
		return false
	}
	same(t, "small lamps show fire", hued(), true)
	falls := map[string]bool{page.Falls: true}
	for _, sky := range []SkyView{OpenSky, WhereFrom} {
		d.SeeSky(sky)
		falls[d.TheSolidLight().Page().Falls] = true
	}
	same(t, "each light is told of", len(falls), 3)
	d.SeeCut(SolidLit)
	d.First()
	d.PickCut(place(t, d, "moissanite"))
	d.SeeSky(SmallLamps)
	same(t, "no violet is measured in it", hued(), false)
	same(t, "back on its light", d.Page().Cut.View, SolidLit)
}

// FR-044: light in a solid is followed at the lamp's own wavelength, which each record has.
func TestEveryRecordReachesTheLamp(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, s := range d.Optics.Stones {
		of, _ := d.Optics.Of(s.Key)
		if _, held := of[0].Index(optics.Sodium); !held {
			t.Errorf("%s is not measured there", s.Key)
		}
	}
}

// FR-109: an arrow stops, in grey, where there is no such stone; one the cut does not have
// says so.
func TestTheArrowsOfASolid(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeCut(SolidLit)
	usual := d.TheSolidLight().Page().Steppers
	for i, of := range usual {
		same(t, of.Label+" can be moved", of.Less && of.More, true)
		d.MoveSolid(of.At, 1)
		same(t, of.Label, d.TheSolidLight().Page().Steppers[i].Value != of.Value, true)
		d.ResetSolid()
		same(t, of.Label+" after Reset", d.TheSolidLight().Page().Steppers[i], of)
	}
	for d.TheSolidLight().Page().Steppers[0].More {
		d.MoveSolid(0, 1)
	}
	at := d.Page().Cut
	d.MoveSolid(0, 1)
	same(t, "past its end", d.Page().Cut, at)

	d.SeeSky(OpenSky)
	d.ResetSolid()
	same(t, "the light stays", d.Page().Cut.Solid.Sky, OpenSky)
	lamps := d.TheSolidLight().Page().Steppers[inLamps]
	same(t, "no lamps to turn", lamps.Less || lamps.More, false)
	pickCut(t, d, "rose")
	d.SeeCut(SolidLit)
	same(t, "a rose has no table to set", d.TheSolidLight().Page().Steppers[2], CutStepper{Stepper{"Table", "fixed", false, false}, 2})
}

// FR-014, FR-090: the list of cuts leads to each, the arrows go through them and a search
// finds them; the slanted view turns all the way round.
func TestGoingThroughTheCuts(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeCut(SolidCut)
	d.First()
	same(t, "the list", d.Page().Cut.View, AllCuts)
	same(t, "nothing leads to it", d.Inner(), false)
	page := d.TheCuts()
	same(t, "how many", len(page.Cuts), 14)
	same(t, "one of them", page.Cuts[5].Name+", "+page.Cuts[5].Many, "Round brilliant, 58 facets")
	d.PickSolid(0)
	same(t, "the first", d.TheSolid().Title, "The point cut")
	same(t, "none before it", d.TheSolid().Steppers[0].Less, false)
	for range len(page.Cuts) + 1 {
		d.MoveSolid(inCut, 1)
	}
	same(t, "the last", d.TheSolid().Title, "The briolette")
	same(t, "none after it", d.TheSolid().Steppers[0].More, false)
	before := d.Page().Cut.Solid
	d.MoveSolid(inView, -1)
	same(t, "turned back", d.TheSolid().Steppers[1].Value, "4°")
	d.MoveSolid(inView, -1)
	same(t, "past nothing", d.TheSolid().Steppers[1].Value, "354°")
	d.MoveSolid(inView, 2)
	same(t, "and back", d.Page().Cut.Solid, before)

	found := d.Find("marq")
	d.Look(found.Rows[0].At)
	same(t, "found", d.TheSolid().Title, "The marquise")
}

// A solid kept by another version is put right rather than refused.
func TestASolidMended(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ kept, want SolidAt }{
		{SolidAt{Cut: "trillion", Turn: 3}, SolidAt{Cut: "round", Sky: SmallLamps, Turn: 14}},
		{SolidAt{Cut: "oval", Moves: faceted.Moves{900}, Sky: 77, Lamps: 50, Turn: -10}, SolidAt{Cut: "oval", Sky: SmallLamps, Lamps: 5, Turn: 350}},
	} {
		d := opened(Page{Subject: Cut, Cut: CutAt{View: SolidCut, Solid: c.kept}})
		d.Return(0)
		same(t, "what shows", d.Page().Cut.Solid, c.want)
	}
}
