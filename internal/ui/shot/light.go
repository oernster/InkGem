package shot

import (
	"slices"

	"inkgem/internal/application"
	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/optics"
	"inkgem/internal/ui/paint"
)

// light are the pages of what a stone does to light: those of the approved drawings, then
// sapphire past its critical angle, quartz with the light going in (FR-041, FR-046) and
// stones whose records do not reach every colour (FR-044).
func light(add adds, p *paint.Painter, d *application.Desk) {
	const past, slanting = 40, 50
	d.Show(application.Light)
	add("light", p.Light(d.Head(), d.TheLight()))
	d.SeeLight(application.ThrownBack)
	add("light-thrown-back", p.ThrownBack(d.Head(), d.TheThrownBack()))
	d.SeeLight(application.ByColour)
	add("light-by-colour", p.ByColour(d.Head(), d.TheByColour()))
	d.SeeLight(application.ColourStones)
	add("light-stones", p.LightStones(d.Head(), d.TheLightStones()))
	for _, key := range []string{"ruby", "rutile", "moissanite"} {
		d.PickLight(slices.IndexFunc(d.Optics.Stones, func(s optics.Stone) bool { return s.Key == key }))
	}
	d.SeeLight(application.ByColour)
	add("light-not-measured", p.ByColour(d.Head(), d.TheByColour()))

	opened := int(d.Page().Light.Angle)
	d.LightIn("sapphire-colourless")
	d.TurnLight(past - opened)
	add("light-sapphire", p.Light(d.Head(), d.TheLight()))
	d.LightIn("quartz")
	d.SendLight(true)
	d.TurnLight(slanting - past)
	add("light-quartz", p.Light(d.Head(), d.TheLight()))
}

// lightTwo are the pages of the two rays: those of the approved drawings, then a stone on a
// slant, one with three indices (FR-113), one that splits nothing and the list.
func lightTwo(add adds, p *paint.Painter, d *application.Desk) {
	const slanted = 5
	d.SplitLight()
	d.PickTwo(inAtlas(d, "calcite"))
	add("two-rays", p.TwoRays(d.Head(), d.TheTwoRays()))
	d.SeeLight(application.SeenDouble)
	add("seen-double", p.Doubled(d.Head(), d.TheDoubled()))
	d.SeeLight(application.Polarisers)
	add("polarisers", p.Polarisers(d.Head(), d.ThePolarisers()))
	d.SeePlain(true)
	add("polarisers-dark", p.Polarisers(d.Head(), d.ThePolarisers()))
	d.SeeLight(application.TwoRays)
	d.MoveTwo(application.TwoSlant, slanted)
	add("two-rays-slanted", p.TwoRays(d.Head(), d.TheTwoRays()))
	d.PickTwo(inAtlas(d, "topaz"))
	add("two-rays-topaz", p.TwoRays(d.Head(), d.TheTwoRays()))
	d.SeeLight(application.TwoStones)
	add("two-stones", p.Held(d.Head(), d.TheTwoStones(), 0, paint.PickTwo, paint.TwoButtons...))
}

func inAtlas(d *application.Desk, id string) int {
	return slices.IndexFunc(d.Stones.Stones, func(s gems.Stone) bool { return s.ID == id })
}
