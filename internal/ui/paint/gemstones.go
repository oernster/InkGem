package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkgem/internal/application"
)

// What a tap on a page of the gemstones asks for.
const (
	OpenGemstone atlas.Act = GemstonesActs + iota // the one in place At of the atlas's stones
	PickGemstone                                  // the same, for those side by side
	AllFigures                                    // of the gemstone showing
	ItsMineral
	ItsLight
	Compare
	SeeRanking
	RankBy // the figure At
	TurnRanking
	TapBeside // the one in place At of those side by side
	AddBeside
	ChangeOne
	TakeOneAway
	BackToBeside
	BackToGemstone
	FollowLink // the application.StoneLink At
)

// The buttons that several pages have.
const (
	allFigures   = "All its figures"
	itsLight     = "Its light"
	aboutFigures = worded.FiguresName
	rankThem     = "Sort by a figure"
)

// Families draws a page of the gemstones by their families, the one that has the gemstone
// last looked at where page is less than nought (FR-020).
func (p *Painter) Families(h worded.Head, of application.FamiliesPage, page int) atlas.Drawn {
	if of.Picking {
		return p.families(h, of, page, PickGemstone, atlas.Button{Label: screens.BackLabel, Act: BackToBeside})
	}
	return p.families(h, of, page, OpenGemstone, atlas.Button{Label: rankThem, Act: SeeRanking})
}

// families draws that page with what a tap on a gemstone asks for and buttons of its own.
func (p *Painter) families(h worded.Head, of application.FamiliesPage, page int, act atlas.Act, own ...atlas.Button) atlas.Drawn {
	s, at := p.head(h), p.g.Gemstones.Families
	turn := atlas.PlaceIn(len(of.Rows), len(at), page, of.Chosen)
	for i, row := range of.Rows[turn.From:turn.To] {
		from := 0
		for _, part := range row {
			boxes := at[i].Tiles[from : from+len(part.Of)]
			bar := at[i].Bar
			if bar.Min.X = boxes[0].Min.X; from+len(part.Of) < len(at[i].Tiles) && len(row) > 1 {
				bar.Max.X = boxes[len(boxes)-1].Max.X
			}
			s.Barred(bar, part.Title)
			p.tiled(s, part.Of, boxes, atlas.LabelPx, act)
			from += len(part.Of)
		}
	}
	s.Turning(turn, own...)
	return s.Finish(h)
}

// Gemstone draws one gemstone (FR-022). says is what came of asking for its article, empty
// for nothing.
func (p *Painter) Gemstone(h worded.Head, of application.GemstonePage, says string) atlas.Drawn {
	const (
		look, lookPx, lookStep, lookLines = 60, atlas.SmallPx, 50, 3
		formula, rows, words              = 6, 80, 30 // from what is over each
		lastPx                            = 36
	)
	s, at := p.head(h), p.g.Gemstones.One
	p.credited(s, of.Likeness, of.Credit, at.Photo)
	what := at.What
	s.titled(of.What, what, titleOver)
	said, most := of.Look, lookLines
	if !p.g.Wide() {
		most += 2 // the figures stand under the photograph and not beside it
	}
	if len(s.Broken(said, what.Room, lookPx, canvas.Sans)) > most {
		said = of.Brief
	}
	y := what.TitleY + look
	if said != "" {
		y = s.Para(said, image.Pt(what.X, y), what.Room, most, lookPx, lookStep)
	}
	y = s.formula(of.Formula, image.Pt(what.X, y+formula), what.Room, at.FormulaPx)
	facts := at.Rows
	if facts.TitleY == 0 {
		facts.TitleY = y + rows
	}
	s.Rows(of.Rows, facts.Column, facts.TitleY, facts.Step, facts.Limit, atlas.LabelPx)
	passage := at.Words
	if passage.TitleY == 0 {
		passage.TitleY = facts.TitleY + len(of.Rows)*facts.Step + words
	}
	s.Passages(of.Words, of.Must, passage)
	s.Shrunk(of.Note, image.Pt(at.Last.X, at.Last.TitleY), at.Last.Room, canvas.Sans, canvas.Start, lastPx, smallest)

	var links []atlas.Button
	for _, l := range of.Links {
		links = append(links, atlas.Button{Label: l.String(), Act: FollowLink, At: int(l)})
	}
	s.Pressed(at.Linked(len(links)), links...)
	buttons := []atlas.Button{{Label: allFigures, Act: AllFigures}}
	switch {
	case of.Mineral != "":
		buttons = append(buttons, atlas.Button{Label: of.Mineral, Act: ItsMineral})
	case of.Light:
		buttons = append(buttons, atlas.Button{Label: itsLight, Act: ItsLight})
	}
	s.Stepped(append(buttons, atlas.Button{Label: "Compare", Act: Compare}), says)
	return s.Finish(h)
}

// titleOver is the size of what a stone is, over its figures.
const titleOver = 52

// formula draws what a stone is made of as large as px, on lines of its own where it is
// long; it answers the baseline of the last.
func (s *sheet) formula(of worded.Row, at image.Point, room, px int) int {
	const step = 48
	words := of.Value
	if words == worded.NotKnown {
		words = of.Label + ": " + words
	}
	if size := s.Fitting(words, room, canvas.Sans, px, smallPx); s.WidthOf(words, size, canvas.Sans) <= room {
		s.Label(words, at, room, size, canvas.Sans, canvas.Start)
		return at.Y
	}
	for i, l := range s.Parted(words, room, underPx, canvas.Sans) {
		if i > 0 {
			at.Y += step
		}
		s.Label(l, at, room, underPx, canvas.Sans, canvas.Start)
	}
	return at.Y
}
