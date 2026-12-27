package shot

import (
	"slices"

	"inkgem/internal/application"
	"inkgem/internal/domain/gems"
	"inkgem/internal/ui/paint"
)

// origins are the pages about origins: the four of the approved drawings, a gemstone with no
// place, a closer map, a list and what the articles say.
func origins(add adds, p *paint.Painter, d *application.Desk) {
	stone := func(id string) {
		d.OpenOriginOf(slices.IndexFunc(d.Stones.Stones, func(s gems.Stone) bool { return s.ID == id }))
	}
	d.Show(application.Origins)
	add("origins", p.OriginsWorld(d.Head(), d.TheWorld()))
	stone("amethyst")
	add("origins-stone", p.OriginsStone(d.Head(), d.TheStoneOrigins()))
	d.Closer()
	add("origins-closer", p.OriginsMap(d.Head(), d.TheMap()))
	stone("rose-quartz")
	add("origins-not-known", p.OriginsStone(d.Head(), d.TheStoneOrigins()))
	d.OpenPlaceNamed("mogok")
	add("origins-place", p.OriginsPlace(d.Head(), d.ThePlace()))
	d.SeeOrigins(application.HowTheyForm)
	add("origins-forming", p.OriginsWays(d.Head(), d.TheNineWays()))
	d.SeeOrigins(application.OriginsByStone)
	add("origins-by-stone", p.OriginsList(d.Head(), d.TheOriginsList(), 0))
	d.SeeOrigins(application.PlaceSaid)
	add("origins-said", p.OriginsSaid(d.Head(), d.TheOriginsSaid(), 0))
}
