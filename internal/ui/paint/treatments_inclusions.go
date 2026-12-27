package paint

import (
	"fmt"
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkgem/internal/application"
)

func placeOf(at, of int) string { return fmt.Sprintf("%d of %d", at+1, of) }

// Inclusions draws the kinds that have photographs of their own (FR-107).
func (p *Painter) Inclusions(h worded.Head, of []application.KindCard) atlas.Drawn {
	const foot, nameUp, countUp, countPx = 96, 54, 14, 32
	s, boxes := p.head(h), p.g.Treatments.Kinds
	var all []application.Likeness
	var shots []image.Rectangle
	for i, k := range of {
		r := boxes[i]
		r.Max.Y -= foot
		all, shots = append(all, k.Likeness), append(shots, r)
	}
	p.shown(s, true, all, shots...)
	for i, k := range of {
		r := boxes[i]
		s.Outline(shots[i], photoEdge, inkOf)
		mid := r.Min.X + r.Dx()/2
		s.Shrunk(k.Name, image.Pt(mid, r.Max.Y-nameUp), r.Dx(), canvas.SansBold, canvas.Middle, atlas.SmallPx, atlas.LeastPx)
		s.Label(k.Count, image.Pt(mid, r.Max.Y-countUp), r.Dx(), countPx, canvas.Sans, canvas.Middle)
		s.Spot(r, OpenInclusion, k.At)
	}
	s.turned(0)
	return s.Finish(h)
}

// carded draws what shows some kinds: a photograph of its own fills its place in a frame, a
// stone that stands for one is shown whole.
func (p *Painter) carded(s *sheet, of []application.KindCard, at []image.Rectangle) {
	for _, own := range []bool{true, false} {
		var some []application.Likeness
		var shots []image.Rectangle
		for i, k := range of {
			if (k.Of == "") == own {
				some, shots = append(some, k.Likeness), append(shots, at[i])
			}
		}
		p.shown(s, own, some, shots...)
	}
	for i, k := range of {
		if k.Of == "" {
			s.Outline(at[i], photoEdge, inkOf)
		}
	}
}

// MoreInclusions draws the others, each beside the stone it is known from, by its name.
func (p *Painter) MoreInclusions(h worded.Head, of []application.KindCard) atlas.Drawn {
	const (
		inside, wideShot, tallShot = 12, 300, 230
		under, underUp, underPx    = 54, 18, 32
		aside, right               = 22, 16
		nameDown, wordsDown, up    = 50, 60, 14
		step                       = 38
	)
	s, boxes, wide := p.head(h), p.g.Without(len(of)), tallShot
	if p.g.Wide() {
		wide = wideShot
	}
	shots := make([]image.Rectangle, len(of))
	for i, k := range of {
		r := boxes[i]
		s.Card(r)
		shot := r.Inset(inside)
		shot.Max.X = shot.Min.X + wide
		if k.Of != "" {
			s.Shrunk(k.Of, image.Pt(shot.Min.X+wide/2, r.Max.Y-underUp), wide, canvas.Sans, canvas.Middle, underPx, atlas.LeastPx)
			shot.Max.Y = r.Max.Y - under
		}
		shots[i] = shot
	}
	p.carded(s, of, shots)
	for i, k := range of {
		r := boxes[i]
		x := r.Min.X + inside + wide + aside
		s.Shrunk(k.Name, image.Pt(x, r.Min.Y+nameDown), r.Max.X-x-right, canvas.SansBold, canvas.Start, atlas.LabelPx, atlas.LeastPx)
		s.sentences(k.Words, image.Rect(x, r.Min.Y+wordsDown, r.Max.X-right, r.Max.Y-up), captionPx, step)
		s.Spot(r, OpenInclusion, k.At)
	}
	s.turned(1)
	return s.Finish(h)
}

// turned draws the arrows between the two lists of inclusions with which it is.
func (s *sheet) turned(at int) {
	const lists, arrow, gap, place, down = 2, 110, 16, 354, 62
	strip := s.g.Along(1)[0]
	earlier, later := atlas.Ends(strip, arrow)
	s.Arrow(earlier, -1, at > 0, atlas.Move, -1)
	s.Arrow(later, 1, at < lists-1, atlas.Move, 1)
	back := strip
	back.Min.X, back.Max.X = earlier.Max.X+gap, later.Min.X-gap-place
	s.Pressed([]image.Rectangle{back}, sees(happened, application.WhatHappened))
	s.Label(placeOf(at, lists), image.Pt((back.Max.X+later.Min.X)/2, strip.Min.Y+down), place, atlas.LabelPx, canvas.SansBold, canvas.Middle)
}

// Inclusion draws one kind: a photograph as large as the page has room for, two more beside
// what is said of it and its stones (FR-107). A tap on a small one makes it the large one.
func (p *Painter) Inclusion(h worded.Head, of application.KindPage, says string) atlas.Drawn {
	const wideStep, tallStep = 48, 50
	s, at := p.head(h), p.g.Inclusion(max(1, len(of.Shots)), len(of.Stones))
	if len(of.Shots) == 0 {
		p.shown(s, false, []application.Likeness{of.Shown}, at.Shots[0])
		s.Outline(at.Shots[0], photoEdge, inkOf)
		s.Para(of.Of, image.Pt(at.Captions[0].X, at.Captions[0].TitleY), at.Captions[0].Room, 2, captionPx, captionStep)
	}
	for i := range min(len(of.Shots), len(at.Shots)) {
		p.framed(s, of.Shots[i].Likeness, at.Shots[i])
		s.captioned(of.Shots[i], at.Captions[i])
		if i > 0 {
			s.Spot(at.Shots[i], ShowPicture, of.Shots[i].At)
		}
	}
	s.onward(of.Shots, at.Shots)
	px, step := atlas.KeyPx, wideStep
	if !p.g.Wide() {
		px, step = atlas.SmallPx, tallStep
	}
	s.sentences(of.Parts[0].Words, at.Words, px, step)
	if of.Said = "Said of"; p.g.Wide() {
		of.Said = "Stones of which this is said"
	}
	p.saidOf(s, of, at.Stones)
	s.Stepped([]atlas.Button{sees("All inclusions", application.AllInclusions)}, says)
	return s.Finish(h)
}
