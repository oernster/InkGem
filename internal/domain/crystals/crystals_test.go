package crystals

import (
	"errors"
	"strings"
	"testing"

	"remarkablepro-common/domain/figures"
	"remarkablepro-common/domain/solid"
)

func whole(n int64) figures.Decimal { return figures.Decimal{Digits: n} }

// diamond is carbon at the points of a face-centred cube and a quarter along from each.
func diamond() Structure {
	s := Structure{
		Key: "diamond", Name: "Diamond", Pages: []string{"Diamond"}, System: Cubic, Group: "F d -3 m", Pairs: []solid.Pair{{A: "C", B: "C", Within: 160}},
		Density: whole(3516), Least: whole(3500), Most: whole(3530), Several: [3]int{2, 2, 1},
	}
	c := Lattice{Cubic, FaceCentred}.Cell()
	s.Cell = solid.Cell{Edges: [3]figures.Decimal{{Digits: 3567, Places: 1}, {Digits: 3567, Places: 1}, {Digits: 3567, Places: 1}}, Angles: c.Angles}
	for _, a := range c.Atoms {
		q := a.At
		for w := range q {
			q[w] += .25
		}
		s.Cell.Atoms = append(s.Cell.Atoms, solid.Atom{Element: "C", At: a.At}, solid.Atom{Element: "C", At: q})
	}
	return s
}

// FR-060: given the seven systems, each has its rule and a cell that keeps it.
func TestTheSevenSystemsEachKeepTheirRule(t *testing.T) {
	t.Parallel()
	if Systems != 7 {
		t.Fatalf("%d systems", Systems)
	}
	seen := map[string]bool{}
	for s := range Systems {
		c := s.Cell()
		if !s.keeps(&c) || s.Rule() == "" || seen[s.String()] {
			t.Errorf("%s: %q and a %s cell", s, s.Rule(), c.System())
		}
		seen[s.String()] = true
		if got, ok := SystemOf("  " + strings.ToLower(s.String()) + " (its class)"); !ok || got != s {
			t.Errorf("%s is read as %s", s, got)
		}
		for i, a := range c.Angles {
			for j, b := range c.Angles[:i] {
				if s == Cubic && (a != b || c.Edges[i] != c.Edges[j]) {
					t.Error("a cube has all its edges and angles alike")
				}
			}
		}
	}
	none := System(-1)
	if c := none.Cell(); none.String() != "" || none.Rule() != "" || c.Edges[0].Digits != 0 || Systems.Known() {
		t.Error("an eighth system")
	}
}

// FR-060: the words of a source tell the system: the first named where there are two.
func TestASystemIsReadFromWords(t *testing.T) {
	t.Parallel()
	for words, want := range map[string]System{
		"Isometric": Cubic, "Triclinic or monoclinic": Triclinic, "Trigonal (quartz) or monoclinic (moganite)": Trigonal, "Rhombohedral": Trigonal,
	} {
		if got, ok := SystemOf(words); !ok || got != want {
			t.Errorf("%q is read as %s", words, got)
		}
	}
	for _, words := range []string{"", "Amorphous"} {
		if got, ok := SystemOf(words); ok {
			t.Errorf("%q is read as %s", words, got)
		}
	}
}

// FR-061: given the fourteen lattices, each has as many points as it should.
func TestTheFourteenLatticesHaveTheirPoints(t *testing.T) {
	t.Parallel()
	want := map[Lattice]int{
		{Cubic, Simple}: 8, {Cubic, BodyCentred}: 9, {Cubic, FaceCentred}: 14,
		{Tetragonal, Simple}: 8, {Tetragonal, BodyCentred}: 9,
		{Orthorhombic, Simple}: 8, {Orthorhombic, BaseCentred}: 10, {Orthorhombic, BodyCentred}: 9, {Orthorhombic, FaceCentred}: 14,
		{Hexagonal, Simple}: 8, {Trigonal, Rhombohedral}: 8,
		{Monoclinic, Simple}: 8, {Monoclinic, BaseCentred}: 10, {Triclinic, Simple}: 8,
	}
	if count := 14; len(want) != count || len(Lattices) != count {
		t.Fatalf("%d lattices", len(Lattices))
	}
	names := map[string]bool{}
	for _, l := range Lattices {
		names[l.System.String()+l.Centring.String()] = true
		if got := l.Points(); got != want[l] {
			t.Errorf("%s, %s: %d points, want %d", l.System, l.Centring, got, want[l])
		}
	}
	if len(names) != len(want) {
		t.Errorf("names of two alike: %v", names)
	}
}

// FR-061: a crystal's system and its lattice are two things: quartz stands under trigonal
// on the hexagonal lattice and corundum on the rhombohedral one.
func TestASystemIsNotALattice(t *testing.T) {
	t.Parallel()
	hexagonal, tilted, leaning := Hexagonal.Cell(), Trigonal.Cell(), Monoclinic.Cell()
	for _, c := range []struct {
		system System
		group  string
		cell   solid.Cell
		want   Lattice
		ok     bool
	}{
		{Trigonal, "P 32 2 1", hexagonal, Lattice{Hexagonal, Simple}, true},
		{Trigonal, "R -3 c :H", hexagonal, Lattice{Trigonal, Rhombohedral}, true},
		{Trigonal, "P 3", tilted, Lattice{Trigonal, Simple}, false},
		{Monoclinic, "I 1 2/m 1", leaning, Lattice{Monoclinic, BaseCentred}, true},
		{Orthorhombic, "B b m m", Orthorhombic.Cell(), Lattice{Orthorhombic, BaseCentred}, true},
		{Cubic, "", tilted, Lattice{}, false},
		{Cubic, "X 1", tilted, Lattice{}, false},
	} {
		if got, ok := latticeOf(c.system, c.group, &c.cell); got != c.want || ok != c.ok {
			t.Errorf("%s %q is on %v, %v", c.system, c.group, got, ok)
		}
	}
	if Hexagonal.keeps(&tilted) || !Trigonal.keeps(&hexagonal) || !Trigonal.keeps(&tilted) {
		t.Error("which cells a trigonal and a hexagonal crystal have")
	}
}

// FR-062: given diamond, a cell holds 8 atoms, each joined to four others.
func TestDiamondHoldsEightAtoms(t *testing.T) {
	t.Parallel()
	s := diamond()
	if err := s.Check(); err != nil {
		t.Fatal(err)
	}
	if n := len(s.Atoms()); n != 8 {
		t.Errorf("%d atoms", n)
	}
	if got := s.Around("C"); got.Fewest != 4 || got.Most != 4 {
		t.Errorf("%d to %d neighbours", got.Fewest, got.Most)
	}
	if s.Lattice() != (Lattice{Cubic, FaceCentred}) || s.Shares() || len(s.Hidden()) != 0 {
		t.Errorf("on %v; hidden %v", s.Lattice(), s.Hidden())
	}
	if n := s.Nanometres(); n[0].String() != "0.3567" {
		t.Errorf("an edge of %s nm", n[0])
	}
	// 8 corners, 6 faces and 4 within; more in more cells
	if one, more := len(s.Model([3]int{}).Balls), len(s.Model(s.Several).Balls); one != 18 || more <= one {
		t.Errorf("%d and %d balls", one, more)
	}
	if _, _, _, bad := s.Crowded(); bad {
		t.Error("its atoms crowd")
	}
	s.Pairs = nil
	if a, b, far, bad := s.Crowded(); !bad || a != "C" || b != "C" || far < 150 || far > 160 {
		t.Errorf("%s stands %.0f pm from %s and nothing is said", a, far, b)
	}
}

// FR-062: diamond's atoms are joined every way; those of one flat layer are a sheet.
func TestASheetIsFlat(t *testing.T) {
	t.Parallel()
	s := diamond()
	if s.Sheets() {
		t.Error("diamond is no pile of sheets")
	}
	s.Cell.Atoms = []solid.Atom{{Element: "C"}, {Element: "C", At: [3]float64{.4, 0, 0}}}
	if !s.Sheets() {
		t.Error("two atoms at one height are a sheet")
	}
	s.Pairs = nil
	if s.Sheets() {
		t.Error("atoms that nothing joins are no sheet")
	}
}

// FR-062: a place that atoms share shows the element most of them are; one less than half
// full shows none.
func TestASharedPlaceShowsWhatThereIsMostOf(t *testing.T) {
	t.Parallel()
	part := func(element string, fills, at float64) solid.Atom {
		return solid.Atom{Element: element, At: [3]float64{at, 0, 0}, Part: fills}
	}
	s := Structure{Cell: solid.Cell{Atoms: []solid.Atom{part("Al", .3, 0), part("Si", .7, 0), part("Na", .2, .5), part("O", 1, .25)}}}
	if got := strings.Join(s.Elements(), " "); got != "O Si" {
		t.Errorf("shows %s", got)
	}
	if got := strings.Join(s.Hidden(), " "); got != "Al Na" || !s.Shares() {
		t.Errorf("hides %s", got)
	}
}

// FR-063: given a structure whose density is more than 1.5% outside its mineral's range, it
// is refused, as is one that is otherwise not its mineral's.
func TestAWrongStructureIsRefused(t *testing.T) {
	t.Parallel()
	for name, plant := range map[string]func(s *Structure){
		"3.0% light":            func(s *Structure) { s.Density = whole(3395) },
		"4.5% heavy":            func(s *Structure) { s.Density = whole(3689) },
		"no name":               func(s *Structure) { s.Name = "" },
		"no atoms":              func(s *Structure) { s.Cell.Atoms = nil },
		"another system":        func(s *Structure) { s.System = Hexagonal },
		"another system's cell": func(s *Structure) { s.Cell.Edges[2] = whole(400) },
		"no lattice":            func(s *Structure) { s.Group = "C 1" },
		"no range":              func(s *Structure) { s.Least = whole(0) },
		"a range upside down":   func(s *Structure) { s.Least, s.Most = s.Most, s.Least },
	} {
		s := diamond()
		plant(&s)
		if err := s.Check(); !errors.Is(err, ErrStructure) {
			t.Errorf("%s: %v", name, err)
		}
	}
	s := diamond()
	s.Density = whole(3448) // 1.49% under
	if err := s.Check(); err != nil {
		t.Error(err)
	}
}

// FR-065: given a mineral, its structure is drawn or its system's cell; a stone that is no
// crystal has neither.
func TestAMineralShowsItsStructureOrItsSystem(t *testing.T) {
	t.Parallel()
	a := Atlas{Structures: []Structure{diamond()}}
	if err := a.Check(); err != nil {
		t.Fatal(err)
	}
	if d := a.For("Diamond", ""); d.Structure == nil || d.System != Cubic || !d.Crystal {
		t.Errorf("diamond: %v", d)
	}
	if d := a.For("Turquoise", "Triclinic"); d.Structure != nil || d.System != Triclinic || !d.Crystal {
		t.Errorf("turquoise: %v", d)
	}
	if d := a.For("Opal", "Amorphous"); d.Structure != nil || d.Crystal {
		t.Errorf("opal: %v", d)
	}
	a.Structures = append(a.Structures, diamond())
	if err := a.Check(); !errors.Is(err, ErrStructure) {
		t.Error("one mineral has two structures")
	}
}

func TestAnElementHasItsName(t *testing.T) {
	t.Parallel()
	if ElementName("S") != "sulfur" || ElementName("Xx") != "Xx" {
		t.Error("the names of the elements")
	}
}
