package shot

import (
	"slices"

	"inkgem/internal/application"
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
