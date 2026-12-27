package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkgem/internal/application"
	"inkgem/internal/ui/layout"
)

// What a tap on a page of the treatments asks for.
const (
	SeeTreatments atlas.Act = TreatmentsActs + iota // the view At
	OpenTreatment                                   // the one in place At of the list
	OpenWay
	OpenInclusion
	OpenTreated // the stone in place At of the atlas's
	OpenStandIns
	ShowPicture // the photograph At first
	ItsStones
	ItsOwnPage
)

// The buttons that several of the pages have.
const (
	happened    = "What happened to a stone"
	byStone     = "By stone"
	grownOrNot  = "Grown or imitated?"
	allStones   = "All %d stones"
	nameLeast   = 34 // the least a thing's name on a card may be
	photoEdge   = 4
	captionPx   = 34
	captionStep = 42
	creditStep  = 38
)

func sees(label string, v application.TreatmentsView) atlas.Button {
	return atlas.Button{Label: label, Act: SeeTreatments, At: int(v)}
}

// treatmentsTile draws the subject's tile: a photograph that fills it.
func (p *Painter) treatmentsTile(s *sheet, r image.Rectangle, of application.TreatmentsTile) {
	p.framed(s, of.Of, r)
}

// framed draws a photograph that fills r in its frame.
func (p *Painter) framed(s *sheet, of application.Likeness, r image.Rectangle) {
	p.shown(s, true, []application.Likeness{of}, r)
	s.Outline(r, photoEdge, inkOf)
}

// shown draws what shows some things in their places; a photograph is read small where that
// is as large as the place.
func (p *Painter) shown(s *sheet, fills bool, of []application.Likeness, at ...image.Rectangle) {
	const smallWide, smallTall = 640, 480
	small := true
	shown := make([]atlas.Shown, len(of))
	for i, l := range of {
		shown[i] = s.likeness(l, at[i])
		small = small && at[i].Dx() <= smallWide && at[i].Dy() <= smallTall
	}
	s.Photographs(p.photographs, small, fills, shown...)
}

// WhatHappened draws the page the subject opens on: its four parts.
func (p *Painter) WhatHappened(h worded.Head, of application.HappenedPage) atlas.Drawn {
	const (
		over                    = 10 // from the next line of the words up to the parts
		inside, aside, right    = 14, 24, 60
		wideShare, tallShare    = 54, 43 // of a part's width to its photograph
		whole                   = 100
		namePx, nameDown        = 60, 100
		lineDown, lineStep      = 64, 52
		countDown, countPx, gap = 26, 36, 46
		lines, countLines       = 3, 2
	)
	s, at := p.head(h), p.g.Treatments.Opening
	y := s.Para(of.Words, image.Pt(at.X, at.TitleY), at.Room, at.Lines, at.Px, at.Step)
	boxes, share := p.g.Quarters(y-over), tallShare
	if p.g.Wide() {
		share = wideShare
	}
	var all []application.Likeness
	var shots []image.Rectangle
	for i, part := range of.Parts {
		r := boxes[i]
		s.Card(r)
		shot := r.Inset(inside)
		shot.Max.X = r.Min.X + r.Dx()*share/whole
		all, shots = append(all, part.Likeness), append(shots, shot)
	}
	p.shown(s, true, all, shots...)
	views := [len(of.Parts)]application.TreatmentsView{application.AllTreatments, application.AllWays, application.StandIns, application.AllInclusions}
	for i, part := range of.Parts {
		r := boxes[i]
		s.Outline(shots[i], photoEdge, inkOf)
		x, room := shots[i].Max.X+aside, r.Max.X-shots[i].Max.X-right
		s.Shrunk(part.Name, image.Pt(x, r.Min.Y+nameDown), room, canvas.SansBold, canvas.Start, namePx, nameLeast)
		end := s.Para(part.Line, image.Pt(x, r.Min.Y+nameDown+lineDown), room, lines, atlas.SmallPx, lineStep)
		s.Para(part.Count, image.Pt(x, end+countDown), room, countLines, countPx, gap)
		s.Spot(r, SeeTreatments, int(views[i]))
	}
	s.Pressed(p.g.Along(2), sees(byStone, application.ByStone), sees(grownOrNot, application.GrownOrImitated))
	return s.Finish(h)
}

// Treatments draws the list of all of them (FR-082).
func (p *Painter) Treatments(h worded.Head, of []application.KindCard) atlas.Drawn {
	const (
		inside, top, most, foot = 14, 84, 210, 90
		nameDown, side, beside  = 56, 16, 32
		lineDown, lines         = 112, 5
		countDown               = 8
	)
	s, boxes := p.head(h), p.g.Treatments.Cards
	shots := make([]image.Rectangle, len(of))
	for i := range of {
		r := boxes[i]
		s.Card(r)
		square := min(r.Dy()-foot, most)
		shots[i] = image.Rect(r.Min.X+inside, r.Min.Y+top, r.Min.X+inside+square, r.Min.Y+top+square-inside)
	}
	p.carded(s, of, shots)
	for i, c := range of {
		r := boxes[i]
		s.Shrunk(c.Name, image.Pt(r.Min.X+side, r.Min.Y+nameDown), r.Dx()-side-side, canvas.SansBold, canvas.Start, atlas.LongPx, nameLeast)
		x := shots[i].Max.X + beside - inside
		y := s.Para(c.Line, image.Pt(x, r.Min.Y+lineDown), r.Max.X-x-side, lines, captionPx, captionStep)
		s.Label(c.Count, image.Pt(x, y+countDown), r.Max.X-x-side, captionPx, canvas.SansBold, canvas.Start)
		s.Spot(r, OpenTreatment, c.At)
	}
	s.Pressed(p.g.Along(2), sees(happened, application.WhatHappened), sees(byStone, application.ByStone))
	return s.Finish(h)
}

// Treatment draws one treatment (FR-082). says is what came of asking for its article.
func (p *Painter) Treatment(h worded.Head, of application.KindPage, says string) atlas.Drawn {
	s, at := p.head(h), p.g.Treatment(len(of.Shots), len(of.Stones))
	for i, shot := range of.Shots {
		p.framed(s, shot.Likeness, at.Shots[i])
		s.captioned(shot, at.Captions[i])
	}
	p.saidOf(s, of, at.Stones)
	s.spoken(of.Parts, at.Words)
	s.Stepped([]atlas.Button{sees("All treatments", application.AllTreatments)}, says)
	return s.Finish(h)
}

// StonesList draws a page of a list of stones, each of which asks for act.
func (p *Painter) StonesList(h worded.Head, of application.StonesList, page int, act atlas.Act) atlas.Drawn {
	s, boxes := p.head(h), p.g.StoneList()
	turn := atlas.PlaceIn(len(of.Of), len(boxes), page, of.Chosen)
	p.buttoned(s, of.Of[turn.From:turn.To], boxes, act)
	back := sees(happened, application.WhatHappened)
	if of.Kind != "" {
		back = atlas.Button{Label: of.Kind, Act: atlas.Go, At: atlas.NavFirst}
	}
	s.Turning(turn, back)
	return s.Finish(h)
}

// saidOf draws the stones that something is said of,
// each a button to all that is told of it. What has no room is behind the last.
func (p *Painter) saidOf(s *sheet, of application.KindPage, at layout.Stones) {
	s.Barred(at.Bar, of.Said)
	if at.Tiles {
		p.named(s, of.Stones, at.Boxes)
		return
	}
	some := of.Stones
	if len(some) > len(at.Boxes) {
		last := len(at.Boxes) - 1
		some = some[:last]
		s.Choice(at.Boxes[last], allOf(len(of.Stones)), false, ItsStones, 0)
	}
	p.buttoned(s, some, at.Boxes, OpenTreated)
}
