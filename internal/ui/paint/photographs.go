package paint

import (
	"image"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/ui/album"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkgem/internal/application"
)

// Pictures reads the photographs by the keys of their stones: the whole one or the small one
// for a list.
type Pictures struct {
	Read func(key string, small bool) (image.Image, error)
	Log  logging.Logger
}

// How many are held ready: some pages of small ones and few of the large.
const (
	smallHeld = 60
	wholeHeld = 3
)

type wanted = album.Want[string]

// Showing is p with photographs to show; they are read when they are first shown.
func (p *Painter) Showing(from Pictures) *Painter {
	of := func(small bool) func(string) (image.Image, error) {
		return func(key string) (image.Image, error) { return from.Read(key, small) }
	}
	p.whole, p.small = album.New(of(false), wholeHeld, from.Log), album.New(of(true), smallHeld, from.Log)
	return p
}

// What is said of a drawing in a photograph's place and of a photograph that cannot be read.
const (
	noPicture = "This picture cannot be shown."
	marked    = "Schematic"
)

// likenesses draws what shows each stone in its place: its photograph, else how it is built
// or the word for what it is (FR-021). fills cuts a photograph to the shape of its place.
func (s *sheet) likenesses(from *album.Album[string], of []application.Likeness, boxes []image.Rectangle, fills bool) {
	var page []wanted
	for i, l := range of {
		if l.Photographed && from != nil {
			page = append(page, wanted{Key: l.Key, Room: boxes[i].Size(), Fills: fills})
		}
	}
	shown := map[string]image.Image{}
	if from != nil {
		for i, img := range from.All(page) {
			shown[page[i].Key] = img
		}
	}
	for i, l := range of {
		switch img := shown[l.Key]; {
		case img != nil:
			s.Middled(img, boxes[i])
		case l.Photographed:
			s.word(noPicture, boxes[i])
		default:
			s.unphotographed(l, boxes[i])
		}
	}
}

// unphotographed draws how a stone is built, marked where no structure of it is held; else the
// word for what it is.
func (s *sheet) unphotographed(l application.Likeness, r image.Rectangle) {
	const word, up = 40, 8 // what the mark takes at the foot of r and how far over that it is
	if !l.Crystal.Crystal {
		s.word(l.Word, r)
		return
	}
	in := r
	if in.Max.Y -= word; DrawCrystal(s.Canvas, in, l.Crystal) {
		s.Label(marked, image.Pt(r.Min.X+r.Dx()/2, r.Max.Y-up), r.Dx(), atlas.LeastPx, canvas.Sans, canvas.Middle)
	}
}

// word draws a few words in the middle of r.
func (s *sheet) word(words string, r image.Rectangle) {
	const px, step, inside = atlas.SmallPx, 50, 16
	lines := s.Broken(words, r.Dx()-inside-inside, px, canvas.Sans)
	y := r.Min.Y + r.Dy()/2 - (len(lines)-1)*step/2 + screens.LabelDrop(px)
	for _, l := range lines {
		s.Label(l, image.Pt(r.Min.X+r.Dx()/2, y), r.Dx(), px, canvas.Sans, canvas.Middle)
		y += step
	}
}

// tiled draws tiles, each a gemstone's likeness over its name, that ask for act.
func (p *Painter) tiled(s *sheet, of []application.GemstoneTile, boxes []image.Rectangle, px int, act atlas.Act) {
	const inside, words, edge = 10, 74, 8
	likenesses, places := make([]application.Likeness, len(of)), make([]image.Rectangle, len(of))
	for i, tile := range of {
		likenesses[i], places[i] = tile.Likeness, boxes[i].Inset(inside)
		places[i].Max.Y = boxes[i].Max.Y - words
		s.card(boxes[i])
	}
	s.likenesses(p.small, likenesses, places, true)
	for i, tile := range of {
		r := boxes[i]
		s.inTwo(tile.Name, image.Pt(r.Min.X+r.Dx()/2, r.Max.Y-words/2), r.Dx()-edge, px, canvas.SansBold, canvas.Middle)
		if tile.On {
			s.Ringed(r)
		} else {
			s.Spot(r, act, tile.At)
		}
	}
}

// credited draws a photograph's box with its likeness over the line that credits it.
func (p *Painter) credited(s *sheet, of application.Likeness, credit string, r image.Rectangle) {
	const inside, step, under, to = 14, 36, 10, 6 // to is from a picture to its credit
	s.card(r)
	in := r.Inset(inside)
	lines := s.Broken(credit, in.Dx(), smallest, canvas.Sans)
	in.Max.Y -= len(lines)*step + to
	for i, l := range lines {
		s.Label(l, image.Pt(in.Min.X, in.Max.Y+to+(i+1)*step-under), in.Dx(), smallest, canvas.Sans, canvas.Start)
	}
	s.likenesses(p.whole, []application.Likeness{of}, []image.Rectangle{in}, false)
}

// gemstonesTile draws four gemstones on the subject's tile and mineralsTile the one stone.
func (p *Painter) gemstonesTile(s *sheet, r image.Rectangle, of application.GemstonesTile) {
	const across, down, apart = 2, 2, 12
	s.likenesses(p.small, of.Of[:], atlas.Grid(r, across, down, apart), true)
}

func (p *Painter) mineralsTile(s *sheet, r image.Rectangle, of application.MineralsTile) {
	s.likenesses(p.whole, []application.Likeness{of.Of}, []image.Rectangle{r}, true)
}
