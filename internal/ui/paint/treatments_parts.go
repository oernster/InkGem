package paint

import (
	"fmt"
	"image"
	"slices"
	"strings"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkgem/internal/application"
	"inkgem/internal/ui/theme"
)

// inkOf is the colour of a frame round a photograph.
var inkOf = theme.Black

func allOf(n int) string { return fmt.Sprintf(allStones, n) }

// captioned draws what a photograph shows with who made it, the first smaller where their place
// does not hold them.
func (s *sheet) captioned(of application.Shot, at atlas.Passage) {
	const up, smaller = 2, captionPx - atlas.LeastPx
	broken := func(words string, px int) (lines int, wide bool) {
		all := s.Broken(words, at.Room, px, canvas.Sans)
		return len(all), slices.ContainsFunc(all, func(l string) bool { return s.WidthOf(l, px, canvas.Sans) > at.Room })
	}
	by := s.apart(of.Credit, at.Room)
	less := 0
	for ; less < smaller; less++ {
		words, long := broken(of.Words, captionPx-less)
		credit, longer := broken(by, atlas.LeastPx)
		if !long && !longer && at.TitleY+words*(captionStep-less)-up+(credit-1)*creditStep <= at.Foot {
			break
		}
	}
	px, step := captionPx-less, captionStep-less
	y := s.Para(of.Words, image.Pt(at.X, at.TitleY), at.Room, 1+max(0, at.Foot-at.TitleY)/step, px, step) - up
	px, step = atlas.LeastPx, creditStep
	s.Para(by, image.Pt(at.X, y), at.Room, 1+max(0, at.Foot-y)/step, px, step)
}

// apart is a credit in which a name of joined words that is wider than room goes on to
// another line before a capital letter.
func (s *sheet) apart(credit string, room int) string {
	words := strings.Fields(credit)
	for i, w := range words {
		if s.WidthOf(w, atlas.LeastPx, canvas.Sans) <= room {
			continue
		}
		for at := len(w) - 1; at > 0; at-- {
			if w[at] >= 'A' && w[at] <= 'Z' && s.WidthOf(w[:at], atlas.LeastPx, canvas.Sans) <= room {
				words[i] = w[:at] + " " + w[at:]
				break
			}
		}
	}
	return strings.Join(words, " ")
}

// buttoned draws stones as buttons, each with its photograph.
func (p *Painter) buttoned(s *sheet, of []application.GemstoneTile, boxes []image.Rectangle, act atlas.Act) {
	const inside, side, gap = 8, 10, 8
	var all []application.Likeness
	var shots []image.Rectangle
	for i, tile := range of {
		r := boxes[i]
		s.Card(r)
		all = append(all, tile.Likeness)
		shots = append(shots, image.Rect(r.Min.X+inside, r.Min.Y+inside, r.Min.X+inside+r.Dy()-side, r.Max.Y-inside))
	}
	p.shown(s, false, all, shots...)
	for i, tile := range of {
		r := boxes[i]
		x := shots[i].Max.X + gap + inside
		s.InTwo(tile.Name, image.Pt(x, r.Min.Y+r.Dy()/2), r.Max.X-x-gap, atlas.KeyPx, canvas.SansBold, canvas.Start)
		s.Spot(r, act, tile.At)
	}
}

// named draws stones as photographs over their names, as large as their places.
func (p *Painter) named(s *sheet, of []application.GemstoneTile, boxes []image.Rectangle) {
	const inside, foot, footTwo, side, px, up, most = 10, 56, 92, 20, 36, 4, 220
	var all []application.Likeness
	var shots []image.Rectangle
	for i, tile := range of {
		r := boxes[i]
		s.Card(r)
		words := foot
		if s.WidthOf(tile.Name, px, canvas.SansBold) > r.Dx()-side {
			words = footTwo
		}
		shot := r.Inset(inside)
		shot.Max.Y = r.Max.Y - words - up
		all, shots = append(all, tile.Likeness), append(shots, shot)
	}
	p.shown(s, false, all, shots...)
	for i, tile := range of {
		r := boxes[i]
		s.InTwo(tile.Name, image.Pt(r.Min.X+r.Dx()/2, (shots[i].Max.Y+r.Max.Y)/2), r.Dx()-side, px, canvas.SansBold, canvas.Middle)
		s.Spot(r, OpenTreated, tile.At)
	}
}

// spoken draws sentences under their headings: the first of each, then more while there is
// room. Where not even those have it, the last headings are left to the article.
func (s *sheet) spoken(parts []application.WordsPart, r image.Rectangle) {
	const (
		px, step, lessPx, lessStep = 36, 46, 34, 43
		bar, first, after, apart   = atlas.HeadBar, 102, 22, 10 // from a heading's top to its words; between sentences
		up, most                   = 28, 40                     // what a line's own height gives back; the most that is spread
	)
	size, line := px, step
	cost := func(words string) int { return len(s.Broken(words, r.Dx(), size, canvas.Sans))*line + apart }
	need := func() (n int) {
		for _, part := range parts {
			n += first - up + after + cost(part.Words[0])
		}
		return n
	}
	if need() > r.Dy() {
		size, line = lessPx, lessStep
	}
	for need() > r.Dy() && len(parts) > 1 {
		parts = parts[:len(parts)-1]
	}
	room := r.Dy() - need()
	kept := make([]int, len(parts))
	for turn := 0; turn < len(parts)*most; turn++ { // a sentence of each in turn
		i := turn % len(parts)
		if n := kept[i] + 1; turn >= len(parts) && n == turn/len(parts) && n < len(parts[i].Words) && cost(parts[i].Words[n]) <= room {
			room -= cost(parts[i].Words[n])
			kept[i] = n
		}
	}
	spare, y := min(max(0, room)/len(parts), most), r.Min.Y
	for i, part := range parts {
		s.Barred(image.Rect(r.Min.X, y, r.Max.X, y+bar), part.Title)
		y += first
		for _, words := range part.Words[:kept[i]+1] {
			y = s.Para(words, image.Pt(r.Min.X, y), r.Dx(), 1+(r.Max.Y-y)/line, size, line) + apart
		}
		y += after - up + spare
	}
}

// sentences draws whole sentences one after another while r has room for them; the first is drawn
// smaller where it has none.
func (s *sheet) sentences(words []string, r image.Rectangle, px, step int) {
	const down, apart = 36, 14
	deep := func(w string) int { return (len(s.Broken(w, r.Dx(), px, canvas.Sans)) - 1) * step }
	y := r.Min.Y + down
	for y+deep(words[0]) > r.Max.Y && px > atlas.LeastPx {
		px, step = px-1, step-1
	}
	for i, w := range words {
		if i > 0 && y+deep(w) > r.Max.Y {
			return
		}
		y = s.Para(w, image.Pt(r.Min.X, y), r.Dx(), 1+(r.Max.Y-y)/step, px, step) + apart
	}
}
