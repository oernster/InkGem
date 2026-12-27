package app

import (
	"errors"
	"image"
	"slices"
	"strings"
	"testing"
	"time"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/writing"

	"inkgem/internal/application"
	"inkgem/internal/domain/collection"
	"inkgem/internal/domain/gems"
	"inkgem/internal/ui/layout"
	"inkgem/internal/ui/paint"
	"inkgem/testkit"
)

func (p drawn) Mine(h worded.Head, of application.MyStonesPage, page int) atlas.Drawn {
	return p.Said(p.Painter.Mine(h, of, page), "my stones: %s, page %d; %s", of.Title, page, of.Warns)
}

func (p drawn) OneOfMine(h worded.Head, of application.MyStonePage) atlas.Drawn {
	said := ""
	for _, l := range of.Lines {
		said += l.Label + " " + l.Value + "; "
	}
	name, from := of.Boxes[application.NameBox].Words, of.Boxes[application.FromBox].Words
	return p.Said(p.Painter.OneOfMine(h, of), "my stone: ink %d and %d, typed %q; %s%s", len(name.Strokes), len(from.Strokes), name.Typed, said, of.Warns)
}

// Rewritten is drawn beside the frame, which says what was drawn whole.
func (p drawn) Rewritten(frame *image.RGBA, box int, w ink.Words, part image.Rectangle) {
	p.Painter.Rewritten(image.NewRGBA(frame.Rect), box, w, part)
}

func (p drawn) Measure(h worded.Head, of application.EntryPage) atlas.Drawn {
	return p.Said(p.Painter.Measure(h, of), "measure: %s, %s; %s", of.Title, of.Typed, of.Refused)
}

func (p drawn) TypedWords(h worded.Head, of application.WordsPage) atlas.Drawn {
	return p.Said(p.Painter.TypedWords(h, of), "words: %s, %q", of.Title, of.Typed)
}

func (p drawn) Kinds(h worded.Head, of application.FamiliesPage, page int) atlas.Drawn {
	return p.Said(p.Painter.Kinds(h, of, page), "kinds: page %d", page)
}

func (p drawn) ShapesOfMine(h worded.Head, now collection.Shape) atlas.Drawn {
	return p.Said(p.Painter.ShapesOfMine(h, now), "shapes: %v", now)
}

func (p drawn) ColoursOfMine(h worded.Head, now gems.Colour) atlas.Drawn {
	return p.Said(p.Painter.ColoursOfMine(h, now), "colours: %v", now)
}

func (p drawn) Removal(h worded.Head, of application.RemovalPage) atlas.Drawn {
	return p.Said(p.Painter.Removal(h, of), "remove: %s", of.Called)
}

func (p drawn) CopyMade(h worded.Head, of application.CopiedPage) atlas.Drawn {
	return p.Said(p.Painter.CopyMade(h, of), "copied: %s", of.Path)
}

// The lines of a stone in their order.
const (
	kindAt = iota
	shapeAt
	lengthAt
	widthAt
	colourAt = 9
)

// own is the app running with the emerald kept, on the subject's list.
func own(t *testing.T, stones ...collection.Stone) *rig {
	t.Helper()
	r := newRig(t)
	if err := r.mine.Write(stones); err != nil {
		t.Fatal(err)
	}
	r.start()
	r.Sees("front")
	r.Does(atlas.Open, slices.Index(application.Subjects, application.Collection))
	return r
}

// line draws a line across a box of the stone showing, all of it taken by the app.
func (r *rig) line(box application.StoneBox, nib surface.Nib) {
	r.T.Helper()
	b := layout.For(r.Screen.Layout()).Collection.One.Boxes[box].Area
	y := (b.Min.Y + b.Max.Y) / 2
	r.Screen.Stroke(nib, image.Pt(b.Min.X+100, y), image.Pt(b.Min.X+250, y+3), image.Pt(b.Min.X+400, y))
	commonkit.Eventually(r.T, "the pen's movements taken", func() bool { return len(r.Screen.Pens()) == 0 })
}

// again has the page drawn whole again, to see what is on it.
func (r *rig) again(parts ...string) {
	r.T.Helper()
	r.Screen.Turn(r.T, r.Screen.Layout())
	r.Sees(parts...)
}

// FR-083, FR-085, FR-087: a stone is added, each line of it leads to where it is set and back,
// a figure that cannot be is refused and all of it is kept.
func TestAStoneIsEntered(t *testing.T) {
	t.Parallel()
	r := own(t)
	r.Sees("my stones: Your own stones go here")
	r.Does(paint.AddMine, 0)
	r.Sees("my stone: ink 0 and 0", "Length not set")
	pad := func(types string) {
		t.Helper()
		r.Press(paint.MineKey, layout.Portrait.Identify.Pad.Keys(), types, keys.Typing)
	}
	r.Does(paint.ChangeMine, lengthAt)
	r.Sees("measure: Length of your stone, ;")
	pad("0")
	r.Sees("your stone, 0;")
	r.Does(paint.PutMine, 0)
	r.Sees("0 is not taken")
	r.Press(paint.MineKey, layout.Portrait.Identify.Pad.Keys(), "", keys.Delete)
	r.Sees("your stone, ;")
	pad("9")
	r.Sees("your stone, 9;")
	r.Does(paint.PutMine, 0)
	r.Sees("Length 9 mm")
	r.Does(paint.ChangeMine, lengthAt)
	r.Sees("your stone, 9;")
	r.Does(paint.NotMeasured, 0)
	r.Sees("Length not set")
	r.Does(paint.ChangeMine, shapeAt)
	r.Sees("shapes: Not known")
	r.Does(paint.SetMyShape, int(collection.Pear))
	r.Sees("Shape Pear")
	r.Does(paint.ChangeMine, colourAt)
	r.Sees("colours: not set")
	r.Does(paint.SetMyColour, int(gems.Blue))
	r.Sees("Colour blue")
	r.Does(paint.ChangeMine, kindAt)
	r.Sees("kinds: page -1")
	r.Does(atlas.Turn, 1)
	r.Sees("kinds: page 1")
	r.Does(atlas.Turn, 0)
	r.Sees("kinds: page 0")
	r.Does(paint.SayKind, slices.IndexFunc(testkit.Sources().Stones.Stones, func(s gems.Stone) bool { return s.ID == "diamond" }))
	r.Sees("Said to be Diamond")
	r.Does(paint.ChangeMine, kindAt)
	r.Sees("kinds:")
	r.Does(paint.NoKind, 0)
	r.Sees("Said to be Not known", "Shape Pear", "Colour blue")
	r.Does(paint.TypeMine, int(application.NameBox))
	r.Sees(`words: Its name, ""`)
	board := layout.Portrait.Collection.Words.Keys
	r.Press(paint.MineKey, board, "b", keys.Typing)
	r.Sees(`"b"`)
	r.Does(paint.PutMine, 0)
	r.Sees(`typed "b"`)
	r.Does(paint.ClearMine, int(application.NameBox))
	r.Sees(`typed ""`)
	kept, _ := r.mine.Read()
	if len(kept) != 1 || kept[0].Shape != collection.Pear || kept[0].Colour != gems.Blue {
		t.Errorf("kept %+v", kept)
	}
}

// FR-085: the pen writes in the boxes with only the box shown again; what it wrote is saved by
// itself, whichever way up it was written; the eraser end rubs it out.
func TestWritingAStonesName(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	save := make(chan time.Time)
	r.after = func(d time.Duration) <-chan time.Time {
		if d == writing.SaveAfter {
			return save
		}
		return time.After(d)
	}
	r.start()
	r.Sees("front")
	r.Does(atlas.Open, slices.Index(application.Subjects, application.Collection))
	r.Sees("my stones")
	if writes, _ := r.Screen.Writing(); writes {
		t.Error("the pen writes on the list")
	}
	r.Does(paint.AddMine, 0)
	r.Sees("my stone: ink 0 and 0")
	r.line(application.NameBox, surface.Plain)
	select {
	case save <- time.Time{}:
	case <-time.After(commonkit.WaitLimit):
		t.Fatal("the app does not wait to save")
	}
	commonkit.Eventually(t, "it is saved", func() bool { return r.mine.Writes() == 1 })
	for _, p := range r.Screen.Parts() {
		if !p.In(layout.Portrait.Collection.One.Boxes[application.NameBox].Area) {
			t.Errorf("%v was shown again", p)
		}
	}
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("my stone: ink 1 and 0")
	r.line(application.FromBox, surface.Plain)
	r.again("my stone: ink 1 and 1")
	kept, _ := r.mine.Read()
	if len(kept) != 1 || len(kept[0].From.Strokes) != 1 {
		t.Errorf("as the page was left it kept %+v", kept)
	}
	r.Screen.Turn(t, surface.Portrait) // where it was written
	r.Sees("my stone: ink 1 and 1")
	r.line(application.NameBox, surface.Nib{Rubber: true})
	r.again("my stone: ink 0 and 1")
	r.Does(paint.ClearMine, int(application.FromBox))
	r.Sees("my stone: ink 0 and 0")
}

// FR-094: handwriting that cannot be saved is said on the page and stays on it.
func TestAStonesNameThatCannotBeSaved(t *testing.T) {
	t.Parallel()
	r := own(t, testkit.Emerald(1))
	r.Sees("my stones: 1 stone")
	r.Does(paint.OpenMine, 1)
	r.Sees("my stone: ink 1 and 0")
	r.mine.Fail(nil, errors.New("no room is left"), nil)
	r.line(application.NameBox, surface.Plain)
	r.again("my stone: ink 2 and 0", "Not saved")
	r.mine.Fail(nil, nil, nil)
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("my stones: 1 stone")
	kept, _ := r.mine.Read()
	if len(kept[0].Name.Strokes) != 2 {
		t.Errorf("kept %d strokes", len(kept[0].Name.Strokes))
	}
}

// FR-084, FR-088, FR-089, FR-093: each button of the list and of a stone does what it says.
func TestTheButtonsOfAStone(t *testing.T) {
	t.Parallel()
	r := own(t, collection.Stone{ID: 2}, testkit.Emerald(1))
	r.Sees("my stones: 2 stones")
	r.Does(paint.TurnMine, 0)
	r.Sees("my stones: 2 stones")
	r.Does(paint.CopyMine, 0)
	r.Sees("copied: " + testkit.CopyPath)
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("my stones: 2 stones")
	r.Does(paint.OpenMine, 1)
	r.Sees("Said to be Emerald")
	r.Does(atlas.Move, 1)
	r.Sees("Said to be Not known")
	r.Does(atlas.Move, -1)
	r.Sees("Said to be Emerald")
	r.Does(atlas.Go, atlas.NavNotes)
	r.Sees("notebook Your emerald, 2.31 ct")
	r.Pens(writing.Finish, 0)
	r.Sees("Said to be Emerald")
	r.Does(paint.AskRemoval, 0)
	r.Sees("remove: Emerald, 2.31 ct")
	r.Does(paint.SeeMine, 0)
	r.Sees("Said to be Emerald")
	r.Does(paint.FitMine, 0)
	r.Sees("what fits:")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
	r.Does(atlas.Open, slices.Index(application.Subjects, application.Collection))
	r.Sees("my stones: 2 stones")
	r.Does(paint.OpenMine, 1)
	r.Sees("Said to be Emerald")
	r.Does(paint.AboutMine, 0)
	r.Sees("Emerald")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
	r.Does(atlas.Open, slices.Index(application.Subjects, application.Collection))
	r.Sees("my stones: 2 stones")
	r.Does(paint.OpenMine, 1)
	r.Sees("Said to be Emerald")
	r.Does(paint.AskRemoval, 0)
	r.Sees("remove:")
	r.Does(paint.RemoveMine, 0)
	r.Sees("my stones: 1 stone")
}

// Every line of the words above is one of a stone's.
func TestTheLinesAreInTheirOrder(t *testing.T) {
	t.Parallel()
	r := own(t, testkit.Emerald(1))
	r.Sees("my stones")
	r.Does(paint.OpenMine, 1)
	said := r.Sees("my stone").Kind
	for i, label := range map[int]string{kindAt: "Said to be", shapeAt: "Shape", lengthAt: "Length", widthAt: "Width", colourAt: "Colour"} {
		if at := strings.Split(strings.SplitN(said, "; ", 2)[1], "; ")[i]; !strings.HasPrefix(at, label) {
			t.Errorf("line %d is %q", i, at)
		}
	}
}
