package paint

import (
	"image"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkgem/internal/application"
	"inkgem/internal/domain/origins"
	"inkgem/internal/ui/theme"
)

// callOut writes the names of the places on a map beside their marks and those of the countries
// in view where each has room.
func (s *sheet) callOut(m drawnMap, of []origins.Group) {
	const ownPx, px, inside = atlas.SmallPx, atlas.LeastPx, 6
	w := writer{sheet: s, room: m.r.Inset(inside)}
	takes := func(x, y float64, half int) {
		at := image.Pt(int(x), int(y))
		w.taken = append(w.taken, image.Rectangle{Min: at, Max: at}.Inset(-half))
	}
	for _, g := range of {
		if len(g.Of) > 1 {
			takes(g.X, g.Y, several+2)
			continue
		}
		takes(g.X, g.Y, otherMark+2)
	}
	if m.Of != nil {
		x, y := m.at(*m.Of.At)
		takes(x, y, ownMark+2)
		w.beside(m.Of.Name, x, y, ownPx, ownMark+14, canvas.SansBold)
	}
	for _, g := range of {
		if len(g.Of) == 1 {
			w.beside(m.Places[g.Of[0]].Name, g.X, g.Y, px, otherMark+10, canvas.Sans)
		}
	}
	w.countries(m)
}

// writer puts words on a map clear of each other and of the marks.
type writer struct {
	*sheet
	room  image.Rectangle
	taken []image.Rectangle
}

func (w *writer) free(r image.Rectangle) bool {
	if !r.In(w.room) {
		return false
	}
	for _, t := range w.taken {
		if r.Overlaps(t) {
			return false
		}
	}
	return true
}

// beside writes a name by its mark on white, off to a side, over it or under it; nowhere where
// none has room.
func (w *writer) beside(name string, atX, atY float64, px, off int, st canvas.Style) {
	const up, down, edge = 0.78, 0.24, 4
	wide := w.WidthOf(name, px, st)
	x, y := int(atX), int(atY)
	middle := min(max(x-wide/2, w.room.Min.X+edge), w.room.Max.X-edge-wide)
	low, high := y+px*4/10, y+off+px*8/10 // the baselines beside it and under it
	for _, at := range []image.Point{
		{x + off, low}, {x - off - wide, low}, {middle, y - off - edge}, {middle, high},
		{x + off, y + px}, {x + off, y - px/3}, {x - off - wide, y + px}, {x - off - wide, y - px/3},
	} {
		box := image.Rect(at.X-edge, at.Y-int(up*float64(px)), at.X+wide+edge, at.Y+int(down*float64(px)))
		if !w.free(box) {
			continue
		}
		w.taken = append(w.taken, box)
		w.Fill(box, theme.White)
		w.Say(name, at, px, st, theme.Black, canvas.Start)
		return
	}
}

// countries writes the names of the countries in view, each wholly on its own land.
func (w *writer) countries(m drawnMap) {
	const px, step, up, down, side = atlas.LeastPx, 24, 30, 12, 6
	seen := m.view.Box()
	var all []*origins.Country
	for i := range m.Countries {
		if seen.Meets(m.Countries[i].Box) {
			all = append(all, &m.Countries[i])
		}
	}
	// Words are measured one at a time: what a font has measured is kept.
	wide := make([]int, len(all))
	for i, c := range all {
		wide[i] = w.StyledWidth(origins.Short(c.Name), px, canvas.SerifItalic) + side + side
	}
	places := make([][]image.Rectangle, len(all)) // where each may stand, the nearest to the middle first
	canvas.Together(len(all), func(i int) {
		places[i] = m.onLand(all[i], image.Pt(wide[i], up+down), w.room, step)
	})
	for i, c := range all {
		for _, r := range places[i] {
			if w.free(r) {
				w.taken = append(w.taken, r)
				if m.Shades[c.Name] == application.WithoutPlace { // no words over the lines
					w.Fill(r, theme.White)
				}
				w.StyledText(origins.Short(c.Name), r.Min.X+side, r.Max.Y-down, px, canvas.SerifItalic, theme.Black, canvas.Start)
				break
			}
		}
	}
}

// onLand are the boxes of a size within room that lie on a country, the nearest to the middle of
// room first.
func (m drawnMap) onLand(c *origins.Country, size image.Point, room image.Rectangle, step int) (out []image.Rectangle) {
	const across, tallest = 8, 2 // how many spots along a box are looked at
	on := func(x, y int) bool {
		e, n := m.view.Place(float64(x-m.r.Min.X), float64(y-m.r.Min.Y)).Units()
		return m.Rings.Holds(c.Land, e, n)
	}
	mid := room.Min.Add(room.Max).Div(2)
	most := max(room.Dx(), room.Dy()) / step
	try := func(x, y int) {
		r := image.Rectangle{Min: image.Pt(x-size.X/2, y-size.Y/2)}
		r.Max = r.Min.Add(size)
		if !r.In(room) || !on(x, y) {
			return
		}
		for i := range across + 1 {
			for j := range tallest + 1 {
				if !on(r.Min.X+i*size.X/across, r.Min.Y+j*size.Y/tallest) {
					return
				}
			}
		}
		out = append(out, r)
	}
	const enough = 12
	for ring := 0; ring <= most && len(out) < enough; ring++ {
		for i := -ring; i <= ring; i++ {
			for j := -ring; j <= ring; j++ {
				if max(i, -i, j, -j) == ring {
					try(mid.X+i*step, mid.Y+j*step)
				}
			}
		}
	}
	return out
}
