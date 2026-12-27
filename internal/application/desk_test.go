package application_test

import (
	"cmp"
	"errors"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	commonkit "remarkablepro-common/testkit"

	. "inkgem/internal/application"
	"inkgem/internal/domain/crystals"
	"inkgem/testkit"
)

type desk struct {
	*Desk
	kept  *commonkit.Kept[atlas.State[Page]]
	log   *commonkit.Log
	own   *testkit.Stones
	books *commonkit.Notebooks[string]
}

// opened is the desk over what is built in, with pages kept from before.
func opened(marks ...Page) desk {
	d := desk{kept: &commonkit.Kept[atlas.State[Page]]{State: atlas.State[Page]{Bookmarks: marks}}, log: &commonkit.Log{},
		own: &testkit.Stones{}, books: &commonkit.Notebooks[string]{}}
	d.Desk = Open(testkit.Sources(), d.kept, d.books, d.own.Cabinet(), d.log)
	return d
}

func same[T comparable](t *testing.T, what string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s: %v, not %v", what, got, want)
	}
}

// FR-001: ten subjects, each opened by its own tile, in the order of the drawings.
func TestTheSubjects(t *testing.T) {
	t.Parallel()
	d := opened()
	titles := map[Subject]string{Origins: "Where gemstones are found", Treatments: "What happened to a stone"}
	var said []string
	for i, s := range Subjects {
		d.ShowTile(i)
		same(t, "what the tile opens", d.Page().Subject, s)
		same(t, "its title", d.Head().Title, cmp.Or(titles[s], s.String()))
		said = append(said, s.String()+": "+s.Under())
	}
	same(t, "the tiles", strings.Join(said, "; "), "Gemstones: from agate to zircon; Minerals: what stones are made of; Light: how a stone bends it; Cut stones: where the light goes; Crystals: systems, lattices, atoms; Spectra: what gives a colour; Origins: where they are found; Treatments: changed, grown, copied; Identify: what fits your figures; My collection: the stones you keep")
	front := d.TheFront()
	same(t, "the crystals' tile", front.Crystals, CrystalsTile{Lattice: crystals.Lattice{System: crystals.Cubic, Centring: crystals.FaceCentred}})
	var shown []string
	for _, l := range front.Gemstones.Of {
		shown = append(shown, l.Key)
	}
	same(t, "the gemstones' tile", strings.Join(shown, " "), "ruby emerald sapphire-blue citrine")
	same(t, "the minerals' tile", front.Minerals.Of.Key, "aquamarine")
}

// FR-009: every start shows the front page.
func TestOpensOnTheFrontPage(t *testing.T) {
	t.Parallel()
	d := opened(Page{Subject: Light})
	same(t, "the first page", d.Page().Subject, Front)
	same(t, "nothing stands round it", d.Head(), atlas.Head{})
	d.Show(Cut)
	d.Contents()
	same(t, "back on it", d.Page().Subject, Front)
}

// FR-002, FR-003: each subject's page has its title, the word for its kind of figure and
// where its figures are from; a subject that has only one page has nothing after it.
func TestEachSubjectsPage(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, s := range Subjects {
		d.Show(s)
		h := d.Head()
		same(t, s.String(), h.Subject == int(s) && h.Title != "" && h.Kind != "" && h.Credit != "", true)
	}
	for _, s := range []Subject{Light, Cut, Identify} {
		d.Show(s)
		d.Move(1)
		same(t, "nothing stands after it", d.Page().Subject, s)
		same(t, "an article", d.Article(), "")
	}
}

// FR-004: each subject has a part of About these figures, which says what the atlas
// is not for; the front page has them all.
func TestAboutTheseFigures(t *testing.T) {
	t.Parallel()
	d := opened()
	const least = 3 // its heading, its words and what it is not for
	all, parts := len(d.Figures().Body), 0
	for _, s := range Subjects {
		d.Show(s)
		of := d.Figures().Body
		same(t, "its part alone", len(of) >= least, true)
		parts += len(of)
		same(t, "its heading", of[0].Text, s.String())
		same(t, "what it is not for", strings.HasPrefix(of[len(of)-1].Text, "InkGem is for exploring."), true)
	}
	same(t, "all of them", all, parts)
}

// FR-006: a page of every subject is kept, listed the latest first and shown again.
func TestBookmarks(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, s := range Subjects {
		d.Show(s)
		same(t, "keeping", d.Keep(), atlas.NoteKept)
	}
	after := opened(d.kept.State.Bookmarks...)
	rows, _ := after.Bookmarks()
	names := map[Subject]string{
		Gemstones: "Gemstones by family", Minerals: "Minerals by name", Light: "One ray: Diamond", Cut: "Cut: Diamond",
		Crystals: "Seven crystal systems", Identify: "What did you measure?", Origins: "Where gemstones are found",
		Treatments: "What happened to a stone",
	}
	for i, s := range Subjects {
		at := len(Subjects) - 1 - i
		same(t, "its name", rows[at].Name, cmp.Or(names[s], s.String()))
		after.Return(at)
		same(t, "the page kept", after.Page().Subject, s)
	}
}

// FR-007: a bookmark that cannot be saved is said to be.
func TestABookmarkThatCannotBeSaved(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Light)
	d.kept.Err = errors.New("the disk is full")
	same(t, "keeping", d.Keep(), atlas.NoteNotKept)
	same(t, "the log", d.log.Says("the disk is full"), true)
}

// FR-015: what is not found is said and stays as it was entered.
func TestNothingFound(t *testing.T) {
	t.Parallel()
	found := opened().Find("zzz")
	same(t, "what was entered", found.Typed, "zzz")
	same(t, "said", found.None != "", true)
}
