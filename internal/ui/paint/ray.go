package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"

	"inkgem/internal/ui/theme"
)

type point = [2]float64

// ray draws a ray of light as wide as its strength with an arrow on its way.
func (s *sheet) ray(from, to point, wide float64, col color.Color) {
	screens.Strokes(s.Canvas, col, wide, []point{from, to})
	s.pointer(from, to, wide, col)
}

// thrown are the dashes of light that a surface throws back.
var thrown = atlas.Dashes{On: 26, Off: 14}

// dashedRay is ray in dashes, further apart the wider it is, since each has round ends.
func (s *sheet) dashedRay(from, to point, wide float64, d atlas.Dashes, col color.Color) {
	d.Off += wide
	s.Dashed([]point{from, to}, wide, d, col)
	s.pointer(from, to, wide, col)
}

// pointer is the arrow of a ray; one too short for it has none.
func (s *sheet) pointer(from, to point, wide float64, col color.Color) {
	const (
		along         = 0.62 // where the arrow's tip is
		long, half    = 4, 1.6
		least, rimmed = 8, 2
	)
	x, y := to[0]-from[0], to[1]-from[1]
	far := math.Hypot(x, y)
	back, side := long*max(wide, least), half*max(wide, least)
	if far < back {
		return
	}
	x, y = x/far, y/far
	tip := point{from[0] + along*far*x, from[1] + along*far*y}
	head := []point{
		tip, {tip[0] - back*x + side*y, tip[1] - back*y - side*x}, {tip[0] - back*x - side*y, tip[1] - back*y + side*x}, tip,
	}
	s.Polygon(head, col)
	screens.Strokes(s.Canvas, theme.Black, rimmed, head)
}

// within is as much of the way from a place in r to another as lies in r.
func within(r image.Rectangle, from, to point) point {
	part := 1.0
	for i, edge := range [2][2]int{{r.Min.X, r.Max.X}, {r.Min.Y, r.Max.Y}} {
		if way := to[i] - from[i]; way < 0 {
			part = min(part, (float64(edge[0])-from[i])/way)
		} else if way > 0 {
			part = min(part, (float64(edge[1])-from[i])/way)
		}
	}
	part = max(0, part)
	return point{from[0] + part*(to[0]-from[0]), from[1] + part*(to[1]-from[1])}
}
