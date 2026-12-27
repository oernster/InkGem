package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkgem/internal/application"
	"inkgem/internal/ui/theme"
)

// StandIns draws what stands in for a stone, each on the scales of the stone itself (FR-106).
func (p *Painter) StandIns(h worded.Head, of application.StandInsPage) atlas.Drawn {
	const (
		aside, side, namePx, nameLow = 20, 4, 52, 36
		nameDown, markDown           = 70, 122
		titleDown, ownDown, ownPx    = 44, 96, 38
	)
	s, at := p.head(h), p.g.Treatments.Copies
	p.shown(s, false, []application.Likeness{of.Of.Likeness}, at.Photo)
	x, top := at.Photo.Max.X+aside, at.Rows.Min.X
	room := top + at.Named - x - side
	y := at.Scales[0].Min.Y
	if s.WidthOf(of.Of.Name, nameLow, canvas.SansBold) <= room {
		s.Shrunk(of.Of.Name, image.Pt(x, y+nameDown), room, canvas.SansBold, canvas.Start, namePx, nameLow)
	} else {
		s.InTwo(of.Of.Name, image.Pt(x, y+nameDown/2+side), room, namePx, canvas.SansBold, canvas.Start)
	}
	if of.Marked != "" {
		s.Label(of.Marked, image.Pt(x, y+markDown), room, captionPx, canvas.Sans, canvas.Start)
	}
	for i, scale := range of.Scales {
		box := at.Scales[i]
		s.Label(scale.Title, image.Pt(box.Min.X, y+titleDown), box.Dx(), atlas.SmallPx, canvas.SansBold, canvas.Start)
		s.Label(scale.Own.Text, image.Pt(box.Min.X, y+ownDown), box.Dx(), ownPx, canvas.Sans, canvas.Start)
		s.axis(scale.Ticks, box.Min.X, at.Room, box.Max.Y)
	}
	p.copied(s, of)
	s.Pressed(s.Between(3), sees("Other stones", application.ImitatedStones), sees(grownOrNot, application.GrownOrImitated), sees("What the articles say", application.ArticlesSay))
	return s.Finish(h)
}

// axis draws a scale over y; none without marks.
func (s *sheet) axis(ticks []application.Tick, x, room, y int) {
	const thick, high, up = 4, 12, 20
	if len(ticks) == 0 {
		return
	}
	s.Fill(image.Rect(x, y-thick/2, x+room, y+thick/2), theme.Black)
	for _, t := range ticks {
		at := x + int(t.At*float64(room))
		s.Fill(image.Rect(at-thick/2, y-high, at+thick/2, y), theme.Black)
		s.Say(t.Label, image.Pt(at, y-up), atlas.LeastPx, canvas.Sans, theme.Black, canvas.Middle)
	}
}

// copied draws the rows: a photograph where one is held, the name and both figures.
func (p *Painter) copied(s *sheet, of application.StandInsPage) {
	const (
		photo, air, gap         = 110, 12, 16
		ownLeast, least, half   = 6, 9, 15 // half of how wide a mark is at the least and of how tall
		wideText, wideDown      = 34, 12
		tallText, tallUp        = 36, 14
		edge, middle, markInset = 4, 2, 2
	)
	at := p.g.Treatments.Copies
	high := min(at.Rows.Dy()/len(of.Rows), at.Tallest)
	var all []application.Likeness
	var shots []image.Rectangle
	for i, row := range of.Rows {
		y := at.Rows.Min.Y + high*i
		s.Ruled(at.Rows.Min.X, at.Rows.Max.X, y+high-1)
		if row.Held {
			all, shots = append(all, row.Likeness), append(shots, image.Rect(at.Rows.Min.X, y+edge, at.Rows.Min.X+photo, y+edge+high-air))
		}
		x := at.Rows.Min.X + photo + gap
		s.InTwo(row.Name, image.Pt(x, y+high/2), at.Named-photo-gap, atlas.KeyPx, canvas.SansBold, canvas.Start)
		for j, figure := range row.Figures {
			box := at.Scales[j]
			low, foot := y, y+high-middle
			if at.Figures {
				s.Label(figure.Text, image.Pt(box.Max.X, y+high/2+wideDown), box.Dx()-at.Room, wideText, canvas.Sans, canvas.End)
			} else {
				low += high / middle
				s.Label(figure.Text, image.Pt(box.Min.X, low-tallUp), box.Dx(), tallText, canvas.Sans, canvas.Start)
			}
			along := func(r application.Reach, least int) (from, to int) {
				from, to = box.Min.X+int(r.From*float64(at.Room)), box.Min.X+int(r.To*float64(at.Room))
				if to-from < least+least {
					mid := (from + to) / 2
					return mid - least, mid + least
				}
				return from, to
			}
			if own := of.Scales[j].Own; own.Known {
				from, to := along(own, ownLeast)
				s.Fill(image.Rect(from, low, to, foot), theme.Itself)
			}
			if figure.Known {
				from, to := along(figure, least)
				mid := (low + foot) / middle
				s.Panel(image.Rect(from-markInset, mid-half, to+markInset, mid+half), 0, edge, theme.Copied, theme.Black)
			}
		}
	}
	p.shown(s, false, all, shots...)
}

// ArticlesSay draws a page of the sentences that say so.
func (p *Painter) ArticlesSay(h worded.Head, of []worded.Group, page int) atlas.Drawn {
	s := p.head(h)
	turn := s.Sheets(of, p.g.Treatments.Said, p.g.End(), page)
	s.Turning(turn, sees("The figures", application.StandIns))
	return s.Finish(h)
}

// Apart draws what is grown beside what is copied (FR-106).
func (p *Painter) Apart(h worded.Head, of application.ApartPage) atlas.Drawn {
	const (
		wordsPx, wordsStep, lines = 38, 49, 7
		down, wordsDown, aside    = 66, 104, 30
		captionUp                 = 6
	)
	s, at := p.head(h), p.g.Treatments.Apart
	low := 0
	var all []application.Likeness
	var shots []image.Rectangle
	for i, side := range of.Sides {
		box := at.Sides[i]
		s.Barred(box.Bar, side.Title)
		for j, shot := range side.Shots {
			all, shots = append(all, shot.Likeness), append(shots, box.Shots[j])
			s.captioned(shot, atlas.Passage{Column: atlas.Column{X: box.Shots[j].Min.X, Room: box.Shots[j].Dx(), TitleY: box.Shots[j].Max.Y + captionStep}, Foot: box.Words.Y - captionUp})
		}
		low = max(low, s.Para(side.Words, box.Words, box.Room, lines, wordsPx, wordsStep))
	}
	p.shown(s, true, all, shots...)
	for _, r := range shots {
		s.Outline(r, photoEdge, inkOf)
	}
	page := p.g.Under(low + at.Twice)
	bar := page
	bar.Max.Y = bar.Min.Y + atlas.HeadBar
	s.Barred(bar, of.Twice)
	photo := image.Rect(page.Min.X, page.Min.Y+down, page.Min.X+at.Photo.X, min(page.Max.Y, page.Min.Y+down+at.Photo.Y))
	p.shown(s, false, []application.Likeness{of.Stone}, photo)
	x, y := photo.Max.X+aside, page.Min.Y+wordsDown
	for _, words := range of.Words {
		y = s.Para(words, image.Pt(x, y), page.Max.X-x, 1+(page.Max.Y-y)/at.Step, at.Px, at.Step) + at.Behind
	}
	s.Pressed(s.Between(2), sees("What stands in for a stone", application.StandIns), sees("Ways of growing", application.AllWays))
	return s.Finish(h)
}
