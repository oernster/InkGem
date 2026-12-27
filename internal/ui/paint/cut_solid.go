package paint

import (
	"image"
	"image/color"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkgem/internal/application"
	"inkgem/internal/domain/faceted"
	"inkgem/internal/ui/layout"
	"inkgem/internal/ui/theme"
)

// Solid draws a cut stone from four sides with its facets named and counted (FR-090).
func (p *Painter) Solid(h worded.Head, of application.SolidPage) atlas.Drawn {
	const aside, captionDown, captionPx, line = 20, 44, 36, 3
	const inside, top, foot = 25, 66, 30
	s, at := p.head(h), p.g.Solid
	var views [][]drawnFacet
	for i, box := range at.Views {
		s.Card(box)
		s.Label(of.Views[i].Name, box.Min.Add(image.Pt(aside, captionDown)), box.Dx(), captionPx, canvas.SansBold, canvas.Start)
		views = append(views, s.solid(image.Rect(box.Min.X+inside, box.Min.Y+top, box.Max.X-inside, box.Max.Y-foot), of.Solid, of.Views[i].Seen, line))
	}
	for _, view := range numbered(at.Views, views, of.Groups) {
		for _, n := range view {
			s.number(n)
		}
	}
	s.titled(of.Title, at.Title, titlePx)
	s.steppers(at.Slots, of.Steppers, LessSolid, MoreSolid)
	s.Barred(at.Head, of.Heading)
	for i, row := range of.Rows {
		s.facetRow(at, i, row, theme.Facet(faceted.Plane{Kind: of.Groups[i].Kind, Crown: of.Groups[i].Crown}))
	}
	s.told(of.Words, at.Words)
	s.figured(of.Heights, at.Heights)
	s.buttons(at.Buttons, atlas.Button{Label: "The light in it", Act: SeeCut, At: int(application.SolidLit)}, allCuts, atlas.Button{Label: "Flat slice", Act: SeeCut, At: int(application.WholeCut)}, atlas.Button{Label: "Reset", Act: ResetSolid})
	return s.Finish(h)
}

// facetRow tells of one kind of facet beside its colour and its number.
func (s *sheet) facetRow(at layout.Solid, i int, row application.FacetRow, col color.RGBA) {
	const toNumber, up, toName, ruleDown, between = 76, 12, 114, 18, 14
	c := at.Rows[i/at.Each]
	y := c.TitleY + at.Step*(i%at.Each)
	s.Swatch(c.X, y, col, "")
	s.Numbered(image.Pt(c.X+toNumber, y-up), i+1)
	many := s.WidthOf(row.Many, atlas.KeyPx, canvas.SansBold)
	s.Shrunk(row.Name, image.Pt(c.X+toName, y), at.Many-toName-many-between, canvas.Sans, canvas.Start, atlas.KeyPx, atlas.AxisPx)
	s.Label(row.Many, image.Pt(c.X+at.Many, y), at.Many-toName, atlas.KeyPx, canvas.SansBold, canvas.End)
	s.Shrunk(row.Lean, image.Pt(c.X+c.Room, y), c.Room-at.Many-between, canvas.SansBold, canvas.End, atlas.KeyPx, atlas.AxisPx)
	s.Ruled(c.X, c.X+c.Room, y+ruleDown)
}

// Worked is the page of the light in a solid once every part of its work is done, shared out
// between the processor's cores.
func Worked(of *application.SolidLight) application.SolidLightPage {
	canvas.Together(of.Parts(), of.Part)
	return of.Page()
}

// SolidLit draws the face a cut stone shows from above with the account of its light
// (FR-090 and FR-110).
func (p *Painter) SolidLit(h worded.Head, of application.SolidLightPage) atlas.Drawn {
	s, at := p.head(h), p.g.SolidLit
	s.Card(at.Box)
	toned := func(of faceted.Pixel) color.RGBA { return theme.Tone(of.Tone()) }
	key := []keyed{{theme.Bright, "Bright"}, {theme.Dark, "Dark"}, {theme.Fire, "Some colours"}}
	if of.Sky == application.WhereFrom {
		toned = func(of faceted.Pixel) color.RGBA { return theme.Fates[of.Fate()] }
		key = []keyed{{theme.Fates[faceted.FromAbove:faceted.FromHead], "From above"}, {theme.Fates[faceted.FromBelow:], "From below"}, {theme.Fates[faceted.FromHead:faceted.FromBelow], "From where your head is"}}
	}
	s.face(at.Face, of.Face, toned)
	for i, k := range key {
		s.keyed(at.Key[i], at.KeyRoom[i], k)
	}
	if at.Seen.Lines > 0 {
		s.Label("Seen from above", image.Pt(at.Seen.X, at.Seen.TitleY), at.Seen.Room, atlas.LongPx, canvas.SansBold, canvas.Start)
		const under = 268
		seen := at.Seen
		seen.TitleY += under
		s.told("Each square is one ray from the eye, followed back to the light it is from.", seen)
	}
	s.told(of.Falls, at.Falls)
	s.titled(of.Title, at.Title, titlePx)
	for i, sky := range of.Skies {
		s.choice(at.Skies[i], sky, i == int(of.Sky), SeeSky, i)
	}
	s.steppers(at.Slots, of.Steppers, LessSolid, MoreSolid)
	s.Barred(at.Head, of.Heading)
	s.figured(of.Rows, at.Rows)
	for i, b := range of.Beside {
		s.beside(at.Beside[i], b, toned)
	}
	s.buttons(at.Buttons, anotherToCut, atlas.Button{Label: "Its facets", Act: SeeCut, At: int(application.SolidCut)}, allCuts, atlas.Button{Label: "Reset", Act: ResetSolid})
	return s.Finish(h)
}

// keyed is what some colours of a face mean.
type keyed struct {
	cols  []color.RGBA
	words string
}

func (s *sheet) keyed(at image.Point, room int, k keyed) {
	const apart, toWords = 52, 8
	x := at.X
	for _, c := range k.cols {
		s.Swatch(x, at.Y, c, "")
		x += apart
	}
	x += toWords
	s.Shrunk(k.words, image.Pt(x, at.Y), room-(x-at.X), canvas.Sans, canvas.Start, atlas.KeyPx, atlas.AxisPx)
}

// beside draws the small face of another stone with its share of light.
func (s *sheet) beside(at layout.Small, of application.FaceBeside, col func(faceted.Pixel) color.RGBA) {
	s.face(at.Face, of.Face, col)
	anchor := canvas.Start
	if at.Names.Lines == 1 {
		anchor = canvas.Middle
	}
	lines := s.Broken(of.Name, at.Names.Room, at.Names.Px, canvas.SansBold)
	for i, l := range lines {
		s.Label(l, image.Pt(at.Names.X, at.Names.TitleY+at.Names.Step*i), at.Names.Room, at.Names.Px, canvas.SansBold, anchor)
	}
	if len(lines) > at.Names.Lines {
		s.Cut = append(s.Cut, of.Name)
	}
	s.Label(of.Up, at.Up, at.Names.Room, atlas.AxisPx, canvas.Sans, anchor)
}

// Cuts draws the list of the ways to cut a stone, each from above and from the side.
func (p *Painter) Cuts(h worded.Head, of application.CutsPage) atlas.Drawn {
	const line, step = 2, 44
	s, at := p.head(h), p.g.Cuts
	s.Label(of.Words, at.Words, p.g.Room(), atlas.SmallPx, canvas.Sans, canvas.Middle)
	for i, c := range of.Cuts {
		t := at.Tiles[i]
		s.Card(t.Box)
		s.solid(t.Above, c.Solid, c.Above, line)
		s.solid(t.Side, c.Solid, c.Side, line)
		anchor := canvas.Start
		if t.Centred {
			anchor = canvas.Middle
			s.Shrunk(c.Name, t.Name, t.Room, canvas.SansBold, anchor, atlas.KeyPx, atlas.AppNamePx)
		} else {
			lines := s.Broken(c.Name, t.Room, atlas.KeyPx, canvas.SansBold)
			for j, l := range lines {
				s.Label(l, t.Name.Add(image.Pt(0, step*j-step*(len(lines)-1)/2)), t.Room, atlas.KeyPx, canvas.SansBold, anchor)
			}
			t.Many.Y += step * (len(lines) - 1) / 2
		}
		s.Label(c.Many, t.Many, t.Room, atlas.AxisPx, canvas.Sans, anchor)
		s.Spot(t.Box, PickSolid, i)
	}
	return s.Finish(h)
}
