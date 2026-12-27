package paint

import (
	"image"
	"image/color"
	"math"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkgem/internal/application"
	"inkgem/internal/ui/layout"
	"inkgem/internal/ui/theme"
)

// The way the second image of the letter stands from the first, right and up, as in the table.
const (
	twiceRight, twiceUp = 0.8, 0.6
	letter              = "A"
)

// Doubled draws what is seen twice: a photograph beside the same worked out, a round zircon
// through its table and the stones by how far apart they set the two (FR-111).
func (p *Painter) Doubled(h worded.Head, of application.DoubledPage) atlas.Drawn {
	const (
		captionPx, more, frame = atlas.AxisPx, 120, 3
		inside, down, up       = 20, 46, 20
		headPx, saysPx         = 36, 36
	)
	s, at := p.head(h), p.g.Doubled
	s.Photographs(p.photographs, false, true, atlas.Shown{Key: of.Photo.Key, Held: of.Photo.Photographed, Box: at.Photo.Inset(frame)})
	s.Outline(at.Photo, frame, theme.Black)
	s.Label(of.Caption, at.Caption, at.Photo.Dx()+more, captionPx, canvas.Sans, canvas.Start)
	s.Card(at.Worked)
	s.Label(of.Worked, at.Worked.Min.Add(image.Pt(inside, down)), at.Worked.Dx(), headPx, canvas.SansBold, canvas.Start)
	p.letterTwice(s, at, of.Shift)
	s.InTwo(of.Says, image.Pt(at.Worked.Min.X+at.Worked.Dx()/2, at.Worked.Max.Y-up-saysPx/2), at.Worked.Dx()-up, saysPx, canvas.Sans, canvas.Middle)
	s.Card(at.Table)
	p.tableTwice(s, at.Table, of.Table)
	s.ofTable(at, of.Told)
	s.titled(of.Title, at.Title, titlePx)
	s.steppers(at.Slots, of.Steppers, LessTwo, MoreTwo)
	s.Barred(at.Head, of.Heading)
	for i, row := range of.Ranked {
		c := at.Columns[i/at.Each]
		s.apartRow(c, c.TitleY+at.Step*(i%at.Each), row)
	}
	s.buttons(at.Buttons, toTwoRays, toPolarisers, anotherTwo, resetTwo)
	return s.Finish(h)
}

// apartRow is one stone of the ranking with its bar.
func (s *sheet) apartRow(c atlas.Column, y int, row application.ApartRow) {
	const px, name, up, high, value, least, edge = atlas.AxisPx, 340, 25, 28, 210, 4, 2
	s.Shrunk(row.Name, image.Pt(c.X, y), name-10, canvas.Sans, canvas.Start, px, atlas.LeastPx)
	col := theme.Known
	if row.On {
		col = theme.Shifted
	}
	long := max(least, int(math.Round(row.Share*float64(c.Room-name-value))))
	s.Panel(image.Rect(c.X+name, y-up, c.X+name+long, y-up+high), 0, edge, col, theme.Black)
	s.Label(row.Apart, image.Pt(c.X+c.Room, y), value, px, canvas.SansBold, canvas.End)
}

// ofTable tells of the zircon beside its drawing.
func (s *sheet) ofTable(at layout.Doubled, told []string) {
	const (
		headPx, headStep, headDown = 42, 50, 4
		px, step, most             = 36, 46, 6
		quotePx, quoteStep, quoted = 34, 44, 14
		smallPx                    = 32
	)
	c := at.Told
	y := c.TitleY
	for _, l := range s.Broken(told[0], c.Room, headPx, canvas.SansBold) {
		s.Label(l, image.Pt(c.X, y), c.Room, headPx, canvas.SansBold, canvas.Start)
		y += headStep
	}
	y = s.Para(told[1], image.Pt(c.X, y+headDown), c.Room, most, px, step)
	c.TitleY = y + quoted
	y = s.italic(told[2], layout.Told{Column: c, Lines: most, Px: quotePx, Step: quoteStep})
	s.Label(told[3], image.Pt(c.X, y), c.Room, smallPx, canvas.Sans, canvas.Start)
}

// letterTwice draws the letter seen through a piece of the stone, its edges as in the
// photograph beside it.
func (p *Painter) letterTwice(s *sheet, at layout.Doubled, shift float64) {
	const (
		scale               = 26 // to a millimetre
		wide, high          = 1.02, 0.95
		up, aside, drop, of = 10, 12, 80, 2
		edge                = 5
	)
	mid := point{float64(at.Worked.Min.X + at.Worked.Dx()/of), float64(at.Worked.Min.Y + at.Worked.Dy()/of - up)}
	var rhomb []point
	for _, corner := range []float64{0, 78, 180, 258} {
		sin, cos := math.Sincos(corner * math.Pi / 180)
		rhomb = append(rhomb, point{mid[0] + float64(at.Rhomb)*wide*cos, mid[1] + float64(at.Rhomb)*high*sin})
	}
	p.twice(s, rhomb, func(c canvas.Canvas, image int) {
		by := float64(image) * shift * scale
		c.StyledText(letter, int(math.Round(mid[0]-aside+by*twiceRight)), int(math.Round(mid[1]+drop-by*twiceUp)), at.Letter, canvas.SerifBold, theme.Black, canvas.Middle)
	})
	screens.Strokes(s.Canvas, theme.Black, edge, closed(rhomb))
}

// tableTwice draws the back of a round stone through its table.
func (p *Painter) tableTwice(s *sheet, r image.Rectangle, of application.SeenTwice) {
	const free, line, edge, half = 40, 6, 5, 2
	size := float64(min(r.Dx(), r.Dy())-free) / half
	put := func(at [2]float64) point {
		return point{float64(r.Min.X+r.Dx()/half) + at[0]*size, float64(r.Min.Y+r.Dy()/half) - at[1]*size}
	}
	var outline []point
	for _, corner := range of.Outline {
		outline = append(outline, put(corner))
	}
	p.twice(s, outline, func(c canvas.Canvas, image int) {
		for _, e := range of.Images[image] {
			screens.Strokes(c, theme.Black, line, []point{put(e[0]), put(e[1])})
		}
	})
	screens.Strokes(s.Canvas, theme.Black, edge, closed(outline))
}

// twice lays two images of a drawing over each other inside an outline: darkest where both are
// dark. draw is asked for each in black.
func (p *Painter) twice(s *sheet, inside []point, draw func(c canvas.Canvas, image int)) {
	box := image.Rectangle{Min: image.Pt(math.MaxInt32, math.MaxInt32)}
	for _, c := range inside {
		box.Min = image.Pt(min(box.Min.X, int(c[0])), min(box.Min.Y, int(c[1])))
		box.Max = image.Pt(max(box.Max.X, int(math.Ceil(c[0]))), max(box.Max.Y, int(math.Ceil(c[1]))))
	}
	const outline = 2
	var of [outline + 1]canvas.Canvas // the two images, then the place they are seen in
	for i := range of {
		of[i] = canvas.New(p.fonts, box.Dx(), box.Dy()).Within(1, image.Point{}.Sub(box.Min))
		if i == outline {
			of[i].Polygon(inside, theme.Black)
		} else {
			draw(of[i], i)
		}
	}
	covers := func(i, x, y int) float64 { return float64(of[i].Img.RGBAAt(x, y).A) / math.MaxUint8 }
	s.Paint(box, func(x, y float64) (color.RGBA, bool) {
		px, py := int(x)-box.Min.X, int(y)-box.Min.Y
		return theme.Seen(covers(0, px, py), covers(1, px, py)), covers(outline, px, py) > 0
	})
}
