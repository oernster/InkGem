package app

import (
	"image"
	"slices"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/geography"
	"remarkablepro-common/ui/atlas"

	"inkgem/internal/application"
	"inkgem/internal/domain/origins"
	"inkgem/internal/ui/paint"
)

// originsPainter draws the pages about origins.
type originsPainter interface {
	OriginsWorld(h worded.Head, of application.WorldPage) atlas.Drawn
	OriginsStone(h worded.Head, of application.StoneOrigins) atlas.Drawn
	OriginsPlace(h worded.Head, of application.PlacePage) atlas.Drawn
	OriginsMap(h worded.Head, of application.MapPage) atlas.Drawn
	OriginsWays(h worded.Head, of []application.WayRow) atlas.Drawn
	OriginsList(h worded.Head, of application.OriginsList, page int) atlas.Drawn
	OriginsSaid(h worded.Head, of application.OriginsSaid, page int) atlas.Drawn
	// OriginsTapped is what a tap on the map of a page met.
	OriginsTapped(v application.OriginsView, of application.OriginsChart, tap image.Point) ([]*origins.Place, geography.Place)
}

func (a *pages) origins(p Painter, _ string) atlas.Drawn {
	desk := a.desk
	h := desk.Head()
	switch desk.Page().Origins.View {
	case application.WorldOfPlaces:
		return p.OriginsWorld(h, desk.TheWorld())
	case application.PlacesOfStone:
		return p.OriginsStone(h, desk.TheStoneOrigins())
	case application.OnePlace:
		return p.OriginsPlace(h, desk.ThePlace())
	case application.CloserMap:
		return p.OriginsMap(h, desk.TheMap())
	case application.HowTheyForm:
		return p.OriginsWays(h, desk.TheNineWays())
	case application.OneForming, application.EveryWaySaid, application.StoneSaid, application.PlaceSaid:
		return p.OriginsSaid(h, desk.TheOriginsSaid(), a.view.page)
	}
	return p.OriginsList(h, desk.TheOriginsList(), a.view.page)
}

// originsTap answers a tap on one of them. A list opens on the page of what was last looked at
// there.
func (a *pages) originsTap(p Painter, s atlas.Spot, at image.Point) {
	desk := a.desk
	a.view = view{}
	switch s.Act {
	case paint.TapOriginsMap:
		a.originsMapTap(p, at)
	case paint.SeeOrigins:
		desk.SeeOrigins(application.OriginsView(s.At))
		if slices.Contains([]application.OriginsView{application.OriginsByStone, application.OriginsByCountry, application.AnyPlace, application.StonesByWay}, application.OriginsView(s.At)) {
			a.view.page = -1
		}
	case paint.OriginsCloser:
		desk.Closer()
	case paint.MapNearer:
		desk.MapNearer(s.At)
	case paint.PlaceNearer:
		desk.PlaceNearer(s.At)
	case paint.OpenOriginOf:
		desk.OpenOriginOf(s.At)
	case paint.OpenPlace:
		desk.OpenPlace(s.At)
	case paint.OpenCountry:
		desk.OpenCountry(s.At)
	case paint.OpenForming:
		desk.OpenForming(origins.Way(s.At))
	case paint.AboutOriginStone:
		desk.AboutOriginStone()
	case paint.CountryOnMap:
		size := p.Geometry().Origins.Closer.Size()
		desk.CountryOnMap(size.X, size.Y)
	}
}

// originsMapTap answers a tap on a map: a mark opens its place, one of several shows them
// larger and any other spot is brought to the middle, closer (FR-102).
func (a *pages) originsMapTap(p Painter, at image.Point) {
	desk, chart := a.desk, application.OriginsChart{}
	v := desk.Page().Origins.View
	switch v {
	case application.PlacesOfStone:
		chart = desk.TheStoneOrigins().Chart
	case application.OnePlace:
		chart = desk.ThePlace().Chart
	case application.CloserMap:
		chart = desk.TheMap().Chart
	default:
		chart = desk.TheWorld().Chart
	}
	places, spot := p.OriginsTapped(v, chart, at)
	switch {
	case v == application.OnePlace && len(places) == 1 && places[0].Key == desk.Page().Origins.Place:
		desk.PlaceNearer(1)
	case len(places) == 1:
		desk.OpenPlaceNamed(places[0].Key)
	case len(places) > 1:
		size := p.Geometry().Origins.Closer.Size()
		desk.Part(places, size.X, size.Y)
	case v == application.CloserMap:
		desk.MapTo(spot)
	default:
		desk.SeeCloser(spot)
	}
}
