package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
	"remarkablepro-common/ui/writing"

	"inkgem/internal/application"
	"inkgem/internal/domain/collection"
	"inkgem/internal/domain/gems"
	"inkgem/internal/ui/layout"
)

// What a tap on a page of the reader's own stones asks for.
const (
	AddMine    atlas.Act = CollectionActs + iota
	OpenMine             // the stone's number
	TurnMine             // the heaviest first or the latest
	CopyMine             // writes the copy
	TypeMine             // in the box At
	ClearMine            // the box At
	ChangeMine           // the line At
	FitMine              // in Identify
	AboutMine            // the gemstone it is said to be
	AskRemoval
	RemoveMine
	SeeMine // back to the stone with nothing changed
	MineKey // the key's place on the board
	PutMine
	NotMeasured
	SayKind // the gemstone in place At of the atlas's stones
	NoKind
	SetMyShape
	SetMyColour
)

// linePx is the size of what is said of a stone on a line of its own.
const linePx = 36

// Mine draws a page of the reader's own stones, the one that has the stone last looked at where
// page is less than nought (FR-083).
func (p *Painter) Mine(h worded.Head, of application.MyStonesPage, page int) atlas.Drawn {
	const most, up = 2, 26
	s, at := p.head(h), p.g.Collection
	turn := atlas.PlaceIn(len(of.Cards), len(at.Cells), page, of.Chosen)
	end := s.Say(of.Title, image.Pt(at.Title.X, at.Title.TitleY), titlePx, canvas.SansBold, theme.Black, canvas.Start)
	if right := at.Title.X + at.Title.Room; of.Warns != "" && len(of.Cards) > 0 {
		const apart = 40
		s.Warn(of.Warns, image.Pt(end+apart, at.Title.TitleY-up), right-end-apart, most)
	} else {
		s.Shrunk(of.Says, image.Pt(right, at.Title.TitleY), right-end, canvas.Sans, canvas.End, atlas.KeyPx, atlas.LeastPx)
	}
	for i, c := range of.Cards[turn.From:turn.To] {
		s.stoneCard(at.Cells[i], c)
	}
	add := atlas.Button{Label: "Add a stone", Act: AddMine}
	if len(of.Cards) == 0 {
		y := at.Empty.TitleY
		for _, words := range of.Empty {
			y = s.Para(words, image.Pt(at.Empty.X, y), at.Empty.Room, at.Empty.Lines, at.Empty.Px, at.Empty.Step) + at.Empty.Step + at.Empty.Step/2
		}
		if of.Warns != "" { // where there is more room than beside the title
			s.Warn(of.Warns, image.Pt(at.Empty.X, y), at.Empty.Room, most)
		}
		s.Pressed(s.g.Along(1), add)
		return s.Finish(h)
	}
	own := []atlas.Button{add}
	if len(of.Cards) > 1 {
		order := "Heaviest first"
		if of.Heaviest {
			order = "Latest first"
		}
		own = append(own, atlas.Button{Label: order, Act: TurnMine})
	}
	s.Turning(turn, append(own, atlas.Button{Label: "Copy my collection", Act: CopyMine})...)
	return s.Finish(h)
}

func (s *sheet) stoneCard(at layout.StoneCell, of application.StoneCard) {
	const inside, small = 24, .6 // names are written as large as each other where they fit
	s.Card(at.Box)
	mass := of.Mass
	if of.Face.Known {
		middle := at.Face.Min.Add(at.Face.Size().Div(2))
		if s.stone(of.Face, middle, at.Face.Size(), layout.PerMM) {
			mass += ", drawn smaller"
		}
	} else {
		s.Word("No length and width yet", at.Face)
	}
	s.byName(of.Name, at.Name, small)
	s.Ruled(at.Box.Min.X+inside, at.Box.Max.X-inside, at.RuleY)
	x, room := at.Box.Min.X+at.Box.Dx()/2, at.Box.Dx()-inside
	bold := canvas.SansBold
	if s.WidthOf(of.Kind, atlas.LeastPx, bold) > room {
		bold = canvas.Sans
	}
	s.Shrunk(of.Kind, image.Pt(x, at.KindY), room, bold, canvas.Middle, linePx, atlas.LeastPx)
	s.Shrunk(mass, image.Pt(x, at.MassY), room, canvas.Sans, canvas.Middle, linePx, atlas.LeastPx)
	s.Spot(at.Box, OpenMine, of.Number)
}

// byName draws a stone's name in the middle of r, as it was typed or as it was written and no
// larger than most of that; one with neither says so.
func (s *sheet) byName(name ink.Words, r image.Rectangle, most float64) {
	switch middle := r.Min.Add(r.Size().Div(2)); {
	case len(name.Strokes) > 0:
		writing.Small(s.Img, name.Strokes, ink.Whole, r, most, true)
	case name.Typed != "":
		s.InTwo(name.Typed, middle, r.Dx(), atlas.SmallPx, canvas.Sans, canvas.Middle)
	default:
		s.InTwo("no name yet", middle, r.Dx(), atlas.AxisPx, canvas.Sans, canvas.Middle)
	}
}

// OneOfMine draws one stone (FR-085).
func (p *Painter) OneOfMine(h worded.Head, of application.MyStonePage) atlas.Drawn {
	const most = 2
	s, at := p.head(h), p.g.Collection.One
	for i, b := range of.Boxes {
		box := at.Boxes[i]
		s.Label(b.Label, box.Label, box.Type.Min.X-box.Label.X, atlas.LongPx, canvas.SansBold, canvas.Start)
		s.choice(box.Type, "Type", false, TypeMine, i)
		s.choice(box.Clear, "Clear", false, ClearMine, i)
		screens.Boxed(s.Canvas, box.Area, screens.ButtonEdge)
		box.Fill(s.Img, p.fonts, b.Words, box.Area)
	}
	s.measuredStone(at, of.Face)
	bar, rows := at.Bar, at.Rows
	if of.Warns != "" {
		bar, rows = at.Under, at.Lower
		s.Warn(of.Warns, image.Pt(at.Warning.X, at.Warning.TitleY), at.Warning.Room, most)
	}
	s.Barred(bar, "Tap a line to change it")
	for i, l := range of.Lines {
		s.stoneLine(rows[i], l, i)
	}
	buttons := []atlas.Button{{Label: "What fits", Act: FitMine, Idle: !of.Fits}}
	if of.About != "" {
		buttons = append(buttons, atlas.Button{Label: of.About, Act: AboutMine})
	}
	buttons = append(buttons, atlas.Button{Label: "Remove", Act: AskRemoval})
	if of.Alone {
		s.Pressed(s.g.Along(len(buttons)), buttons...)
	} else {
		s.Pressed(s.Between(len(buttons)), buttons...)
	}
	return s.Finish(h)
}

// Rewritten draws part of a box of a stone again on a frame drawn before.
func (p *Painter) Rewritten(frame *image.RGBA, box int, w ink.Words, part image.Rectangle) {
	p.g.Collection.One.Boxes[box].Fill(frame, p.fonts, w, part)
}

// stoneLine draws something said of a stone with the sign that a tap changes it.
func (s *sheet) stoneLine(r image.Rectangle, of application.StoneLine, i int) {
	const inside, signs, down, near, far, half, apart, wide = 10, 62, 16, 34, 12, 18, 24, 5
	y, right := r.Min.Y+r.Dy()/2, r.Max.X-signs
	end := s.Say(of.Label, image.Pt(r.Min.X+inside, y+down), atlas.LabelPx, canvas.Sans, theme.Black, canvas.Start)
	if room := right - end - apart; s.WidthOf(of.Value, atlas.LeastPx, canvas.SansBold) > room {
		s.InTwo(of.Value, image.Pt(right, y), room, atlas.KeyPx, canvas.SansBold, canvas.End)
	} else {
		s.Shrunk(of.Value, image.Pt(right, y+down), room, canvas.SansBold, canvas.End, atlas.LabelPx, atlas.LeastPx)
	}
	screens.Strokes(s.Canvas, theme.Black, wide, [][2]float64{
		{float64(r.Max.X - near), float64(y - half)}, {float64(r.Max.X - far), float64(y)}, {float64(r.Max.X - near), float64(y + half)}})
	s.Ruled(r.Min.X, r.Max.X, r.Max.Y)
	s.Spot(r, ChangeMine, i)
}

// Measure draws the number pad with a figure of a stone on it.
func (p *Painter) Measure(h worded.Head, of application.EntryPage) atlas.Drawn {
	return p.entry(h, of, padded{MineKey, SeeMine, NotMeasured, PutMine})
}

// TypedWords draws the keyboard with a name or where a stone came from on it.
func (p *Painter) TypedWords(h worded.Head, of application.WordsPage) atlas.Drawn {
	s, at := p.head(h), p.g.Collection
	s.titled(of.Title, at.Title, titlePx)
	keys.Typed(s.Canvas, at.Words.Typed, of.Typed, atlas.ReadPx)
	s.told(of.Says, at.Words.Says)
	keys.Draw(s.Canvas, at.Words.Keys)
	for i, k := range at.Words.Keys {
		s.Spot(k.Box, MineKey, i)
	}
	s.Pressed(at.Two, atlas.Button{Label: leaveIt, Act: SeeMine}, atlas.Button{Label: "Set it", Act: PutMine})
	return s.Finish(h)
}

// Kinds draws the gemstones for one to be what a stone is said to be.
func (p *Painter) Kinds(h worded.Head, of application.FamiliesPage, page int) atlas.Drawn {
	return p.families(h, of, page, SayKind, atlas.Button{Label: collection.NotKnown.String(), Act: NoKind}, atlas.Button{Label: "Leave it", Act: SeeMine})
}

// ShapesOfMine draws the shapes a stone may have, the one it has with a thick edge.
func (p *Painter) ShapesOfMine(h worded.Head, now collection.Shape) atlas.Drawn {
	const inside, words, wide, tall = 24, 76, 1.3, 1
	s, at := p.head(h), p.g.Collection
	s.titled("Its shape, seen from above", at.Title, titlePx)
	for i, r := range at.Shapes {
		shape := collection.Shape(i)
		f := application.Face{Shape: shape, Across: wide, Down: tall}
		switch shape {
		case collection.Round:
			f.Across = tall
		case collection.Pear:
			f.Across, f.Down = tall, wide
		}
		s.Card(r)
		foot := r.Max.Y - inside
		if shape == collection.NotKnown {
			foot = r.Min.Y + r.Dy()/2 + inside/2 // there is nothing to draw: its words stand in the middle
		} else {
			art := r.Inset(inside)
			art.Max.Y = r.Max.Y - words
			s.stone(f, art.Min.Add(art.Size().Div(2)), art.Size(), float64(art.Dx()))
		}
		if shape == now {
			s.Ringed(r)
		}
		s.Label(shape.String(), image.Pt(r.Min.X+r.Dx()/2, foot), r.Dx(), atlas.LabelPx, canvas.SansBold, canvas.Middle)
		s.Spot(r, SetMyShape, i)
	}
	s.Pressed(s.g.Along(1), atlas.Button{Label: leaveIt, Act: SeeMine})
	return s.Finish(h)
}

// ColoursOfMine draws the colours a stone may have.
func (p *Painter) ColoursOfMine(h worded.Head, now gems.Colour) atlas.Drawn {
	s, at := p.head(h), p.g.Collection
	s.titled("Its colour", at.Title, titlePx)
	s.colourChoices(at.Colours, now, SetMyColour)
	s.Pressed(s.g.Along(1), atlas.Button{Label: leaveIt, Act: SeeMine})
	return s.Finish(h)
}

// Removal asks before a stone is removed, naming it (FR-093).
func (p *Painter) Removal(h worded.Head, of application.RemovalPage) atlas.Drawn {
	s, at := p.head(h), p.g.Collection
	s.titled(of.Title, at.Title, titlePx)
	line := at.Removal.Bare
	if !of.Name.Empty() {
		const inside = 24
		line = at.Removal.Called
		s.Card(at.Removal.Name)
		s.byName(of.Name, at.Removal.Name.Inset(inside), 1)
	}
	s.Shrunk(of.Called, image.Pt(line.X, line.TitleY), line.Room, canvas.SansBold, canvas.Start, atlas.ReadPx, atlas.LeastPx)
	with := at.Removal.With
	with.TitleY += line.TitleY
	s.told(of.With, with)
	s.Pressed(at.Two, atlas.Button{Label: "No, keep it", Act: SeeMine}, atlas.Button{Label: "Yes, remove it", Act: RemoveMine})
	return s.Finish(h)
}

// CopyMade says where the copy of the collection is (FR-084).
func (p *Painter) CopyMade(h worded.Head, of application.CopiedPage) atlas.Drawn {
	const inside, down, dot, up, indent, wherePx = 40, 84, 9, 15, 50, 46
	s, at := p.head(h), p.g.Collection.Copied
	s.titled(of.Title, at.Title, atlas.TitlePx)
	s.Shrunk(of.Where, image.Pt(at.Where.X, at.Where.TitleY), at.Where.Room, canvas.Sans, canvas.Start, wherePx, atlas.LeastPx)
	s.Card(at.Path)
	s.Shrunk(of.Path, image.Pt(at.Path.Min.X+inside, at.Path.Min.Y+down), at.Path.Dx()-inside-inside, canvas.SansBold, canvas.Start, at.PathPx, atlas.LeastPx)
	y := at.Says.TitleY
	for _, words := range of.Says {
		s.Disc(float64(at.Says.X+dot+dot/2), float64(y-up), dot, theme.Black)
		y = s.Para(words, image.Pt(at.Says.X+indent, y), at.Says.Room-indent, at.Says.Lines, at.Says.Px, at.Says.Step) + at.Apart
	}
	if of.Short != "" {
		s.Warn(of.Short, image.Pt(at.Says.X, y), at.Says.Room, at.Says.Lines)
	}
	s.Pressed(s.g.Along(1), atlas.Button{Label: "Back to my collection", Act: atlas.Go, At: atlas.NavFirst})
	return s.Finish(h)
}
