package app

import (
	"fmt"
	"image"
	"slices"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"

	"inkgem/internal/application"
	"inkgem/internal/domain/origins"
	"inkgem/internal/ui/layout"
	"inkgem/internal/ui/paint"
	"inkgem/testkit"
)

func (p drawn) OriginsWorld(h worded.Head, of application.WorldPage) atlas.Drawn {
	return p.Said(p.Painter.OriginsWorld(h, of), "world: %d places", len(of.Chart.Places))
}

func (p drawn) OriginsStone(h worded.Head, of application.StoneOrigins) atlas.Drawn {
	return p.Said(p.Painter.OriginsStone(h, of), "places of %s: %s", of.Name, of.Title)
}

func (p drawn) OriginsPlace(h worded.Head, of application.PlacePage) atlas.Drawn {
	return p.Said(p.Painter.OriginsPlace(h, of), "place: %s, %d gemstones, step %d", of.Name, len(of.Of), of.Chart.View.Zoom)
}

func (p drawn) OriginsMap(h worded.Head, of application.MapPage) atlas.Drawn {
	return p.Said(p.Painter.OriginsMap(h, of), "map: %d places, step %d", len(of.Chart.Places), of.Chart.View.Zoom)
}

func (p drawn) OriginsWays(h worded.Head, of []application.WayRow) atlas.Drawn {
	return p.Said(p.Painter.OriginsWays(h, of), "ways: %d", len(of))
}

func (p drawn) OriginsList(h worded.Head, of application.OriginsList, page int) atlas.Drawn {
	return p.Said(p.Painter.OriginsList(h, of, page), "origins listed: %s, %d rows, page %d", h.Title, len(of.Rows), page)
}

func (p drawn) OriginsSaid(h worded.Head, of application.OriginsSaid, page int) atlas.Drawn {
	return p.Said(p.Painter.OriginsSaid(h, of, page), "sources: %s, page %d", h.Title, page)
}

// markOf is a spot of a gemstone's map in portrait whose tap meets as many places as wanted, with
// the first of them and how close a map shows them all.
func markOf(t *testing.T, r *rig, id string, wanted func(int) bool) (at image.Point, first *origins.Place, step int) {
	t.Helper()
	desk := application.Open(testkit.Sources(), r.store, r.Books, r.mine.Cabinet(), r.Log)
	desk.OpenOriginOf(stoneAt(id))
	p := paint.New(layout.Portrait, r.Fonts, screens.About{})
	const apart = 8
	in := layout.Portrait.Origins.Stone.Map
	for y := in.Min.Y; y < in.Max.Y; y += apart {
		for x := in.Min.X; x < in.Max.X; x += apart {
			places, _ := p.OriginsTapped(application.PlacesOfStone, desk.TheStoneOrigins().Chart, image.Pt(x, y))
			if wanted(len(places)) {
				size := layout.Portrait.Origins.Closer.Size()
				desk.Part(places, size.X, size.Y)
				return image.Pt(x, y), places[0], desk.TheMap().Chart.View.Zoom
			}
		}
	}
	t.Fatalf("no such mark on the map of %s", id)
	return image.Point{}, nil, 0
}

// FR-001, FR-008, FR-081: the subject opens on the map of the world, turns with the tablet and
// leads to a gemstone's places, to their list, to its sources, to its own page and back.
func TestTheOriginsOpen(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Origins)
	r.Sees("world: 529 places")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("world: 529 places")
	r.Screen.Turn(t, surface.Portrait)
	r.Sees("world: 529 places")
	r.Does(paint.SeeOrigins, int(application.OriginsByStone))
	r.Sees("origins listed: Where gemstones are found, 149 rows, page -1")
	r.Does(paint.OpenOriginOf, stoneAt("amber"))
	r.Sees("places of amber: ")
	r.Does(paint.SeeOrigins, int(application.EveryPlaceOfStone))
	r.Sees("origins listed: Where amber is found")
	r.Does(paint.SeeOrigins, int(application.StoneSaid))
	r.Sees("sources: Where amber is found, page 0")
	r.Does(paint.SeeOrigins, int(application.PlacesOfStone))
	r.Sees("places of amber: ")
	r.Does(paint.AboutOriginStone, 0)
	r.Sees("gemstone: Amber")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-081: a country's gemstones and the country on the map come from the list of countries.
func TestACountryOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Origins)
	r.Sees("world: ")
	r.Does(paint.SeeOrigins, int(application.OriginsByCountry))
	r.Sees("origins listed: Where gemstones are found, 102 rows")
	brazil := slices.IndexFunc(testkit.Sources().Origins.Map.Countries, func(c origins.Country) bool { return c.Name == "Brazil" })
	r.Does(paint.OpenCountry, brazil)
	r.Sees("origins listed: Brazil, 40 rows")
	r.Does(paint.CountryOnMap, 0)
	r.Sees("map: 529 places")
}

// FR-102: a tap on a mark opens its place, whose tile opens a gemstone; one where several marks
// stand shows them larger.
func TestATapOnAMark(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Origins)
	r.Sees("world: ")
	alone, place, _ := markOf(t, r, "amethyst", func(n int) bool { return n == 1 })
	some, _, step := markOf(t, r, "amethyst", func(n int) bool { return n > 1 })
	if step < 2 {
		t.Fatalf("several marks are shown at step %d, no larger than any spot is", step)
	}
	r.Does(paint.SeeOrigins, int(application.OriginsByStone))
	r.Sees("origins listed: ")
	r.Does(paint.OpenOriginOf, stoneAt("amethyst"))
	r.Sees("places of amethyst: 17 places")
	r.Screen.Tap(alone)
	r.Sees("place: " + place.Name)
	r.Does(paint.OpenOriginOf, stoneAt("amethyst"))
	r.Sees("places of amethyst: 17 places")
	r.Screen.Tap(some)
	r.Sees(fmt.Sprintf("map: 17 places, step %d", step))
	r.Does(paint.SeeOrigins, int(application.PlacesOfStone))
	r.Sees("places of amethyst: 17 places")
}

// FR-102: the maps come closer and go wider by their buttons; a tap where no mark is brings
// that spot to the middle; a place's own mark comes closer.
func TestTheMapsComeCloser(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Origins)
	r.Sees("world: ")
	r.Does(paint.TapOriginsMap, 0)
	r.Sees("map: 529 places, step 1")
	r.Does(paint.MapNearer, 1)
	r.Sees("map: 529 places, step 2")
	r.Does(paint.MapNearer, -1)
	r.Sees("map: 529 places, step 1")
	r.Screen.Tap(layout.Portrait.Origins.Closer.Max.Sub(image.Pt(9, 9))) // the south of the oceans
	r.Sees("map: 529 places, step 1")
	r.Does(paint.SeeOrigins, int(application.WorldOfPlaces))
	r.Sees("world: ")
	r.Does(paint.OriginsCloser, 0)
	r.Sees("map: 529 places, step 1")
	r.Does(paint.SeeOrigins, int(application.AnyPlace))
	r.Sees("origins listed: Where gemstones are found, 529 rows")
	r.Does(paint.OpenPlace, r.first(paint.OpenPlace))
	r.Sees("place: ", ", step 4")
	r.Does(paint.PlaceNearer, 1)
	r.Sees("place: ", ", step 5")
	r.Does(paint.PlaceNearer, -1)
	r.Sees("place: ", ", step 4")
	r.Does(paint.SeeOrigins, int(application.PlacesNearby))
	r.Sees("origins listed: Near ")
	r.Does(paint.SeeOrigins, int(application.OnePlace))
	r.Sees("place: ", ", step 4")
	r.Does(paint.SeeOrigins, int(application.PlaceSaid))
	r.Sees("sources: ")
}

// first is what the first place on the frame that does act is about.
func (r *rig) first(act atlas.Act) int {
	at, _ := r.Places.Page.First(act)
	return at
}

// FR-103: the nine ways open from the map of the world and each its sentences, whose next page
// is turned to.
func TestTheNineWaysOpen(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Origins)
	r.Sees("world: ")
	r.Does(paint.SeeOrigins, int(application.HowTheyForm))
	r.Sees("ways: 9")
	r.Does(paint.OpenForming, int(origins.InMetamorphic))
	r.Sees("sources: In metamorphic rock, page 0")
	r.Does(atlas.Turn, 1)
	r.Sees("sources: In metamorphic rock, page 1")
	r.Does(paint.SeeOrigins, int(application.StonesByWay))
	r.Sees("origins listed: How gemstones form, 149 rows")
}
