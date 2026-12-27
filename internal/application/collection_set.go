package application

import (
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/figures"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/letters"

	"inkgem/internal/domain/collection"
	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/identify"
)

// ChangeLine goes to where a line of the stone showing is changed.
func (d *Desk) ChangeLine(i int) {
	at := &d.page.Collection
	switch i {
	case kindLine:
		at.View = MyKind
	case shapeLine:
		at.View = MyShape
	case colourLine:
		at.View = MyColour
	default:
		s, _ := d.myStone()
		at.View, at.Of, at.Typing = MyFigure, collection.Figure(i-firstFigure), Typing{}
		if r := s.Of[at.Of]; r.On {
			at.Typing = Typing{Typed: strings.ReplaceAll(r.Value.String(), ",", ""), Fresh: true}
		}
	}
}

// mostMeasured is the most letters a figure of a stone may have, as many as the heaviest.
const mostMeasured = 8

// TypeMine answers a key of the pad or of the keyboard, whichever shows.
func (d *Desk) TypeMine(types string, deletes bool) {
	at := &d.page.Collection
	if at.View == MyFigure {
		at.Typing.figure(types, deletes, mostMeasured)
		return
	}
	const mostWords = 32 // as many as the box and the page they are typed on hold
	at.Typing.Typed = letters.Entered(at.Typing.Typed, types, deletes, mostWords)
}

// TheMeasure is the page a figure of the stone showing is typed on.
func (d *Desk) TheMeasure() EntryPage {
	at := d.page.Collection
	span := at.Of.Span()
	from := between(span.Least, span.Most) + units[at.Of]
	return EntryPage{Title: figureNames[at.Of] + " of your stone", Typed: at.Typing.Typed, Range: "It may be " + from + ".",
		How: "Enter it as you measured it.", Without: "Not measured", Refused: at.Typing.refusal(from)}
}

// PutMine sets the figure or the words typed. A figure that cannot be is refused and what was
// there stays (FR-087).
func (d *Desk) PutMine() {
	at := &d.page.Collection
	if at.View == MyWords {
		d.changeMine(func(s *collection.Stone) {
			w := words(s, at.Box)
			*w = w.Typing(at.Typing.Typed)
		})
		return
	}
	v, err := figures.Parse(at.Typing.Typed)
	if at.Typing.Refused = err != nil || !at.Of.Span().Holds(v); at.Typing.Refused {
		return
	}
	d.changeMine(func(s *collection.Stone) { s.Of[at.Of] = collection.Reading{On: true, Value: v} })
}

// NotMeasured leaves the figure out.
func (d *Desk) NotMeasured() {
	d.changeMine(func(s *collection.Stone) { s.Of[d.page.Collection.Of] = collection.Reading{} })
}

// WordsPage is the page a name or where a stone came from is typed on.
type WordsPage struct{ Title, Typed, Says string }

// TypeWords goes to it for a box; ClearWords leaves nothing in one.
func (d *Desk) TypeWords(b StoneBox) {
	at := &d.page.Collection
	at.View, at.Box, at.Typing = MyWords, b, Typing{Typed: d.MyWordsIn(b).Typed}
}

func (d *Desk) ClearWords(b StoneBox) {
	if d.MyWordsIn(b).Empty() {
		return
	}
	d.changeMine(func(s *collection.Stone) { *words(s, b) = ink.Words{} })
}

// TheWords is that page.
func (d *Desk) TheWords() WordsPage {
	at := d.page.Collection
	page := WordsPage{Title: boxNames[at.Box], Typed: at.Typing.Typed, Says: "You can write it with the pen in its box as well."}
	if len(d.MyWordsIn(at.Box).Strokes) > 0 {
		page.Says = "What you type takes the place of what you wrote by hand."
	}
	return page
}

// TheKinds are the gemstones by family with what the stone showing is said to be marked.
func (d *Desk) TheKinds() FamiliesPage {
	s, _ := d.myStone()
	return d.families(true, s.Kind.ID, s.Kind.ID)
}

// SayKind says that the stone showing is the gemstone in place i of the atlas's stones, as the
// pages number them; NoKind that it is not known.
func (d *Desk) SayKind(i int) {
	of := d.Stones.Stones[i]
	d.changeMine(func(s *collection.Stone) { s.Kind = collection.Kind{ID: of.ID, Name: of.Name} })
}

func (d *Desk) NoKind() { d.changeMine(func(s *collection.Stone) { s.Kind = collection.Kind{} }) }

// MyShapeIs and MyColourIs are those of the stone showing; SetMyShape and SetMyColour change
// them.
func (d *Desk) MyShapeIs() collection.Shape {
	s, _ := d.myStone()
	return s.Shape
}

func (d *Desk) MyColourIs() gems.Colour {
	s, _ := d.myStone()
	return s.Colour
}

func (d *Desk) SetMyShape(shape collection.Shape) {
	d.changeMine(func(s *collection.Stone) { s.Shape = shape })
}

func (d *Desk) SetMyColour(c gems.Colour) {
	d.changeMine(func(s *collection.Stone) { s.Colour = c })
}

// AboutMine opens the gemstone the stone showing is said to be.
func (d *Desk) AboutMine() {
	s, _ := d.myStone()
	d.OpenGemstone(s.Kind.ID)
}

// lent is Identify while it has the figures of a stone of the reader's own: what it held
// before is offered back.
type lent struct {
	on           bool
	before, gave IdentifyAt
}

func (l lent) offered() bool { return l.on && l.before.measured().Any() }

// FitMine opens Identify with the figures of the stone showing (FR-088). With none set it
// stays. What the reader set there is kept to be offered back, however many stones follow.
func (d *Desk) FitMine() {
	s, _ := d.myStone()
	if !s.Tested() {
		return
	}
	at, l := &d.page.Identify, &d.mine.lent
	held := *at
	held.View, held.Asked, held.Entry = Measuring, false, Entry{}
	if !l.on || !l.offered() && held != l.gave {
		l.before = held
	}
	d.ClearMeasured()
	for f, t := range map[collection.Figure]identify.Test{collection.Index: identify.Index, collection.Second: identify.Second, collection.Gravity: identify.Gravity} {
		if r := s.Of[f]; r.On {
			at.put(FigureOf(t, false), r.Value)
		}
	}
	at.Colour = s.Colour
	l.on, l.gave = true, *at
	d.page.Subject = Identify
	d.SeeWhatFits()
}

// TakeBack puts back what Identify held before.
func (d *Desk) TakeBack() { d.page.Identify, d.mine.lent = d.mine.lent.before, lent{} }

// Copier writes a copy of the collection as one web page and answers where it is.
type Copier interface {
	Copy(of Copying) (path string, err error)
}

// Copying is what a copy holds. Says is what stands under its title.
type Copying struct {
	Title, Says string
	Stones      []CopiedStone
}

// CopiedStone is a stone with its name in letters, what is said of it and its notes.
type CopiedStone struct {
	Stone  collection.Stone
	Called string
	Lines  []StoneLine
	Notes  ink.Book
}

// copied is what came of a copy: how many stones are in it, of how many the notes could not be
// read and where it is.
type copied struct {
	stones, short int
	path          string
}

// CopyMine writes a copy (FR-084) and goes to the page that says where it is; the list says
// why there is none.
func (d *Desk) CopyMine() {
	of := Copying{Title: Collection.String(), Says: "What was written and measured by hand. InkGem has not checked it."}
	short := 0
	for _, s := range d.myStones() {
		notes, read := d.notesOf(s)
		if !read {
			short++
		}
		of.Stones = append(of.Stones, CopiedStone{Stone: s, Called: nameOf(s), Lines: linesOf(s), Notes: notes})
	}
	path, err := d.mine.copier.Copy(of)
	if err != nil {
		d.mine.log.Printf("copying the collection: %v", err)
		d.mine.note = notCopied
		return
	}
	d.mine.copied = copied{len(of.Stones), short, path}
	d.page.Collection.View = MyCopy
}

// CopiedPage says where the copy is and what it is. Short is what is missing from it, if
// anything.
type CopiedPage struct {
	Title, Where, Path, Short string
	Says                      []string
}

// TheCopied is that page.
func (d *Desk) TheCopied() CopiedPage {
	where := "All " + howMany(d.mine.copied.stones, "stone", "stones") + " are in one file on this tablet:"
	if d.mine.copied.stones == 1 {
		where = "Your stone is in a file on this tablet:"
	}
	short := ""
	if n := d.mine.copied.short; n > 0 {
		short = "The notes of " + howMany(n, "stone", "stones") + " could not be read. They are not in it."
	}
	return CopiedPage{Title: "Your collection is copied", Where: where, Path: d.mine.copied.path, Short: short, Says: []string{
		"It opens in any web browser, with every figure, your handwriting as you wrote it and the pages of notes.",
		"Fetch it over the cable or your own network, the way InkGem was put on this tablet. InkGem sends it nowhere.",
		"Copying again writes the file afresh. Your collection itself stays as it is.",
	}}
}

var _ atlas.Keyed[Page] = collectionTopic{} // its notes are found by their key
