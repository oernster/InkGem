package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/writing"

	"inkgem/internal/application"
	"inkgem/internal/domain/collection"
	"inkgem/internal/domain/gems"
	"inkgem/internal/ui/paint"
)

// collectionPainter draws the pages of the reader's own stones.
type collectionPainter interface {
	Mine(h worded.Head, of application.MyStonesPage, page int) atlas.Drawn
	OneOfMine(h worded.Head, of application.MyStonePage) atlas.Drawn
	Rewritten(frame *image.RGBA, box int, w ink.Words, part image.Rectangle)
	Measure(h worded.Head, of application.EntryPage) atlas.Drawn
	TypedWords(h worded.Head, of application.WordsPage) atlas.Drawn
	Kinds(h worded.Head, of application.FamiliesPage, page int) atlas.Drawn
	ShapesOfMine(h worded.Head, now collection.Shape) atlas.Drawn
	ColoursOfMine(h worded.Head, now gems.Colour) atlas.Drawn
	Removal(h worded.Head, of application.RemovalPage) atlas.Drawn
	CopyMade(h worded.Head, of application.CopiedPage) atlas.Drawn
}

func (a *pages) collection(p Painter, _ string) atlas.Drawn {
	desk := a.desk
	desk.KeepAgain()
	h := desk.Head()
	switch desk.MyView() {
	case application.MyStone:
		return p.OneOfMine(h, desk.TheStone())
	case application.MyFigure:
		return p.Measure(h, desk.TheMeasure())
	case application.MyWords:
		return p.TypedWords(h, desk.TheWords())
	case application.MyKind:
		return p.Kinds(h, desk.TheKinds(), a.view.page)
	case application.MyShape:
		return p.ShapesOfMine(h, desk.MyShapeIs())
	case application.MyColour:
		return p.ColoursOfMine(h, desk.MyColourIs())
	case application.MyRemoval:
		return p.Removal(h, desk.TheRemoval())
	case application.MyCopy:
		return p.CopyMade(h, desk.TheCopied())
	}
	return p.Mine(h, desk.TheMine(), a.view.page)
}

// collectionTap answers a tap on one of them. The gemstones open at the one the stone is said to
// be; every other list at its first page.
func (a *pages) collectionTap(p Painter, s atlas.Spot, _ image.Point) {
	desk := a.desk
	desk.HeardMine()
	a.view = view{}
	switch s.Act {
	case paint.AddMine:
		desk.AddMine()
	case paint.OpenMine:
		desk.OpenMine(s.At)
	case paint.TurnMine:
		desk.TurnMine()
	case paint.CopyMine:
		desk.CopyMine()
	case paint.TypeMine:
		desk.TypeWords(application.StoneBox(s.At))
	case paint.ClearMine:
		desk.ClearWords(application.StoneBox(s.At))
	case paint.ChangeMine:
		desk.ChangeLine(s.At)
		a.view.page = -1 // of what it is said to be
	case paint.FitMine:
		desk.FitMine()
	case paint.AboutMine:
		desk.AboutMine()
	case paint.AskRemoval:
		desk.AskRemoval()
	case paint.RemoveMine:
		desk.RemoveMine()
	case paint.SeeMine:
		desk.SeeMine()
	case paint.MineKey:
		at := p.Geometry()
		board := at.Collection.Words.Keys
		if desk.MyView() == application.MyFigure {
			board = at.Identify.Pad.Keys()
		}
		desk.TypeMine(board[s.At].Types, board[s.At].Does == keys.Delete)
	case paint.PutMine:
		desk.PutMine()
	case paint.NotMeasured:
		desk.NotMeasured()
	case paint.SayKind:
		desk.SayKind(s.At)
	case paint.NoKind:
		desk.NoKind()
	case paint.SetMyShape:
		desk.SetMyShape(collection.Shape(s.At))
	case paint.SetMyColour:
		desk.SetMyColour(gems.Colour(s.At))
	}
}

// stoneBoxes are the boxes of the stone showing as the shared ones are written in. What is
// written is saved by itself.
type stoneBoxes struct {
	desk    *application.Desk
	painter Painter
}

// Boxes are those of the page showing; nil for one with none.
func (a *pages) Boxes(l surface.Layout) writing.Boxed {
	if a.desk.Page().Subject != application.Collection || a.desk.MyView() != application.MyStone {
		return nil
	}
	return stoneBoxes{a.desk, a.painters.For(l)}
}

func (b stoneBoxes) Boxes() []writing.Box {
	boxes := b.painter.Geometry().Collection.One.Boxes
	return boxes[:]
}

func (b stoneBoxes) Words(i int) ink.Words  { return b.desk.MyWordsIn(application.StoneBox(i)) }
func (b stoneBoxes) Put(i int, w ink.Words) { b.desk.WriteMine(application.StoneBox(i), w) }

func (b stoneBoxes) Jot(i int) *notebook.Notebook { return b.desk.Kit().Jot(b.Words(i).Strokes) }

func (b stoneBoxes) Draw(frame *image.RGBA, i int, w ink.Words, part image.Rectangle) {
	b.painter.Rewritten(frame, i, w, part)
}

func (b stoneBoxes) Keep() (says bool) { return b.desk.KeepMine() }
