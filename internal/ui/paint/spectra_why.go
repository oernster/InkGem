package paint

import (
	"image"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkgem/internal/application"
	"inkgem/internal/ui/layout"
	"inkgem/internal/ui/theme"
)

// Held draws a page of the stones something is held of, the one that has the stone last looked
// at where page is less than nought; a tap on one asks for open. own are the buttons between
// those that turn the pages.
func (p *Painter) Held(h worded.Head, of application.HeldPage, page int, open atlas.Act, own ...atlas.Button) atlas.Drawn {
	s, at := p.head(h), p.g.Spectra.Held
	if len(of.Elements) > 0 {
		at = p.g.Spectra.Among
	}
	s.Shrunk(of.Says, image.Pt(at.Says.X, at.Says.TitleY), at.Says.Room, canvas.Sans, canvas.Start, atlas.SmallPx, smallest)
	for i, e := range of.Elements {
		s.Choice(at.Elements[i], e.Name, e.On, ElementAt, i)
	}
	turn := atlas.PlaceIn(len(of.Of), len(at.Tiles), page, of.Chosen)
	p.tiled(s, of.Of[turn.From:turn.To], at.Tiles, atlas.LabelPx, open)
	s.Turning(turn, own...)
	return s.Finish(h)
}

// The buttons of the lists.
var (
	WhyButtons     = []atlas.Button{see(toAllSpectra, application.AllSpectra), see("By element", application.ByElement), see("More than one colour", application.TurnedStones)}
	ElementButtons = []atlas.Button{see("All the stones", application.WhyStones)}
	SpectraButtons = []atlas.Button{see(toAllSpectra, application.AllSpectra)}
)

const toAllSpectra = "All the spectra"

// Why draws what gives a stone its colour (FR-098). says is what came of asking for its
// article, empty for nothing.
func (p *Painter) Why(h worded.Head, of application.WhyPage, says string) atlas.Drawn {
	const (
		missingPx, namedPx = 34, atlas.KeyPx
		toWords            = 24
	)
	s, at := p.head(h), p.g.Spectra.Why
	if !of.Bands {
		at = p.g.Spectra.WhyAlone
		if of.Named == "" { // the rest has the room of the others
			deeper := at.Others[len(at.Others)-1].Max.Y - at.Missing.TitleY
			at.Foot, at.Missing.TitleY = at.Foot+deeper, at.Missing.TitleY+deeper
			if p.g.Wide() { // what is missing takes two lines there
				at.Photo.Max.Y += deeper
				at.Missing.TitleY -= underPx
			}
		}
	}
	p.pictured(s, of.Likeness, at.Photo)
	y := s.leading(of.First, at.First, at.Foot)
	beside := atlas.Passage{Column: atlas.Column{X: at.First.X, Room: at.First.Room, TitleY: y + toWords}, Foot: at.Foot, Px: atlas.SmallPx}
	s.passed(of.Sentences, append([]atlas.Passage{beside}, at.Under...))
	if of.Bands {
		s.letThrough(of, at)
	}
	if of.Missing != "" {
		if of.Bands {
			s.Shrunk(of.Missing, image.Pt(at.Missing.X, at.Missing.TitleY), at.Missing.Room, canvas.Sans, at.MissingFrom, missingPx, smallest)
		} else {
			const lines = 3
			s.Para(of.Missing, image.Pt(at.Missing.X, at.Missing.TitleY), at.Missing.Room, lines, smallest, underPx)
		}
	}
	if of.Named != "" {
		s.Label(of.Named, image.Pt(at.Named.X, at.Named.TitleY), at.Named.Room, namedPx, canvas.SansBold, canvas.Start)
		for i, o := range of.Others {
			s.Choice(at.Others[i], o.Name, false, OpenWhy, o.At)
		}
	}
	buttons := []atlas.Button{see("The stones", application.WhyStones)}
	if of.Named != "" {
		buttons = append(buttons, atlas.Button{Label: "By element", Act: ElementOf})
	}
	if of.Bands {
		buttons = append(buttons, atlas.Button{Label: "Its bands", Act: ItsBands})
	}
	if of.Turned {
		buttons = append(buttons, atlas.Button{Label: "Its colours", Act: OpenTurned, At: of.At})
	}
	s.Stepped(buttons, says)
	return s.Finish(h)
}

// leading draws the line over the rest of a page down to a foot at most: smaller where it takes
// many lines or has no room. It answers the next baseline.
func (s *sheet) leading(words string, at atlas.Column, foot int) int {
	const firstPx, firstStep, firstLeast, firstRoom = 46, 58, 40, 5 // smaller only where more lines than this
	px, step := firstPx, firstStep
	lines := func() int { return len(s.Broken(words, at.Room, px, canvas.SerifBold)) }
	for px > firstLeast && lines() > firstRoom || px > smallest && lines() > linesFrom(at.TitleY, foot, step) {
		px, step = px-1, step-1
	}
	return s.serif(words, image.Pt(at.X, at.TitleY), at.Room, linesFrom(at.TitleY, foot, step), px, step)
}

// letThrough draws the strip of light of a stone on the page of why it has its colour.
func (s *sheet) letThrough(of application.WhyPage, at layout.WhyColour) {
	const titlePx, namesUp, colourPx, colourOff, labelsDown = atlas.SmallPx, 14, 32, -36, 62
	s.Label("What the stone lets through", image.Pt(at.Title.X, at.Title.TitleY), at.Title.Room, titlePx, canvas.SansBold, canvas.Start)
	s.coloursOver(at.Strip.Min.X, at.Strip.Max.X, at.Strip.Min.Y-namesUp, colourPx, colourOff, of.Scale.Names)
	s.strip(at.Strip, of.Strip)
	s.toldOff(at.Strip, of.Strip)
	s.scaled(at.Strip.Min.X, at.Strip.Max.X, at.Strip.Max.Y, of.Scale.Axis)
	s.labelled(at.Strip, at.Strip.Max.Y+labelsDown, of.RowStrip, 1)
}

// linesFrom is how many lines go from a baseline down to a foot.
func linesFrom(y, foot, step int) int { return 1 + max(0, foot-y)/step }

// passed draws sentences in one place after another, as many whole ones in each as it holds in
// the size of the page; the last holds what is left by making it smaller. What finds no room is
// on About these figures, where all of them are.
func (s *sheet) passed(of []string, at []atlas.Passage) {
	for i, place := range at {
		n := 0
		for n < len(of) && len(s.Broken(strings.Join(of[:n+1], " "), place.Room, place.Px, canvas.Sans)) <= linesFrom(place.TitleY, place.Foot-lettersUnder, stepOf(place.Px)) {
			n++
		}
		if i == len(at)-1 {
			s.Passages(of, max(1, n), place)
			return
		}
		if n > 0 {
			s.Para(strings.Join(of[:n], " "), image.Pt(place.X, place.TitleY), place.Room, linesFrom(place.TitleY, place.Foot, stepOf(place.Px)), place.Px, stepOf(place.Px))
			of = of[n:]
		}
	}
}

// lettersUnder is what letters reach below their line and stepOf how far a line is from the
// next.
const lettersUnder = 10

func stepOf(px int) int { return px * 4 / 3 }

// chartScale draws the marks up the side of a chart; its axis' name stands on its side where it
// has no marks.
func (s *sheet) chartScale(r image.Rectangle, of application.Axis) {
	const long, thick, aside, px = 14, 4, 20, 34
	for _, m := range of.Marks {
		y := int(placed(r, 0, m.At)[1])
		s.Fill(image.Rect(r.Min.X-long, y-thick/2, r.Min.X, y+thick/2), theme.Black)
		s.Say(m.Says, image.Pt(r.Min.X-aside, max(y, r.Min.Y+px/2)+thick*2), px, canvas.Sans, theme.Black, canvas.End)
	}
}
