package paint

import (
	"image"
	"math"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkgem/internal/application"
	"inkgem/internal/domain/optics"
	"inkgem/internal/ui/layout"
	"inkgem/internal/ui/theme"
)

// What a tap on a page of light asks for.
const (
	SeeLight   atlas.Act = LightActs + iota // the page
	SendLight                               // 1 for into the stone, 0 for out of it
	TurnLight                               // so many steps of the angle
	ShiftLight                              // so many steps of the wavelength
	ResetLight
	CutLight   // the same stone, cut
	PickLight  // the stone's place in the list
	SplitLight // to the two rays
	LessTwo    // of what the arrows of those pages change
	MoreTwo
	PickTwo  // the stone's place in the atlas
	SeePlain // 1 for a stone that splits no light, 0 for one that does
	ResetTwo
)

var (
	toOneRay   = atlas.Button{Label: "One ray", Act: SeeLight, At: int(application.OneRay)}
	toThrown   = atlas.Button{Label: "Thrown back", Act: SeeLight, At: int(application.ThrownBack)}
	toByColour = atlas.Button{Label: "By colour", Act: SeeLight, At: int(application.ByColour)}
	toCutStone = atlas.Button{Label: "A cut stone", Act: CutLight}
)

// Light draws one ray meeting the surface of a stone, the page the subject opens on
// (FR-040, FR-041).
func (p *Painter) Light(h worded.Head, of application.RayPage) atlas.Drawn {
	const into, out = 1, 0
	s, at := p.head(h), p.g.Light.Ray
	s.surface(at, of)
	s.titled(of.Title, at.Title, titlePx)
	s.choice(at.Ways[0], "Into the stone", of.Into, SendLight, into)
	s.choice(at.Ways[1], "Out of the stone", !of.Into, SendLight, out)
	s.stepper(at.Steppers[0], of.Angle, asks{TurnLight, -1}, asks{TurnLight, 1})
	s.stepper(at.Steppers[1], of.Wave, asks{ShiftLight, -1}, asks{ShiftLight, 1})
	s.figured(of.Rows, at.Rows)
	s.told(of.Words+" "+of.Whose, at.Words)
	s.buttons(at.Buttons, toThrown, toByColour, atlas.Button{Label: "Two rays", Act: SplitLight}, toCutStone, atlas.Button{Label: "Reset", Act: ResetLight})
	return s.Finish(h)
}

// surface draws the ray with what goes on and what is thrown back.
func (s *sheet) surface(at layout.Ray, of application.RayPage) {
	const (
		edge, dash, upright     = 4, 14, 3
		inside, under, over     = 24, 58, 26 // from the box to the words in it
		nameStep, nameFree      = 50, 60
		full, least, part       = 20, 4, 0.46 // the widths of a ray; how long one is, of the box's sides
		outer, sayPx, overRay   = 150, atlas.SmallPx, 60
		surfaceWide, halfAcross = 3, 2
	)
	box, col := at.Box, theme.Lit
	stone := box
	stone.Min.Y = at.Surface
	s.Panel(box, 0, edge, theme.White, theme.Black)
	s.Panel(stone, 0, edge, theme.Stone, theme.Black)
	mid := point{float64(box.Min.X + box.Dx()/halfAcross), float64(at.Surface)}
	for _, y := range []int{box.Min.Y, at.Surface} { // in halves, so that both end at the box
		to := at.Surface
		if y == at.Surface {
			to = box.Max.Y
		}
		s.Dashed([]point{{mid[0], float64(y)}, {mid[0], float64(to)}}, upright, atlas.Dashes{On: dash, Off: dash}, theme.Black)
	}
	left, right := box.Min.X+inside, box.Max.X-inside
	s.Label("Air", image.Pt(left, box.Min.Y+under), box.Dx()/halfAcross, atlas.FigurePx, canvas.SansBold, canvas.Start)
	name := s.Broken(of.Stone, box.Dx()/halfAcross-inside-nameFree, atlas.FigurePx, canvas.SansBold)
	for i, line := range name {
		s.Label(line, image.Pt(left, box.Max.Y-over-(len(name)-1-i)*nameStep), box.Dx()/halfAcross-inside, atlas.FigurePx, canvas.SansBold, canvas.Start)
	}
	if !of.Held {
		s.Haloed(of.Rows[0].Value, image.Pt(right, box.Min.Y+under), sayPx, canvas.SansBold, canvas.End)
		return
	}
	long := part * float64(min(box.Dx(), box.Dy()))
	// from is where a ray at an angle is a length from the middle: side is −1 for the left, up 1 for the air.
	from := func(angle optics.Degrees, side, up, long float64) point {
		sin, cos := math.Sincos(angle.Radians())
		return point{mid[0] + side*long*sin, mid[1] - up*long*cos}
	}
	near := -1.0 // the side of the surface the light comes from
	if of.Into {
		near = 1
	}
	// Each says its share over its end; in the stone it stands at the box's foot.
	say := func(words string, up float64, end point) {
		y := box.Max.Y - over
		if up > 0 {
			y = max(box.Min.Y+under, int(end[1])-overRay)
		}
		s.Label(words, image.Pt(right, y), box.Dx()/halfAcross-inside, sayPx, canvas.SansBold, canvas.End)
	}
	back := from(of.Arriving, 1, near, long)
	s.ray(from(of.Arriving, -1, near, long), mid, full, col)
	if goes := of.Meeting.On.Unpolarised; goes > 0 {
		on := from(of.Meeting.Angle, 1, -near, long)
		s.ray(mid, on, max(least, full*goes), col)
		s.arc(mid, of.Meeting.Angle, 1, -near, outer, of.Leaves)
		say(of.Goes, -near, on)
	} else {
		say(of.Goes, -near, from(optics.Flat, 1, -near, long))
	}
	s.dashedRay(mid, back, max(least, full*of.Meeting.Thrown.Unpolarised), thrown, col)
	say(of.Thrown, near, back)
	s.arc(mid, of.Arriving, -1, near, float64(at.Inner), of.Arrives)
}

// arc marks an angle from the upright and says it: within it where there is room, else past
// the ray.
func (s *sheet) arc(mid point, angle optics.Degrees, side, up, radius float64, says string) {
	const (
		wide, pieces     = 4, 40
		out, free, apart = 47, 52, 82 // from the arc to the words, half of them and a ray beside them
		half             = 2
	)
	if angle <= 0 {
		return
	}
	at := func(a optics.Degrees, r float64) point {
		sin, cos := math.Sincos(a.Radians())
		return point{mid[0] + side*r*sin, mid[1] - up*r*cos}
	}
	var line []point
	for i := range pieces + 1 {
		line = append(line, at(angle*optics.Degrees(i)/pieces, radius))
	}
	screens.Strokes(s.Canvas, theme.Black, wide, line)
	words := angle / half
	if r := radius + out; r*math.Sin(words.Radians()) < free {
		words = angle + optics.InDegrees(math.Asin(apart/r))
	}
	p := at(words, radius+out)
	s.Haloed(says, image.Pt(int(p[0]), int(p[1])+screens.LabelDrop(atlas.SmallPx)), atlas.SmallPx, canvas.SansBold, canvas.Middle)
}

// LightStones draws the list of stones, one chosen or up to three.
func (p *Painter) LightStones(h worded.Head, of application.Stones) atlas.Drawn {
	return p.stones(h, of, PickLight, toOneRay, toThrown, toByColour, toCutStone)
}

// spread are where the hues of white light leave the tile's drawing, the least
// bent first.
var spread = []point{{136, -177}, {170, -162}, {202, -144}, {229, -123}, {251, -100}, {269, -75}, {281, -48}}

// lightTile draws white light spread into its hues as it leaves a stone.
func (s *sheet) lightTile(r image.Rectangle, _ application.LightTile) {
	const edge, white, hue, rim = 4, 14, 9, 13
	s.Panel(r, 0, edge, theme.White, theme.Black)
	stone := r
	stone.Min.Y += r.Dy() / 2
	s.Panel(stone, 0, edge, theme.Stone, theme.Black)
	on, from := s.about(r), point{-150, 190}
	on.ray(from, point{}, white, theme.Black)
	for i, to := range spread {
		screens.Strokes(on.Canvas, theme.Black, rim, []point{{}, to})
		screens.Strokes(on.Canvas, theme.Hues[i], hue, []point{{}, to})
	}
}
