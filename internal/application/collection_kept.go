package application

import (
	"strconv"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/journal"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/ink"

	"inkgem/internal/domain/collection"
)

// OwnStones keeps the reader's own stones. Read answers none where there are none; Highest is
// the highest number there ever was, so that none is given twice.
type OwnStones interface {
	journal.Store[collection.Stone]
	Highest() int
}

// Cabinet is where the reader's own stones are kept and what copies them.
type Cabinet struct {
	Stones OwnStones
	Copier Copier
}

// mine is the reader's collection.
type mine struct {
	kept   *journal.Journal[collection.Stone]
	books  atlas.Notebooks
	copier Copier
	log    logging.Logger

	// fresh is the number of a new stone nothing is entered of yet; 0 for none.
	fresh int
	// failed says that the last save was not written; note what else went wrong last.
	failed bool
	note   string
	copied copied
	lent   lent
}

func openMine(d *Desk, own Cabinet, books atlas.Notebooks, log logging.Logger) *mine {
	return &mine{kept: journal.Open(own.Stones, mineNotes{d, own.Stones, books}, log), books: books, copier: own.Copier, log: log}
}

// beforeNumber starts the key that a stone's notes are under. A name with a folder in it is
// not among those the notebooks list.
const beforeNumber = "mine-"

func mineKey(n int) string { return beforeNumber + strconv.Itoa(n) }

// mineNotes are the notebooks of the stones as the journal sees them.
type mineNotes struct {
	d     *Desk
	own   OwnStones
	books atlas.Notebooks
}

func (m mineNotes) Remove(n int) error { return m.d.Unwrite(mineKey(n)) }

func (m mineNotes) Highest() int {
	most := m.own.Highest()
	for _, name := range m.books.Names() {
		if number, is := strings.CutPrefix(name, beforeNumber); is {
			n, _ := strconv.Atoi(number) // 0 for one that is not a stone's
			most = max(most, n)
		}
	}
	return most
}

// What is said where something went wrong.
const (
	notSaved   = "Not saved: the tablet could not write it. What you entered is still here."
	notRead    = "Your collection could not be read. The old file is kept beside a new one."
	notRemoved = "Not removed: the tablet could not write it. The stone and its notes are as they were."
	notCopied  = "The copy could not be written. Your collection is as it was."
)

// says is what the reader has to know, if anything (FR-094).
func (m *mine) says() string {
	switch {
	case m.note != "":
		return m.note
	case m.failed:
		return notSaved
	case m.kept.Lost():
		return notRead
	}
	return ""
}

func (m *mine) save() {
	_, saved := m.kept.Save()
	m.failed = !saved
}

// KeepMine saves what was entered. It answers whether there is something else to say than
// there was.
func (d *Desk) KeepMine() (says bool) {
	before := d.mine.says()
	d.mine.save()
	return d.mine.says() != before
}

// KeepAgain tries once more to save what could not be.
func (d *Desk) KeepAgain() {
	if d.mine.failed {
		d.mine.save()
	}
}

// HeardMine drops what was said of something that went wrong once the reader goes on.
func (d *Desk) HeardMine() { d.mine.note = "" }

func (d *Desk) isNew() bool { return d.mine.fresh != 0 && d.page.Collection.Stone == d.mine.fresh }

// enter puts what was entered of the stone showing among those kept. It is not saved yet.
func (d *Desk) enter(change func(*collection.Stone)) {
	s, _ := d.myStone()
	change(&s)
	d.mine.kept.Put(s)
	if d.isNew() {
		d.mine.fresh = 0
	}
}

// changeMine enters something of the stone showing, saves it and goes back to its page.
func (d *Desk) changeMine(change func(*collection.Stone)) {
	d.enter(change)
	d.mine.save()
	d.SeeMine()
}

// words are those in a box of a stone.
func words(s *collection.Stone, b StoneBox) *ink.Words {
	if b == FromBox {
		return &s.From
	}
	return &s.Name
}

// MyWordsIn are what is in a box of the stone showing.
func (d *Desk) MyWordsIn(b StoneBox) ink.Words {
	s, _ := d.myStone()
	return *words(&s, b)
}

// WriteMine puts what the pen wrote in a box of the stone showing; KeepMine saves it.
// Nothing written in a new stone leaves it new.
func (d *Desk) WriteMine(b StoneBox, w ink.Words) {
	if w.Empty() && d.isNew() {
		return
	}
	d.enter(func(s *collection.Stone) { *words(s, b) = w })
}

// AddMine goes to the page of a new stone. It is among those kept once something of it is
// entered.
func (d *Desk) AddMine() {
	d.mine.fresh = d.mine.kept.Next()
	d.page.Collection.Stone = d.mine.fresh
	d.SeeMine()
}

// OpenMine goes to the page of the stone with a number; SeeMine back to that of the one
// showing with what was being typed let go.
func (d *Desk) OpenMine(number int) {
	d.page.Collection.Stone = number
	d.SeeMine()
}

func (d *Desk) SeeMine() {
	at := &d.page.Collection
	at.View, at.Typing = MyStone, Typing{}
}

// TurnMine lists the heaviest first or the latest again.
func (d *Desk) TurnMine() { d.page.Collection.Heaviest = !d.page.Collection.Heaviest }

// AskRemoval asks before the stone showing is removed (FR-093). There is nothing to remove of
// a new one.
func (d *Desk) AskRemoval() {
	if d.isNew() {
		d.First()
		return
	}
	d.page.Collection.View = MyRemoval
}

// RemoveMine removes the stone showing with its notes.
func (d *Desk) RemoveMine() {
	s, _ := d.myStone()
	if _, removed := d.mine.kept.Remove(s); !removed {
		d.mine.note = notRemoved
		d.SeeMine()
		return
	}
	d.mine.failed = false
	d.page.Collection.Stone = 0
	d.First()
}
