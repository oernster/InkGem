package fit

import (
	"bytes"
	"image"
	"strings"
	"testing"

	"remarkablepro-common/ui/atlas"

	"inkgem/internal/application"
	"inkgem/internal/domain/origins"
	"inkgem/internal/ui/paint"
)

// cares holds a page with a map to saying what a map does not tell: drawn without the words it is
// another page.
func (r rig) cares(what string, with, without atlas.Drawn) {
	r.Helper()
	if bytes.Equal(with.Frame.Pix, without.Frame.Pix) {
		r.Errorf("%s does not say what a map does not tell", what)
	}
	r.Fonts.Again(without.Frame)
}

// place is the number of a place with a key.
func (r rig) place(key string) int {
	for i := range r.Origins.Places {
		if r.Origins.Places[i].Key == key {
			return i
		}
	}
	r.Fatalf("no place %s", key)
	return 0
}

// stones are the numbers of the gemstones among the atlas's stones.
func (r rig) stones() (out []int) {
	for i := range r.Stones.Stones {
		if r.Origins.Stone(r.Stones.Stones[i].ID) != nil {
			out = append(out, i)
		}
	}
	return out
}

// FR-081, FR-101: the map of the world at every step closer and the lists hold their words.
func TestTheOriginsFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Origins)
		world := r.TheWorld()
		r.Letters("the world", world.Key+world.Brief+strings.Join(world.Care, "")+r.Head().Title+r.Head().Credit)
		without := world
		without.Chart.Caveat = ""
		drawn := r.p.OriginsWorld(r.Head(), world)
		r.cares("the world", drawn, r.p.OriginsWorld(r.Head(), without))
		r.Fits("the world", drawn)
		r.Closer()
		for {
			page := r.TheMap()
			bare := page
			bare.Chart.Caveat = ""
			drawn := r.p.OriginsMap(r.Head(), page)
			r.cares("the closer map", drawn, r.p.OriginsMap(r.Head(), bare))
			r.Fits("the closer map", drawn)
			if !page.Closer {
				break
			}
			r.MapNearer(1)
		}
		r.SeeOrigins(application.HowTheyForm)
		r.Fits("the nine ways", r.p.OriginsWays(r.Head(), r.TheNineWays()))
		for _, v := range []application.OriginsView{application.OriginsByStone, application.OriginsByCountry, application.AnyPlace, application.StonesByWay} {
			r.SeeOrigins(v)
			r.rows()
		}
		for i, c := range r.Origins.Map.Countries {
			if r.Origins.Counts()[c.Name] > 0 {
				r.OpenCountry(i)
				r.rows()
			}
		}
		r.SeeOrigins(application.EveryWaySaid)
		r.said()
		for w := range origins.Way(len(r.TheNineWays())) {
			r.OpenForming(w)
			r.said()
		}
	})
}

// rows holds every page of the list showing to its words.
func (r rig) rows() {
	r.Helper()
	of := r.TheOriginsList()
	for _, row := range of.Rows {
		r.Letters(r.Head().Title, row.Name+row.Under)
	}
	r.Letters("a title", r.Head().Title+of.Back)
	r.EachPage(r.Head().Title, func(page int) atlas.Drawn { return r.p.OriginsList(r.Head(), of, page) })
}

// said holds every page of what the sources say to its words.
func (r rig) said() {
	r.Helper()
	of := r.TheOriginsSaid()
	for _, g := range of.Groups {
		for _, row := range g.Rows {
			r.Letters(g.Title, g.Title+row.Label+row.Value)
		}
	}
	r.EachPage(r.Head().Title+" as it is said", func(page int) atlas.Drawn { return r.p.OriginsSaid(r.Head(), of, page) })
}

// FR-081, FR-101, FR-103: the page of every gemstone holds its words, no box of it is empty and
// each with a map says what a map does not tell.
func TestTheOriginsOfEveryGemstoneFit(t *testing.T) {
	over(t, func(r rig) {
		for _, i := range r.stones() {
			r.OpenOriginOf(i)
			page := r.TheStoneOrigins()
			r.Letters(page.Name, page.Name+page.Title+strings.Join(page.Only, "")+page.How.Text+page.How.Title+page.How.From)
			drawn := r.p.OriginsStone(r.Head(), page)
			if page.None == "" {
				bare := page
				bare.Chart.Caveat = ""
				r.cares(page.Name, drawn, r.p.OriginsStone(r.Head(), bare))
				r.Boxes(page.Name, drawn)
			}
			r.Fits(page.Name, drawn)
		}
	})
}

// FR-081, FR-102: so do the lists of a gemstone's places, what is said of them and its map alone.
func TestWhatIsSaidOfEveryGemstoneFits(t *testing.T) {
	over(t, func(r rig) {
		for _, i := range r.stones() {
			r.OpenOriginOf(i)
			r.Closer()
			r.Fits("its map", r.p.OriginsMap(r.Head(), r.TheMap()))
			r.OpenOriginOf(i)
			r.SeeOrigins(application.StoneSaid)
			r.said()
			r.OpenOriginOf(i)
			r.SeeOrigins(application.EveryPlaceOfStone)
			if len(r.TheOriginsList().Rows) > 0 {
				r.rows()
			}
		}
	})
}

// FR-101, FR-102: the page of every place holds its words and says what a map does not tell.
func TestEveryPlaceFits(t *testing.T) {
	over(t, func(r rig) {
		for i := range r.Origins.Places {
			r.OpenPlace(i)
			page := r.ThePlace()
			r.Letters(page.Name, r.Head().Title+page.Name+page.Title+page.First.Text+page.First.From+page.Second.Text+page.Second.From)
			bare := page
			bare.Chart.Caveat = ""
			drawn := r.p.OriginsPlace(r.Head(), page)
			r.cares(page.Name, drawn, r.p.OriginsPlace(r.Head(), bare))
			r.Fits(page.Name, drawn)
		}
	})
}

// FR-102: what is near each place and what is said of it hold their words.
func TestWhatIsRoundEveryPlaceFits(t *testing.T) {
	over(t, func(r rig) {
		for i := range r.Origins.Places {
			r.OpenPlace(i)
			r.SeeOrigins(application.PlacesNearby)
			r.rows()
			r.SeeOrigins(application.PlaceSaid)
			r.said()
		}
	})
}

// FR-102: every place of every gemstone is come to by taps on its map: on a mark of its own or on
// one of several, which shows them larger until each stands apart or the first of them opens.
func TestEveryMarkIsTapped(t *testing.T) {
	over(t, func(r rig) {
		at := r.p.Geometry().Origins
		for _, i := range r.stones() {
			r.OpenOriginOf(i)
			chart := r.TheStoneOrigins().Chart
			met := map[string]bool{}
			for y := at.Stone.Map.Min.Y; y < at.Stone.Map.Max.Y; y += tapStep {
				for x := at.Stone.Map.Min.X; x < at.Stone.Map.Max.X; x += tapStep {
					places, _ := r.p.OriginsTapped(application.PlacesOfStone, chart, image.Pt(x, y))
					for _, p := range places {
						met[p.Key] = true
					}
				}
			}
			if len(met) != len(chart.Places) {
				r.Errorf("%s: %d of %d places are met by a tap", r.Head().Title, len(met), len(chart.Places))
			}
		}
	})
}

// tapStep is how far apart the taps are that feel a map all over.
const tapStep = 16

// NFR-USE: the marks and the buttons of the pages with a map are no smaller than the shared
// atlas's own.
func TestTheOriginsAreLargeEnoughToTap(t *testing.T) {
	const least = 56
	over(t, func(r rig) {
		r.OpenPlace(r.place("mogok"))
		for _, s := range r.p.OriginsPlace(r.Head(), r.ThePlace()).Spots {
			if size := s.Box.Size(); s.Act != paint.TapOriginsMap && (size.X < least || size.Y < least) {
				t.Errorf("%d is %v", s.Act, size)
			}
		}
	})
}
