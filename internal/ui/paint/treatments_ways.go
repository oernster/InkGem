package paint

import (
	"cmp"
	"image"
	"slices"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkgem/internal/application"
	"inkgem/internal/ui/layout"
	"inkgem/internal/ui/theme"
)

// Ways draws every way of growing a stone, with the stones never grown (FR-105).
func (p *Painter) Ways(h worded.Head, of application.WaysPage) atlas.Drawn {
	const (
		side, foot, top, under     = 60, 146, 20, 68 // of a wide page's cards
		tallFoot, tallSide, tallUp = 150, 20, 16
		lineDown, lines, lineStep  = 70, 4, 43
		aside, right               = 20, 16
		nameSide, countDown        = 24, 46
	)
	s, boxes := p.head(h), p.g.Treatments.Ways
	for i, way := range of.Ways {
		r := boxes[i]
		s.Card(r)
		square := min(r.Dx()-side, r.Dy()-foot)
		at, name := image.Pt(r.Min.X+(r.Dx()-square)/2, r.Min.Y+top), r.Min.Y+square+under
		if !p.g.Wide() {
			square = r.Dy() - tallFoot
			at, name = r.Min.Add(image.Pt(tallSide, tallUp)), r.Max.Y-under
			x := at.X + square + aside
			s.Para(way.Line, image.Pt(x, r.Min.Y+lineDown), r.Max.X-x-right, lines, captionPx, lineStep)
		}
		waysDrawn[way.Drawn](s.sketched(at.X, at.Y, square))
		mid := r.Min.X + r.Dx()/2
		s.Shrunk(way.Name, image.Pt(mid, name), r.Dx()-nameSide, canvas.SansBold, canvas.Middle, atlas.LabelPx, atlas.LeastPx)
		s.Label(way.Count, image.Pt(mid, name+countDown), r.Dx()-nameSide, captionPx, canvas.Sans, canvas.Middle)
		s.Spot(r, OpenWay, way.At)
	}
	p.never(s, of, boxes[len(of.Ways)])
	s.Pressed(p.g.Along(3), sees(happened, application.WhatHappened), sees(grownOrNot, application.GrownOrImitated), sees(byStone, application.ByStone))
	return s.Finish(h)
}

// never draws the stones never grown, each a button to what is told of it.
func (p *Painter) never(s *sheet, of application.WaysPage, r image.Rectangle) {
	const (
		side, titleDown, down      = 20, 62, 84
		share, whole, foot, tall   = 72, 100, 210, 150
		nameDown, namePx, wordsLow = 42, 36, 96
		lines                      = 3
	)
	s.Card(r)
	s.Label("Never grown", image.Pt(r.Min.X+side, r.Min.Y+titleDown), r.Dx()-side-side, atlas.LabelPx, canvas.SansBold, canvas.Start)
	places := atlas.Grid(image.Rect(r.Min.X+side, r.Min.Y+down, r.Max.X-side, r.Max.Y), len(of.Never), 1, side)
	high := tall
	if p.g.Wide() {
		high = min(places[0].Dx()*share/whole, r.Dy()-foot)
	}
	var all []application.Likeness
	for i, stone := range of.Never {
		places[i].Max.Y = places[i].Min.Y + high
		all = append(all, stone.Likeness)
	}
	p.shown(s, false, all, places...)
	for i, stone := range of.Never {
		at := places[i]
		s.Label(stone.Name, image.Pt(at.Min.X+at.Dx()/2, at.Max.Y+nameDown), at.Dx(), namePx, canvas.Sans, canvas.Middle)
		at.Max.Y += nameDown + side/2
		s.Spot(at, OpenTreated, stone.At)
	}
	s.Para(of.Words, image.Pt(r.Min.X+side, places[0].Max.Y+wordsLow), r.Dx()-side-side, lines, captionPx, captionStep)
}

// Way draws one way of growing a stone, as its drawing with the names of its parts and in
// words (FR-105).
func (p *Painter) Way(h worded.Head, of application.KindPage, says string) atlas.Drawn {
	const inside, aside, right = 10, 60, 14 // the drawing in its box; from it to the names; right of those
	s, at := p.head(h), p.g.Way(len(of.Shots), len(of.Stones))
	s.Panel(at.Drawing, 0, photoEdge, theme.White, theme.Black)
	size := at.Drawing.Dy() - 2*layout.WayInside
	k := s.sketched(at.Drawing.Min.X+inside, at.Drawing.Min.Y+layout.WayInside, size)
	x := at.Drawing.Min.X + inside + size + aside
	s.parted(k, waysDrawn[of.Drawn](k), x, at.Drawing.Max.X-x-right)
	p.saidOf(s, of, at.Stones)
	for i, r := range at.Shots {
		p.framed(s, of.Shots[i].Likeness, r)
		s.captioned(of.Shots[i], at.Captions[i])
	}
	s.onward(of.Shots, at.Shots)
	s.spoken(of.Parts, at.Words)
	s.Stepped([]atlas.Button{sees("All ways", application.AllWays)}, says)
	return s.Finish(h)
}

// onward draws which photograph is the first of how many on it, where there are more than are
// shown; a tap on it puts the next one there.
func (s *sheet) onward(of []application.Shot, at []image.Rectangle) {
	const wide = 170
	if len(of) <= len(at) {
		return
	}
	r := at[0]
	r.Min.X, r.Max.Y = r.Max.X-wide, r.Min.Y+atlas.LeadTall
	s.Choice(r, placeOf(of[0].At, len(of)), false, ShowPicture, of[1].At)
}

// parted names the parts of a drawing in a column beside it, each joined to its part by a line.
func (s *sheet) parted(k sketch, parts []part, x, room int) {
	const (
		px, step, own             = 36, 43, 27 // own is a name's height beside its lines
		highest, beyond, gap      = 6, 101, 14
		halo, line, spot, spotOut = 9, 3, 6, 8
		drop                      = 13 // from the middle of a line of words to its baseline
		tries                     = 400
	)
	slices.SortStableFunc(parts, func(a, b part) int { return cmp.Compare(a.at[1], b.at[1]) })
	lines, ys, deep := make([][]string, len(parts)), make([]float64, len(parts)), make([]float64, len(parts))
	for i, p := range parts {
		lines[i] = s.Broken(p.words, room, px, canvas.Sans)
		ys[i] = k.at(xy{0, max(p.at[1], highest)})[1]
		deep[i] = float64(own + len(lines[i])*step)
	}
	for range tries { // names that would touch are moved apart
		for i := range len(ys) - 1 {
			if gap := (deep[i] + deep[i+1]) / 2; ys[i+1]-ys[i] < gap {
				by := (gap - ys[i+1] + ys[i]) / 2
				ys[i], ys[i+1] = ys[i]-by, ys[i+1]+by
			}
		}
	}
	for i, p := range parts {
		at := k.at(p.at)
		way := []xy{at, {k.at(xy{beyond, 0})[0], ys[i]}, {float64(x - gap), ys[i]}}
		screens.Strokes(s.Canvas, theme.White, halo, way)
		screens.Strokes(s.Canvas, theme.Black, line, way)
		s.Disc(at[0], at[1], spotOut, theme.White)
		s.Disc(at[0], at[1], spot, theme.Black)
		top := int(ys[i]) + drop - (len(lines[i])-1)*step/2
		for j, l := range lines[i] {
			s.Label(l, image.Pt(x, top+j*step), room, px, canvas.Sans, canvas.Start)
		}
	}
}
