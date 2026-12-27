package paint

import (
	"image"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkgem/internal/application"
)

// Showing is p with photographs to show; they are read when they are first shown.
func (p *Painter) Showing(from atlas.Pictures) *Painter {
	p.photographs = atlas.NewPhotographs(from)
	return p
}

// marked is what is said of a drawing in a photograph's place.
const marked = "Schematic"

// likeness is what shows a stone in r: its photograph, else how it is built or the word for
// what it is (FR-021).
func (s *sheet) likeness(l application.Likeness, r image.Rectangle) atlas.Shown {
	return atlas.Shown{Key: l.Key, Held: l.Photographed, Box: r, Otherwise: func(r image.Rectangle) { s.unphotographed(l, r) }}
}

// unphotographed draws how a stone is built, marked where no structure of it is held; else the
// word for what it is.
func (s *sheet) unphotographed(l application.Likeness, r image.Rectangle) {
	const word, up = 40, 8 // what the mark takes at the foot of r and how far over that it is
	if !l.Crystal.Crystal {
		s.Word(l.Word, r)
		return
	}
	in := r
	if in.Max.Y -= word; DrawCrystal(s.Canvas, in, l.Crystal) {
		s.Label(marked, image.Pt(r.Min.X+r.Dx()/2, r.Max.Y-up), r.Dx(), atlas.LeastPx, canvas.Sans, canvas.Middle)
	}
}

// tiled draws tiles, each a gemstone's likeness over its name, that ask for act.
func (p *Painter) tiled(s *sheet, of []application.GemstoneTile, boxes []image.Rectangle, px int, act atlas.Act) {
	const inside, words, edge = 10, 74, 8
	shown := make([]atlas.Shown, len(of))
	for i, tile := range of {
		place := boxes[i].Inset(inside)
		place.Max.Y = boxes[i].Max.Y - words
		shown[i] = s.likeness(tile.Likeness, place)
		s.Card(boxes[i])
	}
	s.Photographs(p.photographs, true, true, shown...)
	for i, tile := range of {
		r := boxes[i]
		s.InTwo(tile.Name, image.Pt(r.Min.X+r.Dx()/2, r.Max.Y-words/2), r.Dx()-edge, px, canvas.SansBold, canvas.Middle)
		if tile.On {
			s.Ringed(r)
		} else {
			s.Spot(r, act, tile.At)
		}
	}
}

// credited draws a photograph's box with its likeness over the line that credits it.
func (p *Painter) credited(s *sheet, of application.Likeness, credit string, r image.Rectangle) {
	s.Credited(p.photographs, s.likeness(of, r), credit, r)
}

// gemstonesTile draws four gemstones on the subject's tile and mineralsTile the one stone.
func (p *Painter) gemstonesTile(s *sheet, r image.Rectangle, of application.GemstonesTile) {
	const four, apart = 4, 12
	across, down := 2, 2
	if r.Dx() > r.Dy()*2 {
		across, down = four, 1
	}
	var shown []atlas.Shown
	for i, box := range atlas.Grid(r, across, down, apart) {
		shown = append(shown, s.likeness(of.Of[i], box))
	}
	s.Photographs(p.photographs, true, true, shown...)
}

func (p *Painter) mineralsTile(s *sheet, r image.Rectangle, of application.MineralsTile) {
	s.Photographs(p.photographs, false, true, s.likeness(of.Of, r))
}
