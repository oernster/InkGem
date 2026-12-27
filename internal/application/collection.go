package application

import (
	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/notebook"

	"inkgem/internal/domain/collection"
)

// CollectionView is which page of the reader's own stones shows. What is kept has its
// number, so a new one goes at the end.
type CollectionView int

const (
	MyStones  CollectionView = iota // the list
	MyStone                         // one of them
	MyFigure                        // a figure of it on the number pad
	MyWords                         // its name or where it came from on the keyboard
	MyKind                          // what it is said to be
	MyShape                         // each of these three is chosen from all there are
	MyColour                        // and stands alone on its page
	MyRemoval                       // asks before it is removed
	MyCopy                          // says where the copy is
	collectionViews
)

// StoneBox is a box of a stone that is written in by hand or typed in.
type StoneBox int

const (
	NameBox StoneBox = iota
	FromBox
	StoneBoxes
)

// CollectionAt is where the reader is in the subject. What is kept has the names of its
// fields, so a new one is added and none is renamed.
type CollectionAt struct {
	View CollectionView
	// Stone is the number of the one last looked at, 0 for none.
	Stone int
	// Heaviest lists the heaviest first, else the latest is.
	Heaviest bool
	// Of is the figure being typed and Box the box typed in.
	Of     collection.Figure
	Box    StoneBox
	Typing Typing
}

// CollectionTile is what the subject's tile shows.
type CollectionTile struct{}

func (d *Desk) collectionTile() CollectionTile { return CollectionTile{} }

// myStone is the one showing: one kept, else the new one nothing is entered of yet.
func (d *Desk) myStone() (collection.Stone, bool) {
	n := d.page.Collection.Stone
	if n != 0 && n == d.mine.fresh {
		return collection.Stone{ID: n}, true
	}
	for _, s := range d.mine.kept.Entries() {
		if s.ID == n {
			return s, true
		}
	}
	return collection.Stone{}, false
}

// MyView is the page of the subject that shows: the list where the stone it was of is gone.
func (d *Desk) MyView() CollectionView {
	at := d.page.Collection
	_, has := d.myStone()
	if at.View == MyCopy && d.mine.copied.path != "" || at.View != MyCopy && has {
		return at.View
	}
	return MyStones
}

// collectionTopic is the desk as this subject uses it.
type collectionTopic struct{ subject }

func (t collectionTopic) Heading() string {
	if t.MyView() == MyKind {
		return "What is it said to be?"
	}
	return Collection.String()
}

func (t collectionTopic) Basis() string { return ofYours }

func (t collectionTopic) Credits() string {
	return "What you wrote and measured. InkGem has not checked it. Nothing you enter leaves the tablet."
}

// Mend puts back what a later version kept or what is of a stone that is gone.
func (t collectionTopic) Mend(p *Page) {
	at := &p.Collection
	if at.Of < 0 || at.Of >= collection.Figures || at.Box < 0 || at.Box >= StoneBoxes || at.View < 0 || at.View >= collectionViews {
		*at = CollectionAt{Stone: at.Stone}
	}
	at.View = t.on(*p).MyView()
}

func (t collectionTopic) Enter() { t.Lead() }

func (t collectionTopic) Lead() {
	at := &t.page.Collection
	at.View, at.Typing = MyStones, Typing{}
}

// Step goes round the stones in the order of the list.
func (t collectionTopic) Step(n int) {
	all := t.myStones()
	if t.MyView() != MyStone || t.alone() {
		return
	}
	i := t.chosen(all)
	t.page.Collection.Stone = all[(i+n+len(all))%len(all)].ID
}

func (t collectionTopic) Called() string {
	if t.MyView() == MyStones || t.MyView() == MyCopy {
		return Collection.String()
	}
	s, _ := t.myStone()
	return nameOf(s)
}

// Matter is the stone, on its own page alone (FR-089).
func (t collectionTopic) Matter() (atlas.Thing, bool) {
	if t.MyView() != MyStone {
		return atlas.Thing{}, false
	}
	s, _ := t.myStone()
	return atlas.Thing{Key: mineKey(s.ID), Name: nameOf(s), Sort: Collection.String()}, true
}

// Keyed is the page of the stone whose notes are under a key.
func (t collectionTopic) Keyed(key string) (Page, bool) {
	for _, s := range t.mine.kept.Entries() {
		if mineKey(s.ID) == key {
			return Page{Subject: Collection, Collection: CollectionAt{View: MyStone, Stone: s.ID}}, true
		}
	}
	return Page{}, false
}

func (t collectionTopic) Behind() (heading string, words []string) {
	return Collection.String(), []string{
		"Every figure and every word of your collection is your own. InkGem keeps it as you entered it and has checked none of it: a stone is what you say it is.",
		"The outline is drawn at life size from the length and the width you gave. Its shape is a plain drawing of the shape you chose; it does not show how your stone is cut. One too large for its place is drawn smaller and says so.",
		"What fits holds the indices, the specific gravity and the colour you gave against the gemstones, each figure as far off as is usual. That is a list to learn from.",
		"Your collection is kept on this tablet alone and an update leaves it as it is. The copy is one file beside it; InkGem sends it nowhere.",
	}
}

// Write opens the pages of notes of what is showing. A new stone is kept first, so that its
// notes are never of none.
func (d *Desk) Write() *notebook.Notebook {
	if d.page.Subject == Collection && d.MyView() == MyStone && d.isNew() {
		d.changeMine(func(*collection.Stone) {})
	}
	return d.Desk.Write()
}
