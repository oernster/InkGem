package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkgem/internal/application"
	"inkgem/internal/domain/cut"
	"inkgem/internal/ui/layout"
	"inkgem/internal/ui/theme"
)

// What a tap on a page of the cut stones asks for.
const (
	SeeCut  atlas.Act = CutActs + iota // the page
	LessCut                            // what is to be a step less
	MoreCut                            // what is to be a step more
	ResetCut
	RayOfCut // one ray in the same stone
	PickCut  // the stone's place in the list
	LessSolid
	MoreSolid
	ResetSolid
	SeeSky    // how light falls on a solid
	PickSolid // the way of cutting
)

var (
	rayOfCut  = atlas.Button{Label: "One ray", Act: RayOfCut}
	wholeCut  = atlas.Button{Label: "A cut stone", Act: SeeCut, At: int(application.WholeCut)}
	solidCut  = atlas.Button{Label: "In 3D", Act: SeeCut, At: int(application.SolidCut)}
	allCuts   = atlas.Button{Label: "All cuts", Act: SeeCut, At: int(application.AllCuts)}
	eachOfCut = atlas.Button{Label: "Each colour", Act: SeeCut, At: int(application.EachColour)}

	stonesToCut  = atlas.Button{Label: "The stones", Act: SeeCut, At: int(application.CutStones)}
	anotherToCut = atlas.Button{Label: "Another stone", Act: SeeCut, At: int(application.CutStones)}
)

// Cut draws the light in a slice of a cut stone, the page the subject opens on. With Each colour it is one ray
// of it in three colours (FR-050 to FR-054).
func (p *Painter) Cut(h worded.Head, of application.CutPage) atlas.Drawn {
	s, at := p.head(h), p.g.Cut
	s.slice(at, of)
	s.titled(of.Title, at.Title, titlePx)
	for i, step := range of.Steppers {
		s.stepper(at.Slots[i], step.Stepper, asks{LessCut, step.At}, asks{MoreCut, step.At})
	}
	s.Barred(at.Head, of.Heading)
	s.figured(of.Rows, at.Rows)
	s.told(of.Words, at.Words)
	other := eachOfCut
	if of.Colours {
		other = atlas.Button{Label: "All the light", Act: SeeCut, At: int(application.WholeCut)}
	}
	s.buttons(at.Buttons, stonesToCut, rayOfCut, other, solidCut, atlas.Button{Label: "Reset", Act: ResetCut})
	return s.Finish(h)
}

// CutStones draws the list of stones.
func (p *Painter) CutStones(h worded.Head, of application.Stones) atlas.Drawn {
	return p.stones(h, of, PickCut, wholeCut, rayOfCut, solidCut)
}

// inColour is how the light of each path is drawn: by its place among the few of the whole
// page and among the colours, whose dashes tell them apart where they lie together.
var (
	ofTheFew = [2]kindOfLine{{col: theme.Lit}, {col: theme.Ray}}
	inColour = [3]kindOfLine{
		{col: theme.Lit}, {col: theme.GreenLight, dashes: atlas.Dashes{On: 30, Off: 30}}, {col: theme.VioletLight, dashes: atlas.Dashes{On: 8, Off: 22}},
	}
)

// slice draws the stone in the middle of its box with the paths in it.
func (s *sheet) slice(at layout.Cut, of application.CutPage) {
	const edge, rim, inside, full, thinnest, least, headed = 4, 6, 24, 15, 4, 0.03, 0.1
	s.Panel(at.Box, 0, edge, theme.White, theme.Black)
	top, foot := of.Outline[0].Y+at.Lead, 0.0
	for _, p := range of.Outline {
		foot = min(foot, p.Y)
	}
	room := at.Box.Inset(inside)
	scale := min(float64(at.Wide), float64(room.Dy())/(top-foot))
	mid := point{float64(at.Box.Min.X + at.Box.Dx()/2), float64(at.Box.Min.Y+at.Box.Dy()/2) + scale*(top+foot)/2}
	put := func(p cut.Point) point { return point{mid[0] + scale*p.X, mid[1] - scale*p.Y} }
	var stone []point
	for _, p := range append(of.Outline, of.Outline[0]) {
		stone = append(stone, put(p))
	}
	s.Polygon(stone, theme.Stone)
	screens.Strokes(s.Canvas, theme.Black, rim, stone)

	lead := func(from, to cut.Point) point { // as much of a way outside the stone as is drawn
		long := at.Lead
		if of.Colours { // as far as there is room, since the colours draw apart on the way
			long = 1
		}
		return within(room, put(from), put(cut.Point{X: from.X + (to.X-from.X)*long, Y: from.Y + (to.Y-from.Y)*long}))
	}
	for _, path := range of.Paths {
		how := ofTheFew[path.Which%len(ofTheFew)]
		if of.Colours {
			how = inColour[path.Which]
		}
		for _, p := range path.Pieces {
			if p.Power < least {
				continue
			}
			from, to := put(p.From), put(p.To)
			switch p.Kind {
			case cut.Arriving:
				from = within(room, to, put(cut.Point{X: p.To.X - (p.To.X-p.From.X)*at.Lead, Y: p.To.Y - (p.To.Y-p.From.Y)*at.Lead}))
			case cut.Leaving, cut.ThrownOff:
				to = lead(p.From, p.To)
			}
			wide := max(thinnest, full*p.Power)
			switch {
			case p.Kind == cut.ThrownOff:
				s.Dashed([]point{from, to}, wide, atlas.Dashes{On: 12, Off: 10}, how.col)
			case how.dashes.On > 0:
				s.Dashed([]point{from, to}, wide, how.dashes, how.col)
			case of.Colours || p.Power <= headed:
				screens.Strokes(s.Canvas, how.col, wide, []point{from, to})
			default:
				s.ray(from, to, wide, how.col)
			}
		}
	}
	s.sliceKey(at.Box, of)
}

// sliceKey says at the foot of the box what the lines are.
func (s *sheet) sliceKey(box image.Rectangle, of application.CutPage) {
	const aside, up, step, px, sample, toName, lineUp, wide = 24, 26, 44, 36, 90, 106, 13, 12
	foot := image.Pt(box.Min.X+aside, box.Max.Y-up)
	switch {
	case len(of.Paths) == 0:
		s.Haloed(application.NotMeasured, foot, px, canvas.SansBold, canvas.Start)
	case of.Colours:
		for i, path := range of.Paths {
			y := foot.Y - (len(of.Paths)-1-i)*step
			k := inColour[path.Which]
			k.wide = wide
			s.line([]point{{float64(foot.X), float64(y - lineUp)}, {float64(foot.X + sample), float64(y - lineUp)}}, k)
			s.Haloed(path.Name, image.Pt(foot.X+toName, y), px, canvas.Sans, canvas.Start)
		}
	default:
		s.Haloed("A thicker line", image.Pt(foot.X, foot.Y-step), px, canvas.Sans, canvas.Start)
		s.Haloed("carries more light", foot, px, canvas.Sans, canvas.Start)
	}
}

// cutTile draws where light goes in a slice of a cut stone: each part of its way is
// as wide as its share of the light.
func (s *sheet) cutTile(r image.Rectangle, _ application.CutTile) {
	const rim = 6
	on := s.about(r)
	stone := []point{{-141, -124}, {141, -124}, {247, -51}, {247, -37}, {0, 176}, {-247, -37}, {-247, -51}, {-141, -124}}
	on.Polygon(stone, theme.Stone)
	screens.Strokes(on.Canvas, theme.Black, rim, stone)
	for _, w := range []struct {
		from, to point
		wide     float64
	}{
		{point{79, -194}, point{79, -124}, 15}, {point{79, -124}, point{79, 108}, 12}, {point{79, 108}, point{-112, 80}, 12}, {point{-112, 80}, point{-169, -105}, 12},
		{point{-169, -105}, point{-154, -173}, 10}, {point{-169, -105}, point{91, 98}, 4}, {point{91, 98}, point{156, 123}, 4},
	} {
		on.ray(w.from, w.to, w.wide, theme.Ray)
	}
}
