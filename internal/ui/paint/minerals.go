package paint

import (
	"fmt"
	"image"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkgem/internal/application"
	"inkgem/internal/ui/layout"
	"inkgem/internal/ui/theme"
)

// What a tap on a page of the minerals asks for.
const (
	OpenMineralAt atlas.Act = MineralsActs + iota // the one in place At of the atlas's stones
	SortMinerals
	MineralFigures
	ItsAtoms
	RayInMineral
	MoreGemstones
	BackToMineral
)

// columnNames are over the list.
var columnNames = [...]string{"Mineral", "Formula", "System", "Gemstones"}

// Minerals draws a page of the list of minerals, the one that has the mineral last looked at
// where page is less than nought (FR-030).
func (p *Painter) Minerals(h worded.Head, of application.MineralsPage, page int) atlas.Drawn {
	const inside, up, namePx, listPx = 14, 13, atlas.FigurePx, atlas.SmallPx
	s, at := p.head(h), p.g.Minerals
	s.Fill(at.Head, theme.Black)
	for i, name := range columnNames {
		s.Say(name, image.Pt(at.Columns[i].X+inside, at.Head.Max.Y-up), underPx, canvas.SansBold, theme.White, canvas.Start)
	}
	turn := atlas.PlaceIn(len(of.Rows), len(at.Rows), page, of.Chosen)
	for i, row := range of.Rows[turn.From:turn.To] {
		r := at.Rows[i]
		s.listedIn(r, at.Columns[0], row.Name, namePx, canvas.SansBold)
		s.listedIn(r, at.Columns[1], row.Formula, listPx, canvas.Sans)
		s.listedIn(r, at.Columns[2], row.System, listPx, canvas.Sans)
		s.listedIn(r, at.Columns[3], s.gemstonesIn(row, at.Columns[3].Room), listPx, canvas.Sans)
		s.Ruled(r.Min.X, r.Max.X, r.Max.Y)
		s.Spot(r, OpenMineralAt, row.At)
	}
	s.Turning(turn, atlas.Button{Label: of.Order, Act: SortMinerals})
	return s.Finish(h)
}

// listLines is how many lines stand in a row of the list.
const listLines = 2

// listedIn draws words in a column of a row, on two lines where one is too short and on as many
// as the row holds where two are.
func (s *sheet) listedIn(r image.Rectangle, c atlas.Column, words string, px int, st canvas.Style) {
	const near = 34 // from line to line of three
	step := 42
	lines := s.linesOf(words, c.Room, listLines, &px, st)
	if lines == nil {
		px, step = smallest, near
		if lines = s.Parted(words, c.Room, px, st); len(lines) > r.Dy()/step {
			s.Cut = append(s.Cut, words)
			lines = lines[:listLines]
		}
	}
	y := r.Min.Y + (r.Dy()-(len(lines)-1)*step)/2 + screens.LabelDrop(px)
	for i, l := range lines {
		s.Label(l, image.Pt(c.X, y+i*step), c.Room, px, st, canvas.Start)
	}
}

// gemstonesIn are a mineral's gemstones in words, as many as have room with how many more.
func (s *sheet) gemstonesIn(row application.MineralRow, room int) string {
	if row.None != "" {
		return row.None
	}
	all := row.Gemstones
	for n := len(all); n > 1; n-- {
		words := strings.Join(all[:n], ", ")
		if n < len(all) {
			words += fmt.Sprintf(" and %d more", len(all)-n)
		}
		if len(s.Broken(words, room, smallPx, canvas.Sans)) <= listLines {
			return words
		}
	}
	if len(all) > 1 {
		return fmt.Sprintf("%s and %d more", all[0], len(all)-1)
	}
	return all[0]
}

// Mineral draws one mineral (FR-031). says is what came of asking for its article, empty for
// nothing.
func (p *Painter) Mineral(h worded.Head, of application.MineralPage, says string) atlas.Drawn {
	s, at := p.head(h), p.g.Minerals.One
	p.credited(s, of.Likeness, of.Credit, at.Photo)
	y := s.madeOf(of)
	words := at.Words
	if words.TitleY == 0 {
		words.TitleY = y
	} else {
		s.builtUnder(of, y)
	}
	s.Passages(of.Words, of.Must, words)
	s.Rows(of.Rows, at.Rows.Column, at.Rows.TitleY, at.Rows.Step, at.Rows.Limit, underPx)
	p.itsGemstones(s, of, at.Gemstones)
	buttons := []atlas.Button{{Label: allFigures, Act: MineralFigures}}
	if of.Built != "" {
		buttons = append(buttons, atlas.Button{Label: of.Built, Act: ItsAtoms})
	}
	if of.Light {
		buttons = append(buttons, atlas.Button{Label: itsLight, Act: RayInMineral})
	}
	s.Stepped(buttons, says)
	return s.Finish(h)
}

// madeOf draws a mineral's formula and its class beside its photograph; it answers the
// baseline of what goes under them.
func (s *sheet) madeOf(of application.MineralPage) int {
	const (
		large, least, partedPx, partedStep = 84, atlas.FigurePx, atlas.LabelPx, 52
		classDown, classPx, classStep      = 60, atlas.SmallPx, 48
		most, under                        = 4, 8
	)
	at := s.g.Minerals.One.Formula
	y := at.TitleY
	if px := s.Fitting(of.Formula.Value, at.Room, canvas.SansBold, large, least); s.WidthOf(of.Formula.Value, px, canvas.SansBold) <= at.Room {
		s.Label(of.Formula.Value, image.Pt(at.X, y), at.Room, px, canvas.SansBold, canvas.Start)
	} else {
		y = s.g.Minerals.One.Photo.Min.Y + partedPx
		for i, l := range s.Parted(of.Formula.Value, at.Room, partedPx, canvas.SansBold) {
			if i > 0 {
				y += partedStep
			}
			s.Label(l, image.Pt(at.X, y), at.Room, partedPx, canvas.SansBold, canvas.Start)
		}
	}
	return s.Para(of.Class, image.Pt(at.X, y+classDown), at.Room, most, classPx, classStep) + under
}

// builtUnder draws how a photographed mineral is built in what is left under its class.
func (s *sheet) builtUnder(of application.MineralPage, y int) {
	const up, least, word = 30, 180, 36
	at := s.g.Minerals.One
	r := image.Rect(at.Formula.X, y-up, at.Formula.X+at.Formula.Room, at.Foot)
	if !of.Photographed || !of.Crystal.Crystal || r.Dy() < least {
		return
	}
	art := r
	art.Max.Y -= word
	said := "How its atoms stand"
	if DrawCrystal(s.Canvas, art, of.Crystal) {
		said = marked + ": its system"
	}
	s.Label(said, image.Pt(r.Min.X+r.Dx()/2, r.Max.Y), r.Dx(), smallest, canvas.Sans, canvas.Middle)
}

// itsGemstones draws a mineral's gemstones, each of which opens its own page.
func (p *Painter) itsGemstones(s *sheet, of application.MineralPage, at layout.Band) {
	s.Barred(at.Bar, "Its gemstones")
	if of.None != "" {
		s.Word(of.None, image.Rect(at.Bar.Min.X, at.Tiles[0].Min.Y, at.Bar.Max.X, at.Tiles[0].Max.Y))
	}
	p.tiled(s, of.Gemstones, at.Tiles, underPx, OpenGemstone)
	if of.More != "" {
		s.Choice(at.Tiles[len(at.Tiles)-1], of.More, false, MoreGemstones, 0)
	}
}

// Everything draws a page of everything held of a stone (FR-023). own are the acts that go to
// its page, to its mineral's and to the light in it.
func (p *Painter) Everything(h worded.Head, of application.SheetPage, page int, own SheetActs) atlas.Drawn {
	s, at := p.head(h), p.g.Gemstones
	turn := s.Sheets(of.Groups, at.Columns, at.Foot, page)
	buttons := []atlas.Button{{Label: of.Back, Act: own.Back}}
	if of.Mineral != "" {
		buttons = append(buttons, atlas.Button{Label: of.Mineral, Act: own.Mineral})
	}
	if of.Light {
		buttons = append(buttons, atlas.Button{Label: itsLight, Act: own.Light})
	}
	buttons = append(buttons, atlas.Button{Label: aboutFigures, Act: atlas.Behind})
	if turn.Pages > 1 {
		buttons = append(buttons, atlas.Button{Label: fmt.Sprintf("Page %d of %d", turn.Page+1, turn.Pages), Act: atlas.Turn, At: (turn.Page + 1) % turn.Pages})
	}
	s.Pressed(s.g.Along(len(buttons)), buttons...)
	return s.Finish(h)
}

// SheetActs are what the buttons of that page ask for.
type SheetActs struct{ Back, Mineral, Light atlas.Act }

// Those of a gemstone's and of a mineral's.
var (
	GemstoneSheet = SheetActs{BackToGemstone, ItsMineral, ItsLight}
	MineralSheet  = SheetActs{Back: BackToMineral, Light: RayInMineral}
)
