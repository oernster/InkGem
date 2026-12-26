package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"

	. "inkgem/internal/application"
	"inkgem/internal/domain/crystals"
)

// on is the desk at a place among the crystals.
func on(at CrystalsAt) desk {
	d := opened(Page{Subject: Crystals, Crystals: at})
	d.Return(0)
	return d
}

// holds fails for each of parts that words do not have.
func holds(t *testing.T, words string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(words, part) {
			t.Errorf("%q is not in %q", part, words)
		}
	}
}

// FR-060: given the page of the systems, seven cells have their rules and gemstones that
// belong to them; quartz stands under trigonal.
func TestTheSevenSystemsPage(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Crystals)
	_, all := d.TheSystems()
	same(t, "the systems", len(all), 7)
	for _, c := range all {
		same(t, c.System.String()+"'s rule", strings.Join(c.Rule, "; "), c.System.Rule())
		if n := len(strings.Split(c.Gemstones, ", ")); c.Gemstones == "" || n > 3 {
			t.Errorf("%s: %q", c.System, c.Gemstones)
		}
		same(t, "quartz under "+c.System.String(), strings.Contains(c.Gemstones, "quartz"), c.System == crystals.Trigonal)
	}
	same(t, "what stands round it", d.Head(), atlas.Head{Subject: int(Crystals), Title: "Crystals", Kind: "Schematic", Credit: "Kinds of symmetry: Wikipedia, CC BY-SA 4.0. Not to scale.", Inner: true})
}

// FR-061: given the page of the lattices, there are fourteen; it says that a crystal's
// system and its lattice are two things, in its long words and in its brief ones.
func TestTheFourteenLatticesPage(t *testing.T) {
	t.Parallel()
	d := on(CrystalsAt{View: FourteenLattices})
	of := d.TheLattices()
	same(t, "the lattices", len(of.Of), 14)
	holds(t, of.Words, "system and its lattice are two things", "Quartz is trigonal")
	holds(t, of.Brief, "System and lattice are two things", "quartz is trigonal")
	same(t, "the kind", d.Head().Kind, "Schematic")
	same(t, "an article", d.Article(), "")
	d.Move(1)
	same(t, "nothing stands after it", d.Page().Crystals.View, FourteenLattices)
}

// FR-062: given the list, at least 18 structures are on it; each opens with the lengths of
// its edges, its record's number and its authors.
func TestEachStructuresPage(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Crystals)
	d.First()
	same(t, "the list", d.Page().Crystals.View, AllStructures)
	same(t, "its kind", d.Head().Kind, "Measured")
	of := d.TheStructures()
	if n := len(of.Of); n < 18 {
		t.Errorf("%d structures", n)
	}
	for i, s := range of.Of {
		d.OpenStructure(i)
		page := d.TheCrystal()
		same(t, "its name", page.Name, s.Name)
		same(t, "its article", d.Article(), s.Pages[0])
		same(t, "whether one stands before it", page.Earlier, i > 0)
		same(t, "whether one stands after it", page.Later, i < len(of.Of)-1)
		holds(t, d.Head().Credit, s.Record)
		same(t, "a licence", strings.Contains(d.Head().Credit, "public domain") || strings.Contains(d.Head().Credit, "CC BY-SA 4.0"), true)
		for _, e := range s.Nanometres() {
			holds(t, page.Rows[0].Value, e.String())
		}
		same(t, "where it stands", d.TheStructures().Chosen, i)
	}
}

// FR-062, FR-064: beryl's page has the figures of the approved drawing; it says that the
// balls are places and not sizes, by what rule two are joined and what is not drawn.
func TestBerylsPage(t *testing.T) {
	t.Parallel()
	d := on(CrystalsAt{View: OneStructure, Structure: "beryl"})
	page := d.TheCrystal()
	var rows []string
	for _, r := range page.Rows {
		rows = append(rows, r.Label+": "+r.Value)
	}
	same(t, "its figures", strings.Join(rows, "; "), "Edges of the cell: 0.9292 and 0.9193 nm; Angles: 90°, 90°, 120°; Space group: P6/mcc; Density worked out: 2.77 g/cm³; Density measured: 2.63 to 2.92 g/cm³")
	holds(t, page.Words, "Rings of six silicons", "The balls show places, not sizes; a line joins an oxygen to silicon up to 0.17 nm away, beryllium 0.17 nm and aluminium 0.2 nm.", "Not drawn: iron, magnesium and sodium")
	same(t, "its source", d.Head().Credit, "G. Artioli and others, 1995, Crystallography Open Database 5000095, public domain.")
	same(t, "the button to the mineral", page.Mineral, "Beryl")
	same(t, "notes", d.Head().Notes, "Notes")
	same(t, "what notes are about", d.Write().Title, "Beryl")
}

// FR-062: given diamond, whose places its symmetry sets, no record is claimed; a joined
// element is named by its own article.
func TestDiamondsPage(t *testing.T) {
	t.Parallel()
	d := on(CrystalsAt{View: OneStructure, Structure: "diamond"})
	same(t, "its source", d.Head().Credit, "Built from its edge and its symmetry. Figures: Wikipedia, CC BY-SA 4.0.")
	holds(t, d.TheCrystal().Words, "a line joins a carbon to carbon up to ")
	same(t, "one edge is given once", strings.Contains(d.TheCrystal().Rows[0].Value, "and"), false)
}

// FR-062: given a structure, it is seen from a corner or along an edge, one cell or
// several; the next is seen as the one before it was.
func TestHowAStructureIsSeen(t *testing.T) {
	t.Parallel()
	d := on(CrystalsAt{View: OneStructure, Structure: "beryl"})
	seen := func(want, other string) {
		t.Helper()
		page := d.TheCrystal()
		same(t, "how it is seen", page.Seen, want)
		same(t, "the other size", page.Size, other)
	}
	seen("seen from above, four cells", "One cell")
	d.AnotherSize()
	seen("seen from above, one cell", "Four cells")
	d.SeeFromCorner(true)
	seen("seen from a corner, one cell", "Four cells")
	d.Move(1)
	same(t, "the next", d.TheCrystal().Name, "Fluorite")
	same(t, "from a corner still", d.TheCrystal().Corner, true)
	d.Move(-1)
	d.AnotherSize()
	seen("seen from a corner, four cells", "One cell")
	d.OpenStructure(0)
	d.Move(-1)
	same(t, "nothing stands before the first", d.TheCrystal().Name, "Diamond")
}

// FR-065: given turquoise, of which no structure is held, its system's cell is shown marked
// Schematic and it is said that its atoms are not drawn; one that is held shows its atoms
// and one that is no crystal neither.
func TestAMineralWithNoStructure(t *testing.T) {
	t.Parallel()
	d := opened()
	d.OpenCrystalOf("Turquoise", "Triclinic")
	page := d.TheCrystal()
	same(t, "its name", page.Name, "Turquoise")
	same(t, "its structure", page.Structure == nil, true)
	same(t, "its system", page.System, crystals.Triclinic)
	same(t, "marked", d.Head().Kind, "Schematic")
	same(t, "its article", d.Article(), "Turquoise")
	holds(t, page.Words, "its atoms are not drawn")
	same(t, "kept", d.Keep(), atlas.NoteKept)
	rows, _ := d.Bookmarks()
	same(t, "the bookmark", rows[0].Name, "Turquoise")

	d.OpenCrystalOf("Corundum", "")
	same(t, "corundum's structure", d.TheCrystal().Name, "Corundum")
	d.TheSevenSystems()
	d.OpenCrystalOf("Opal", "Amorphous")
	same(t, "opal leads nowhere", d.Page().Crystals.View, SevenSystems)
	same(t, "opal has a crystal", d.HasCrystal("Opal", "Amorphous"), false)
	same(t, "turquoise has one", d.HasCrystal("Turquoise", "Triclinic"), true)
}

// FR-062, FR-065: given a crystal showing, the page of its mineral is found by its name; one
// that the atlas has no page of stays as it is.
func TestTheWayToTheMineral(t *testing.T) {
	t.Parallel()
	d := on(CrystalsAt{View: OneStructure, Structure: "beryl"})
	before := d.Page()
	d.OpenMineral()
	same(t, "beryl's page", d.TheMineral().Name, "Beryl")
	d.OpenCrystalOf("Ice", "Hexagonal")
	ice := d.Page()
	d.OpenMineral()
	same(t, "with no page of it", d.Page(), ice)
	beryl := Page{Subject: Minerals}
	all := []atlas.Findable[Page]{{Name: "Beryl", Page: before}, {Name: "beryl", Page: beryl}}
	name, page := MineralAmong(all, []string{"Emerald", "Beryl"}, before)
	same(t, "its name", name, "beryl")
	same(t, "its page", page, before.With(beryl))
}

// FR-014: a structure is found by its name and by those of its articles.
func TestAStructureIsFound(t *testing.T) {
	t.Parallel()
	d := opened()
	rows := d.Find("beryl").Rows
	i := slices.IndexFunc(rows, func(r atlas.Listed) bool { return strings.HasPrefix(r.Under, "Crystals") })
	if i < 0 {
		t.Fatal("beryl's structure is not found")
	}
	same(t, "found", rows[i].Name, "Beryl")
	d.Look(rows[i].At)
	same(t, "opened", d.TheCrystal().Name, "Beryl")
}

// FR-006: given a place that is there no longer, the nearest that is there is shown; a
// mineral whose structure has come to be held shows it.
func TestAPlaceKeptIsMended(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ kept, want CrystalsAt }{
		{CrystalsAt{View: 99}, CrystalsAt{}},
		{CrystalsAt{View: -1, Structure: "beryl"}, CrystalsAt{Structure: "beryl"}},
		{CrystalsAt{View: OneStructure, Structure: "gone"}, CrystalsAt{View: AllStructures}},
		{CrystalsAt{View: FourteenLattices, Mineral: "Opal", System: "x"}, CrystalsAt{View: FourteenLattices}},
		{CrystalsAt{View: OneCell, Mineral: "Beryl", System: "Hexagonal"}, CrystalsAt{View: OneStructure, Structure: "beryl"}},
		{CrystalsAt{View: OneCell, Mineral: "Opal", System: "Amorphous"}, CrystalsAt{}},
		{CrystalsAt{View: OneCell, System: "Cubic"}, CrystalsAt{}},
		{CrystalsAt{View: OneCell, Mineral: "Lazurite", System: "Cubic"}, CrystalsAt{View: OneCell, Mineral: "Lazurite", System: "Cubic"}},
	} {
		same(t, "mended", on(c.kept).Page().Crystals, c.want)
	}
}

// FR-006: a bookmark of any of the pages has a name of its own.
func TestWhatEachPageIsCalled(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Crystals)
	for _, c := range []struct {
		to   func()
		name string
	}{
		{d.TheSevenSystems, "Seven crystal systems"}, {d.TheFourteenLattices, "Fourteen ways to repeat in space"},
		{d.EveryStructure, "Where the atoms stand"}, {func() { d.OpenStructure(0) }, "Diamond"},
	} {
		c.to()
		d.Keep()
		rows, _ := d.Bookmarks()
		same(t, "the bookmark", rows[0].Name, c.name)
	}
}

// FR-004: About these figures names every record with all of its authors.
func TestTheRecordsAreNamed(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Crystals)
	var all string
	for _, b := range d.Figures().Body {
		all += b.Text + "\n"
	}
	holds(t, all, "Diamond: built from the edge", "Crystallography Open Database 5000095.", "G. Artioli, ")
	for _, s := range d.TheStructures().Of {
		holds(t, all, s.Name+": ", s.Record)
	}
	for _, way := range []func(){d.TheFourteenLattices, d.EveryStructure} {
		way()
		if d.Head().Credit == "" {
			t.Error("a page with no source")
		}
	}
}
