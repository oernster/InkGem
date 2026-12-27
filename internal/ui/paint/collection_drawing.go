package paint

import (
	"image"
	"image/color"
	"sync"

	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/scrawl"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
	"remarkablepro-common/ui/writing"

	"inkgem/internal/application"
	"inkgem/internal/domain/collection"
	"inkgem/internal/domain/gems"
	"inkgem/internal/ui/layout"

	own "inkgem/internal/ui/theme"
)

// stone draws a stone's face about at, by pixels to the millimetre, else as large as room holds:
// it answers whether it was too large. The edge is within its size, so that what is drawn is as
// long as the stone is.
func (s *sheet) stone(of application.Face, at image.Point, room image.Point, by float64) (smaller bool) {
	const edge, inner, table, facets = 4, 3, .56, 8
	if fits := min(float64(room.X)/of.Across, float64(room.Y)/of.Down); fits < by {
		by, smaller = fits, true
	}
	wide, tall := of.Across*by, of.Down*by
	points := of.Shape.Outline()
	placed := func(wide, tall float64) (out [][2]float64) {
		for _, p := range points {
			out = append(out, [2]float64{float64(at.X) + p[0]*wide/2, float64(at.Y) + p[1]*tall/2})
		}
		return out
	}
	if of.Shape == collection.NotKnown { // the box it fits in and no more
		line := placed(wide-edge, tall-edge)
		screens.Dashed(s.Canvas, append(line, line[0]), edge, screens.Dashes{On: 18, Off: 12}, theme.Black)
		return smaller
	}
	out := placed(wide, tall)
	s.Polygon(out, theme.Black)
	if min(wide, tall) <= edge+edge {
		return smaller // no larger than its own edge
	}
	var col color.Color = theme.White
	if look, has := own.Look(of.Colour); has {
		col = look
	}
	s.Polygon(placed(wide-edge-edge, tall-edge-edge), col)
	if !of.Shape.Faceted() {
		return smaller
	}
	within, cut, line := placed(wide-edge, tall-edge), placed(wide*table, tall*table), color.Color(theme.Black)
	if col == color.Color(theme.Black) {
		line = theme.White // on a black stone
	}
	for i := 0; i < len(out); i += max(1, len(out)/facets) {
		s.Line(within[i][0], within[i][1], cut[i][0], cut[i][1], inner, line)
	}
	s.Polygon(cut, theme.White)
	screens.Strokes(s.Canvas, theme.Black, inner, append(cut, cut[0]))
	return smaller
}

// measuredStone draws a stone at life size and beside that as large as there is room for, with
// how long and how wide it is.
func (s *sheet) measuredStone(at layout.OneStone, of application.Face) {
	const (
		up                           = 24 // from the middle of the drawing
		beside, over, aside, inside  = 250, 170, 90, 40
		capDown, off, tick, line     = 60, 36, 14, 4
		saysDown, saysAside, sayDrop = 46, 10, 14
	)
	r := at.Drawing
	s.Card(r)
	if !of.Known {
		s.Word("Its length and its width draw it here at life size.", r)
		return
	}
	y := r.Min.Y + r.Dy()/2
	small := image.Pt(r.Min.X+at.Half/2, y-up)
	caption := "Life size"
	if s.stone(of, small, image.Pt(at.Half-inside, r.Dy()-over), layout.PerMM) {
		caption = "Drawn smaller"
	}
	foot := min(int(of.Down*layout.PerMM), r.Dy()-over) / 2
	s.Label(caption, image.Pt(small.X, max(y+capDown, small.Y+foot+capDown)), at.Half, atlas.KeyPx, canvas.SansBold, canvas.Middle)

	room := image.Pt(r.Dx()-at.Half-beside, r.Dy()-over)
	by := min(float64(room.X)/of.Across, float64(room.Y)/of.Down)
	middle := image.Pt(r.Min.X+at.Half+(r.Dx()-at.Half)/2-aside, y-up)
	s.stone(of, middle, room, by)
	left, right := float64(middle.X)-of.Across*by/2, float64(middle.X)+of.Across*by/2
	top, end := float64(middle.Y)-of.Down*by/2, float64(middle.Y)+of.Down*by/2
	under, side := end+off, right+off
	for _, l := range [][4]float64{
		{left, under, right, under}, {left, under - tick, left, under + tick}, {right, under - tick, right, under + tick},
		{side, top, side, end}, {side - tick, top, side + tick, top}, {side - tick, end, side + tick, end},
	} {
		s.Line(l[0], l[1], l[2], l[3], line, theme.Black)
	}
	s.Label(of.AcrossSays, image.Pt(middle.X, int(under)+saysDown), r.Dx()-at.Half, atlas.KeyPx, canvas.SansBold, canvas.Middle)
	x := int(side) + saysAside
	s.Shrunk(of.DownSays, image.Pt(x, middle.Y+sayDrop), r.Max.X-x, canvas.SansBold, canvas.Start, linePx, atlas.LeastPx)
}

// tileName is a name as a pen wrote it, for the subject's tile.
var tileName = sync.OnceValue(func() []ink.Stroke {
	const x, y = 100, 400
	n := notebook.NewKit(nil, nil, nil).Jot(nil)
	scrawl.Says(n, "big green one", x, y)
	return n.Strokes()
})

// collectionTile draws a stone with the name its owner gave it: beneath it, else beside it where
// the tile is broad.
func (p *Painter) collectionTile(s *sheet, r image.Rectangle, _ application.CollectionTile) {
	const across, down, words, apart, broad = 9.1, 7.2, 3, 12, 2
	art, name := r, r
	if r.Dx() > r.Dy()*broad {
		art.Max.X = r.Min.X + r.Dx()/words
		name.Min.X = art.Max.X + apart
	} else {
		art.Max.Y -= r.Dy() / words
		name.Min.Y = art.Max.Y + apart
	}
	face := application.Face{Shape: collection.Octagon, Across: across, Down: down, Colour: gems.Green}
	s.stone(face, art.Min.Add(art.Size().Div(2)), art.Size(), float64(r.Dx()))
	writing.Small(s.Img, tileName(), ink.Whole, name, 1, true)
}
