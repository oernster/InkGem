package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"

	. "inkgem/internal/application"
	"inkgem/internal/domain/collection"
	"inkgem/internal/domain/gems"
	"inkgem/testkit"
)

// owning is the desk with stones kept from before, the list showing.
func owning(t *testing.T, stones ...collection.Stone) desk {
	t.Helper()
	d := opened()
	if err := d.own.Write(stones); err != nil {
		t.Fatal(err)
	}
	return d.again()
}

// again is the desk after a restart, the list showing.
func (d desk) again() desk {
	d.Desk = Open(testkit.Sources(), d.kept, d.books, d.own.Cabinet(), d.log)
	d.Show(Collection)
	return d
}

// line is where a line of the stone showing stands and value what it says.
func (d desk) line(label string) int {
	return slices.IndexFunc(d.TheStone().Lines, func(l StoneLine) bool { return l.Label == label })
}

func (d desk) value(label string) string { return d.TheStone().Lines[d.line(label)].Value }

// types enters words on the board or the pad showing and sets them.
func (d desk) types(words string) {
	for _, l := range words {
		d.TypeMine(string(l), false)
	}
	d.PutMine()
}

func (d desk) sets(label, figure string) {
	d.ChangeLine(d.line(label))
	d.types(figure)
}

func (d desk) numbers() (of []int) {
	for _, c := range d.TheMine().Cards {
		of = append(of, c.Number)
	}
	return of
}

// FR-083: with none the page says what to do; a stone added is there after a restart, the
// latest first until the heaviest are asked for.
func TestTheListOfMyStones(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Collection)
	page := d.TheMine()
	same(t, "with none", page.Title+", "+page.Says, "Your own stones go here, ")
	same(t, "what to do", strings.HasPrefix(page.Empty[0], "Tap Add a stone."), true)
	d.AddMine()
	same(t, "a new one is not kept yet", len(d.TheMine().Cards), 0)
	same(t, "it stands alone", d.TheStone().Alone, true)
	d.sets("Mass", "2.31")
	d.First()
	same(t, "one", d.TheMine().Title+": "+d.TheMine().Says, "1 stone: 2.31 carats, kinds as you gave them, life size")
	d.AddMine()
	d.sets("Length", "4")
	d = d.again()
	page = d.TheMine()
	same(t, "two", page.Title+": "+page.Says, "2 stones: 2.31 carats in the 1 weighed, kinds as you gave them, life size")
	same(t, "the latest first", slices.Equal(d.numbers(), []int{2, 1}), true)
	same(t, "one not weighed", page.Cards[0].Mass+", "+page.Cards[0].Kind, "not weighed, Not known")
	d.TurnMine()
	same(t, "the heaviest first", d.TheMine().Heaviest && slices.Equal(d.numbers(), []int{1, 2}), true)
	d.TurnMine()
	same(t, "the latest again", slices.Equal(d.numbers(), []int{2, 1}), true)
	same(t, "none weighed", owning(t, collection.Stone{ID: 1}).TheMine().Says, "Kinds as you gave them, life size")
}

// FR-085: each thing a stone holds is as entered after a restart, handwriting included; any of
// it may be left out again.
func TestWhatAStoneHolds(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Collection)
	d.AddMine()
	d.WriteMine(NameBox, ink.Words{Strokes: testkit.Line(0)})
	d.KeepMine()
	d.TypeWords(FromBox)
	same(t, "the board", d.TheWords().Title+": "+d.TheWords().Says, "Came from: You can write it with the pen in its box as well.")
	d.types("a gem fair")
	d.ChangeLine(d.line("Said to be"))
	same(t, "its title", d.Head().Title, "What is it said to be?")
	d.SayKind(slices.IndexFunc(d.Stones.Stones, func(s gems.Stone) bool { return s.ID == "emerald" }))
	d.ChangeLine(d.line("Shape"))
	d.SetMyShape(collection.Octagon)
	d.ChangeLine(d.line("Colour"))
	d.SetMyColour(gems.Green)
	want := testkit.Emerald(1)
	for label, figure := range map[string]string{"Length": "9.1", "Width": "7.2", "Depth": "5.0", "Mass": "2.31", "Index": "1.580", "Second index": "1.586", "Specific gravity": "2.72"} {
		d.sets(label, figure)
	}
	d = d.again()
	d.OpenMine(1)
	page := d.TheStone()
	var said []string
	for _, l := range page.Lines {
		said = append(said, l.Label+" "+l.Value)
	}
	same(t, "every line", strings.Join(said, "; "), "Said to be Emerald; Shape Octagon; Length 9.1 mm; Width 7.2 mm; Depth 5.0 mm; Mass 2.31 ct; Index 1.580; Second index 1.586; Specific gravity 2.72; Colour green")
	same(t, "its handwriting", len(page.Boxes[NameBox].Words.Strokes), len(want.Name.Strokes))
	same(t, "the ink", page.Boxes[NameBox].Words.Strokes[0].Points[0], want.Name.Strokes[0].Points[0])
	same(t, "where it came from", page.Boxes[FromBox].Words.Typed, "a gem fair")
	same(t, "the button", page.About, "About emerald")

	d.ChangeLine(d.line("Said to be"))
	same(t, "what it is said to be is marked", chosen(d.TheKinds()), "Emerald")
	d.NoKind()
	d.ChangeLine(d.line("Mass"))
	d.NotMeasured()
	d.ClearWords(NameBox)
	d.ClearWords(NameBox) // of nothing
	d = d.again()
	d.OpenMine(1)
	page = d.TheStone()
	same(t, "left out", d.value("Said to be")+", "+d.value("Mass")+page.About, "Not known, not set")
	same(t, "no name", page.Boxes[NameBox].Words.Empty(), true)
	same(t, "the shape chosen", d.MyShapeIs(), collection.Octagon)
	same(t, "the colour chosen", d.MyColourIs(), gems.Green)
}

// chosen are the gemstones that stand marked.
func chosen(of FamiliesPage) (names string) {
	for _, row := range of.Rows {
		for _, part := range row {
			for _, g := range part.Of {
				if g.On {
					names += g.Name
				}
			}
		}
	}
	return names
}

// FR-085: words typed take the place of those by hand, which is said; none typed leaves them.
func TestTypingOverHandwriting(t *testing.T) {
	t.Parallel()
	d := owning(t, testkit.Emerald(1))
	d.OpenMine(1)
	d.TypeWords(NameBox)
	same(t, "said", d.TheWords().Says, "What you type takes the place of what you wrote by hand.")
	d.PutMine()
	same(t, "the ink stays", len(d.MyWordsIn(NameBox).Strokes), 1)
	d.TypeWords(NameBox)
	d.TypeMine("q", false)
	d.TypeMine("", true)
	d.types("the one")
	same(t, "typed", d.MyWordsIn(NameBox).Typed, "the one")
	same(t, "the ink is gone", len(d.MyWordsIn(NameBox).Strokes), 0)
	d.TypeWords(NameBox)
	same(t, "it stands on the board", d.TheWords().Typed, "the one")
	d.TypeMine("x", false)
	d.SeeMine()
	same(t, "let go", d.MyWordsIn(NameBox).Typed, "the one")
}

// FR-086: every page of the collection is marked "Yours" and says that InkGem has not checked
// it.
func TestEveryPageIsYours(t *testing.T) {
	t.Parallel()
	d := owning(t, testkit.Emerald(1))
	for name, to := range map[string]func(){
		"the list": d.First, "a stone": d.SeeMine, "a figure": func() { d.ChangeLine(2) }, "its kind": func() { d.ChangeLine(0) }, "its shape": func() { d.ChangeLine(1) },
		"its colour": func() { d.ChangeLine(9) }, "its name": func() { d.TypeWords(NameBox) }, "removing": d.AskRemoval, "the copy": d.CopyMine,
	} {
		d.OpenMine(1)
		to()
		h := d.Head()
		same(t, name, h.Kind == "Yours" && strings.Contains(h.Credit, "InkGem has not checked it."), true)
	}
}

// FR-087: 0 and 1000 mm are refused with the words; what was there before stays.
func TestAFigureOfAStoneThatCannotBe(t *testing.T) {
	t.Parallel()
	d := owning(t, testkit.Emerald(1))
	d.OpenMine(1)
	for _, figure := range []string{"0", "1000"} {
		d.sets("Length", figure)
		page := d.TheMeasure()
		same(t, "still asked", page.Title+": "+page.Typed, "Length of your stone: "+figure)
		same(t, "refused", page.Refused, figure+" is not taken: it is not from 0.1 to 999.9 mm. Nothing is changed.")
		d.SeeMine()
		same(t, "what was there", d.value("Length"), "9.1 mm")
	}
	d.ChangeLine(d.line("Mass"))
	same(t, "a mass", d.TheMeasure().Range, "It may be from 0.01 to 99,999.99 ct.")
	d.types("99999.99")
	d.ChangeLine(d.line("Mass"))
	same(t, "the heaviest, ready to be typed over", d.TheMeasure().Typed, "99999.99")
	d.PutMine()
	same(t, "it is as it was", d.value("Mass"), "99,999.99 ct")
}

// FR-083: the arrows go round the stones in the order of the list; what is kept of the page is
// the stone's number and not its place.
func TestFromStoneToStone(t *testing.T) {
	t.Parallel()
	d := owning(t, collection.Stone{ID: 9}, testkit.Emerald(4), collection.Stone{ID: 2})
	d.Move(1)
	same(t, "nothing stands after the list", d.MyView(), MyStones)
	d.OpenMine(4)
	for _, want := range []int{2, 9} {
		d.Move(1)
		same(t, "the next", d.Page().Collection.Stone, want)
	}
	d.Move(-1)
	d.TurnMine()
	d.Move(-1)
	same(t, "before it with the heaviest first", d.Page().Collection.Stone, 9)
	d.First()
	same(t, "the one last looked at", d.TheMine().Chosen, 1)
	d.OpenMine(4)
	d.AboutMine()
	same(t, "the gemstone's own page", d.Page().Subject, Gemstones)
	d.Show(Collection)
	same(t, "back on the list at the stone", d.TheMine().Cards[d.TheMine().Chosen].Number, 4)
}

// FR-006, FR-083: a page kept opens again; one of a stone that is gone opens on the list and
// so does one a later version kept.
func TestPagesOfMyStonesKept(t *testing.T) {
	t.Parallel()
	d := owning(t, testkit.Emerald(1))
	d.OpenMine(1)
	d.Keep()
	d.OpenMine(1)
	d.TypeWords(NameBox)
	d.types("a green one")
	d.Keep()
	rows, _ := d.Bookmarks()
	same(t, "their names", rows[0].Name, "a green one")
	for what, at := range map[string]CollectionAt{
		"one gone": {View: MyStone, Stone: 7}, "a figure of none": {View: MyFigure, Stone: 1, Of: collection.Figures}, "a copy": {View: MyCopy, Stone: 1}, "a view there is none of": {View: 99, Stone: 1},
	} {
		d.kept.State.Bookmarks = []Page{{Subject: Collection, Collection: at}}
		d = d.again()
		d.Return(0)
		same(t, what, d.MyView(), MyStones)
		same(t, what+": its name", d.Head().Title, "My collection")
	}
}

// FR-089: two stones both said to be emerald have separate pages of notes, which "Everything
// you wrote" lists and opens; a stone not yet kept is kept once it is written of.
func TestNotesOfMyStones(t *testing.T) {
	t.Parallel()
	d := owning(t, testkit.Emerald(2), testkit.Emerald(1))
	notes := func(number int) *ink.Book {
		b, err := d.books.Read("mine-" + string(rune('0'+number)))
		if err != nil {
			t.Fatal(err)
		}
		return &b
	}
	d.OpenMine(1)
	same(t, "a stone has notes", d.Head().Notes, "Notes")
	d.writes(t)
	same(t, "of the first", notes(1).Written(), 1)
	same(t, "of the second", notes(2).Written(), 0)
	d.First()
	same(t, "the list has none", d.Head().Notes, "")
	d.AddMine()
	d.writes(t)
	same(t, "the new one is kept", slices.Equal(d.numbers(), []int{3, 2, 1}), true)
	same(t, "and its notes are its own", notes(3).Written(), 1)
	same(t, "a stone's name", d.Head().Title, "My collection")
	d = d.again()
	same(t, "everything written", len(d.Notes()), 2)
	for i := range d.Notes() {
		d.Show(Collection)
		d.OpenNotes(i)
		same(t, "a line opens its stone", d.MyView() == MyStone && notes(d.Page().Collection.Stone).Written() == 1, true)
	}
	if err := d.books.Write("mine-8", *notes(1)); err != nil { // of a stone that is gone
		t.Fatal(err)
	}
	same(t, "notes of none are not listed", len(d.again().Notes()), 2)
}

// writes puts a line on the pages of notes of what is showing.
func (d desk) writes(t *testing.T) {
	t.Helper()
	n := d.Write()
	for _, st := range testkit.Line(0) {
		n.Down(st.Points[0], surface.Plain)
		n.Moved(st.Points[1], surface.Plain)
		n.Up()
	}
	if save := n.Saving(); save == nil || save() != nil {
		t.Fatal("the notes are not saved")
	}
	n.Saved(nil)
	d.Wrote()
}
