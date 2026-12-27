package speed

import (
	"slices"

	"remarkablepro-common/ui/atlas"

	"inkgem/internal/application"
	"inkgem/internal/domain/gems"
	"inkgem/internal/ui/paint"
)

// originPages are the pages of the origins with the gemstones of the most places and the most
// countries.
func originPages(d *application.Desk) []page {
	stone := func(id string, then ...func()) func() {
		return func() {
			d.OpenOriginOf(slices.IndexFunc(d.Stones.Stones, func(s gems.Stone) bool { return s.ID == id }))
			for _, do := range then {
				do()
			}
		}
	}
	see := func(v application.OriginsView) func() { return func() { d.SeeOrigins(v) } }
	places := func(p *paint.Painter) atlas.Drawn { return p.OriginsStone(d.Head(), d.TheStoneOrigins()) }
	alone := func(p *paint.Painter) atlas.Drawn { return p.OriginsMap(d.Head(), d.TheMap()) }
	listed := func(p *paint.Painter) atlas.Drawn { return p.OriginsList(d.Head(), d.TheOriginsList(), 0) }
	said := func(p *paint.Painter) atlas.Drawn { return p.OriginsSaid(d.Head(), d.TheOriginsSaid(), 0) }
	return []page{
		{"origins", func() { d.Show(application.Origins); d.SeeOrigins(application.WorldOfPlaces) }, func(p *paint.Painter) atlas.Drawn { return p.OriginsWorld(d.Head(), d.TheWorld()) }},
		{"origins-closer", d.Closer, alone},
		{"origins-diamond", stone("diamond"), places},
		{"origins-citrine", stone("citrine"), places},
		{"origins-diamond-closer", stone("diamond", d.Closer), alone},
		{"origins-diamond-said", stone("diamond", see(application.StoneSaid)), said},
		{"origins-place", func() { d.OpenPlaceNamed("mogok") }, func(p *paint.Painter) atlas.Drawn { return p.OriginsPlace(d.Head(), d.ThePlace()) }},
		{"origins-forming", see(application.HowTheyForm), func(p *paint.Painter) atlas.Drawn { return p.OriginsWays(d.Head(), d.TheNineWays()) }},
		{"origins-forming-said", see(application.EveryWaySaid), said},
		{"origins-by-country", see(application.OriginsByCountry), listed},
		{"origins-any-place", see(application.AnyPlace), listed},
	}
}
