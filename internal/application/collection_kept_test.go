package application_test

import (
	"errors"
	"strings"
	"testing"

	"remarkablepro-common/domain/ink"

	. "inkgem/internal/application"
	"inkgem/internal/domain/collection"
	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/identify"
	"inkgem/testkit"
)

var errFull = errors.New("no room is left")

const (
	unsaved = "Not saved: the tablet could not write it. What you entered is still here."
	unread  = "Your collection could not be read. The old file is kept beside a new one."
)

// FR-094: what cannot be saved is said and logged; it stays on the screen and is saved with
// the next thing or the next page once there is room.
func TestAStoneThatCannotBeSaved(t *testing.T) {
	t.Parallel()
	d := owning(t, testkit.Emerald(1))
	d.OpenMine(1)
	d.own.Fail(nil, errFull, nil)
	d.sets("Mass", "3")
	same(t, "what was entered", d.value("Mass"), "3 ct")
	same(t, "said", d.TheStone().Warns, unsaved)
	same(t, "logged", d.log.Says(errFull.Error()), true)
	d.First()
	same(t, "on the list too", d.TheMine().Warns, unsaved)
	d.KeepAgain()
	same(t, "still", d.TheMine().Warns, unsaved)
	d.own.Fail(nil, nil, nil)
	d.KeepAgain()
	same(t, "saved", d.TheMine().Warns, "")
	writes := d.own.Writes()
	d.KeepAgain()
	same(t, "nothing is written again", d.own.Writes(), writes)
	d = d.again()
	d.OpenMine(1)
	same(t, "after a restart", d.value("Mass"), "3 ct")
}

// FR-094: what the pen wrote is kept when asked; whether the page has something else to say is
// answered, so that it is drawn again.
func TestHandwritingThatCannotBeSaved(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Collection)
	d.AddMine()
	d.WriteMine(NameBox, ink.Words{})
	same(t, "nothing written is no stone", len(d.numbers()), 0)
	d.WriteMine(NameBox, ink.Words{Strokes: testkit.Line(0)})
	d.own.Fail(nil, errFull, nil)
	same(t, "there is something to say", d.KeepMine(), true)
	same(t, "and nothing more", d.KeepMine(), false)
	same(t, "the ink stays", len(d.MyWordsIn(NameBox).Strokes), 1)
	d.own.Fail(nil, nil, nil)
	same(t, "it is saved", d.KeepMine(), true)
	same(t, "after a restart", len(d.again().numbers()), 1)
}

// FR-094: a file that could not be read is said to be kept beside a new one.
func TestACollectionThatCannotBeRead(t *testing.T) {
	t.Parallel()
	d := opened()
	d.own.Fail(errors.New("damaged"), nil, nil)
	d = d.again()
	same(t, "said", d.TheMine().Warns, unread)
	same(t, "logged", d.log.Says("damaged"), true)
	d.AddMine()
	same(t, "on a stone's page too", d.TheStone().Warns, unread)
}

// FR-093: the stone is named and asked about; No leaves it and its notes as they were, Yes
// takes both. A number is never given twice.
func TestRemovingAStone(t *testing.T) {
	t.Parallel()
	d := owning(t, collection.Stone{ID: 2}, testkit.Emerald(1))
	d.OpenMine(1)
	d.AskRemoval()
	page := d.TheRemoval()
	same(t, "it is named", page.Title+" "+page.Called+". "+page.With, "Remove this stone? Emerald, 2.31 ct. It cannot be brought back.")
	same(t, "as it was written", len(page.Name.Strokes), 1)
	d.SeeMine()
	d.writes(t)
	d.AskRemoval()
	same(t, "its notes too", d.TheRemoval().With, "Its notes, 1 page, are removed with it. Neither can be brought back.")
	d.SeeMine()
	same(t, "No: it stays", len(d.again().numbers()), 2)
	same(t, "No: its notes stay", len(d.books.Names()), 1)

	d.AskRemoval()
	d.own.Fail(nil, errFull, nil)
	d.RemoveMine()
	same(t, "it could not be", d.TheStone().Warns, "Not removed: the tablet could not write it. The stone and its notes are as they were.")
	same(t, "its notes are there", len(d.books.Names()), 1)
	d.HeardMine()
	same(t, "said once", d.TheStone().Warns, "")
	d.own.Fail(nil, nil, nil)
	d.AskRemoval()
	d.RemoveMine()
	same(t, "Yes: back on the list", d.MyView(), MyStones)
	same(t, "Yes: its notes are gone", len(d.books.Names()), 0)
	d.OpenMine(2)
	d.AskRemoval()
	d.RemoveMine()
	d = d.again()
	d.AddMine()
	same(t, "a number of its own", d.Page().Collection.Stone, 3)
	d.AskRemoval()
	same(t, "a new one is let go", d.MyView() == MyStones && len(d.numbers()) == 0, true)
}

// FR-089: notes left behind by a stone, as when the power was lost, are never another's.
func TestNotesLeftBehind(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, name := range []string{"mine-6", "mine-other", "diamond"} {
		if err := d.books.Write(name, ink.Book{}); err != nil {
			t.Fatal(err)
		}
	}
	d = d.again()
	d.AddMine()
	same(t, "the next number", d.Page().Collection.Stone, 7)
}

// FR-088: the figures of an emerald list it among the stones nothing conflicts with; what
// Identify held before is offered back.
func TestWhatFitsAStoneOfMine(t *testing.T) {
	t.Parallel()
	d := owning(t, testkit.Emerald(2), collection.Stone{ID: 1})
	d.Show(Identify)
	d.SetColour(gems.Red)
	before := d.Page().Identify
	d.Show(Collection)
	d.OpenMine(1)
	same(t, "with none set the button is grey", d.TheStone().Fits, false)
	d.FitMine()
	same(t, "and does nothing", d.Page().Subject, Collection)
	d.OpenMine(2)
	same(t, "with some it is not", d.TheStone().Fits, true)
	for range 2 { // the second time what it gave itself is not offered
		d.FitMine()
		same(t, "Identify opens on what fits", d.Page().Subject == Identify && d.Page().Identify.View == WhatFits, true)
		fits := false
		for _, r := range d.TheFits().Rows {
			conflicts := false
			for _, c := range r.Cells {
				conflicts = conflicts || c.Answer == identify.Conflicts
			}
			fits = fits || r.Name == "Emerald" && !conflicts
		}
		same(t, "nothing conflicts with emerald", fits, true)
		d.Show(Collection)
		d.OpenMine(2)
	}
	d.FitMine()
	d.First()
	same(t, "it is offered back", d.TheMeasures().Before, true)
	d.TakeBack()
	same(t, "as it was", d.Page().Identify, before)
	same(t, "once", d.TheMeasures().Before, false)
}

// FR-088: what the reader set since a stone's figures were lent is what is offered; with
// nothing set before nothing is.
func TestWhatIsOfferedBack(t *testing.T) {
	t.Parallel()
	d := owning(t, testkit.Emerald(1))
	d.OpenMine(1)
	d.FitMine()
	d.First()
	same(t, "nothing was set", d.TheMeasures().Before, false)
	d.ClearMeasured()
	d.SetColour(gems.Blue)
	d.Show(Collection)
	d.OpenMine(1)
	d.FitMine()
	d.First()
	same(t, "a colour was", d.TheMeasures().Before, true)
	d.TakeBack()
	same(t, "the colour", d.Page().Identify.Colour, gems.Blue)
}

// FR-084: a copy has every stone with every figure and its notes and the page names the file;
// what is not in it is said.
func TestCopyingMyCollection(t *testing.T) {
	t.Parallel()
	d := owning(t, collection.Stone{ID: 2, Name: ink.Words{Typed: "plain"}}, testkit.Emerald(1))
	d.OpenMine(1)
	d.writes(t)
	d.First()
	d.CopyMine()
	of := d.own.Copied()
	same(t, "both", of.Stones[0].Called+"; "+of.Stones[1].Called, "plain; Your emerald, 2.31 ct")
	same(t, "a figure", of.Stones[1].Lines[2], StoneLine{Label: "Length", Value: "9.1 mm"})
	same(t, "its notes", of.Stones[1].Notes.Written(), 1)
	page := d.TheCopied()
	same(t, "said", page.Where+" "+page.Path+page.Short, "All 2 stones are in one file on this tablet: "+testkit.CopyPath)
	d.First()
	d.books.Set(errors.New("damaged"), nil, nil)
	d.CopyMine()
	same(t, "what is missing", d.TheCopied().Short, "The notes of 2 stones could not be read. They are not in it.")
	same(t, "logged", d.log.Says("the notes of a stone: damaged"), true)
	same(t, "a stone nothing is known of", owned(t, collection.Stone{ID: 1}), "A stone of yours; Your stone is in a file on this tablet:")
}

func owned(t *testing.T, s collection.Stone) string {
	d := owning(t, s)
	d.CopyMine()
	return d.own.Copied().Stones[0].Called + "; " + d.TheCopied().Where
}

// FR-084: a copy that cannot be written is said and leaves the collection as it was.
func TestACopyThatFails(t *testing.T) {
	t.Parallel()
	d := owning(t, testkit.Emerald(1))
	d.own.Fail(nil, nil, errFull)
	d.CopyMine()
	same(t, "still the list", d.MyView(), MyStones)
	same(t, "said", d.TheMine().Warns, "The copy could not be written. Your collection is as it was.")
	same(t, "logged", d.log.Says(errFull.Error()), true)
	same(t, "the stones", len(d.again().numbers()), 1)
}

// FR-087: a figure is typed over what stands there and has no more letters than one can have.
func TestTypingTheMassOfAStone(t *testing.T) {
	t.Parallel()
	d := owning(t, testkit.Emerald(1))
	d.OpenMine(1)
	d.ChangeLine(d.line("Mass"))
	same(t, "it stands there", d.TheMeasure().Typed, "2.31")
	for range 12 {
		d.TypeMine("7", false)
	}
	same(t, "as many as the heaviest has", d.TheMeasure().Typed, strings.Repeat("7", 8))
}
