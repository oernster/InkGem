package application

import (
	"fmt"
	"slices"

	"remarkablepro-common/domain/ink"

	"inkgem/internal/domain/collection"
	"inkgem/internal/domain/gems"
)

// Face is a stone's outline: how many mm it takes across and down the page with those figures
// in words; Known is false where the reader gave no length or no width.
type Face struct {
	Shape                collection.Shape
	Across, Down         float64
	AcrossSays, DownSays string
	Known                bool
	Colour               gems.Colour
}

func faceOf(s collection.Stone) Face {
	across, down, known := s.Face()
	f := Face{Shape: s.Shape, Colour: s.Colour, Known: known}
	if known {
		f.Across, f.Down = across.Value.Float(), down.Value.Float()
		f.AcrossSays, f.DownSays = inUnit(collection.Length, across), inUnit(collection.Width, down)
	}
	return f
}

// units are what the figures of a stone are in; the others are pure numbers.
var units = [collection.Figures]string{collection.Length: " mm", collection.Width: " mm", collection.Depth: " mm", collection.Mass: " ct"}

// inUnit is a figure of a stone in words.
func inUnit(f collection.Figure, r collection.Reading) string {
	if !r.On {
		return notSet
	}
	return r.Value.String() + units[f]
}

func kindOf(s collection.Stone) string {
	if s.Kind == (collection.Kind{}) {
		return collection.NotKnown.String()
	}
	return s.Kind.Name
}

// massOf is what a stone weighs, in words.
func massOf(s collection.Stone) string {
	if r := s.Of[collection.Mass]; r.On {
		return inUnit(collection.Mass, r)
	}
	return "not weighed"
}

// nameOf is a stone's name in letters: the one typed, else what it is said to be, since a name
// written by hand is not read.
func nameOf(s collection.Stone) string {
	if s.Name.Typed != "" {
		return s.Name.Typed
	}
	name := "A stone of yours"
	if s.Kind.Name != "" {
		name = "Your " + gems.Within(s.Kind.Name)
	}
	if s.Of[collection.Mass].On {
		name += ", " + massOf(s)
	}
	return name
}

// StoneCard is a stone on the list. Number is what opens it.
type StoneCard struct {
	Number     int
	Name       ink.Words
	Face       Face
	Kind, Mass string
}

// MyStonesPage is the list (FR-083). Says is what the stones are together and Warns what
// stands in its place where something went wrong; Chosen is the one last looked at. Heaviest
// is how they are listed. With no stones Empty says what to do.
type MyStonesPage struct {
	Title, Says, Warns string
	Cards              []StoneCard
	Chosen             int
	Heaviest           bool
	Empty              []string
}

// myStones are those kept in the order of the list.
func (d *Desk) myStones() []collection.Stone {
	if d.page.Collection.Heaviest {
		return collection.Heaviest(d.mine.kept.Entries())
	}
	return d.mine.kept.Entries()
}

// chosen is where the stone last looked at stands among all; the first where it does not.
func (d *Desk) chosen(all []collection.Stone) int {
	return max(0, slices.IndexFunc(all, func(s collection.Stone) bool { return s.ID == d.page.Collection.Stone }))
}

// alone reports whether no other stone stands beside the one showing.
func (d *Desk) alone() bool { return d.isNew() || len(d.mine.kept.Entries()) < 2 }

// TheMine is the list.
func (d *Desk) TheMine() MyStonesPage {
	all := d.myStones()
	page := MyStonesPage{Title: howMany(len(all), "stone", "stones"), Says: together(all), Warns: d.mine.says(), Chosen: d.chosen(all), Heaviest: d.page.Collection.Heaviest}
	for _, s := range all {
		page.Cards = append(page.Cards, StoneCard{Number: s.ID, Name: s.Name, Face: faceOf(s), Kind: kindOf(s), Mass: massOf(s)})
	}
	if len(all) == 0 {
		page.Title, page.Says = "Your own stones go here", ""
		page.Empty = []string{
			"Tap Add a stone. Write its name with the pen, say what it is and enter what you measured. Any of it may be left out.",
			"With its length and its width a stone is drawn at life size. Each has pages of notes of its own.",
			"Everything is kept on this tablet as you enter it.",
		}
	}
	return page
}

// together is what is said of all the stones at once.
func together(all []collection.Stone) string {
	const how = "inds as you gave them, life size"
	mass, n := collection.Total(all)
	switch n {
	case 0:
		return "K" + how
	case len(all):
		return mass.String() + " carats, k" + how
	}
	return fmt.Sprintf("%s carats in the %d weighed, k%s", mass, n, how)
}

// StoneLine is something said of a stone that a tap changes.
type StoneLine struct{ Label, Value string }

// BoxPage is a box to write in with what is in it.
type BoxPage struct {
	Label string
	Words ink.Words
}

// boxNames are what the boxes are called.
var boxNames = [StoneBoxes]string{"Its name", "Came from"}

// MyStonePage is one stone (FR-085). About is the button to the gemstone it is said to be,
// empty for none; Fits says that something is set for Identify; Alone that no other stone
// stands beside it.
type MyStonePage struct {
	Boxes       [StoneBoxes]BoxPage
	Face        Face
	Lines       []StoneLine
	Warns       string
	About       string
	Fits, Alone bool
}

// figureNames are what a stone's figures are called.
var figureNames = [collection.Figures]string{"Length", "Width", "Depth", "Mass", "Index", "Second index", "Specific gravity"}

// TheStone is that page.
func (d *Desk) TheStone() MyStonePage {
	s, _ := d.myStone()
	page := MyStonePage{Face: faceOf(s), Lines: linesOf(s), Warns: d.mine.says(), Fits: s.Tested(), Alone: d.alone()}
	for b := range page.Boxes {
		page.Boxes[b] = BoxPage{boxNames[b], *words(&s, StoneBox(b))}
	}
	if known := d.Stones.Stone(s.Kind.ID); known != nil && known.Gem {
		page.About = "About " + gems.Within(known.Name)
	}
	return page
}

// The lines of a stone that are not figures; its figures stand between them.
const (
	kindLine = iota
	shapeLine
	firstFigure
	colourLine = firstFigure + int(collection.Figures)
)

func linesOf(s collection.Stone) []StoneLine {
	lines := []StoneLine{{"Said to be", kindOf(s)}, {"Shape", s.Shape.String()}}
	for f, r := range s.Of {
		lines = append(lines, StoneLine{figureNames[f], inUnit(collection.Figure(f), r)})
	}
	return append(lines, StoneLine{"Colour", s.Colour.String()})
}

// RemovalPage asks before a stone is removed (FR-093): its name as it was written, else Called,
// what it is and what goes with it.
type RemovalPage struct {
	Title        string
	Name         ink.Words
	Called, With string
}

// TheRemoval is that page.
func (d *Desk) TheRemoval() RemovalPage {
	s, _ := d.myStone()
	page := RemovalPage{Title: "Remove this stone?", Name: s.Name, Called: kindOf(s) + ", " + massOf(s), With: "It cannot be brought back."}
	if notes, _ := d.notesOf(s); notes.Written() > 0 {
		n := notes.Written()
		page.With = "Its notes, " + howMany(n, "page", "pages") + ", are removed with it. Neither can be brought back."
	}
	return page
}

// notesOf are the pages of notes of a stone; false where they cannot be read, which is logged.
func (d *Desk) notesOf(s collection.Stone) (ink.Book, bool) {
	b, err := d.mine.books.Read(mineKey(s.ID))
	if err != nil {
		d.mine.log.Printf("the notes of a stone: %v", err)
	}
	return b, err == nil
}
