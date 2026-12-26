package packed

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/solid"

	"inkgem/internal/domain/crystals"
)

func held(t *testing.T) crystals.Atlas {
	t.Helper()
	all, err := Structures()
	if err != nil {
		t.Fatal(err)
	}
	return all
}

// FR-062: at least eighteen structures are held, each with who published it; diamond's
// cell has 8 atoms, quartz is trigonal on the hexagonal lattice.
func TestTheStructuresHeld(t *testing.T) {
	t.Parallel()
	const least = 18
	all := held(t)
	if n := len(all.Structures); n < least {
		t.Errorf("%d structures", n)
	}
	for i := range all.Structures {
		s := &all.Structures[i]
		if (s.Record == "") != (s.Key == "diamond") || s.Record != "" && (len(s.Authors) == 0 || s.Year == "") {
			t.Errorf("%s: record %q of %s by %q", s.Name, s.Record, s.Year, s.Authors)
		}
		for _, e := range s.Elements() {
			if crystals.ElementName(e) == e {
				t.Errorf("%s: no name for %s", s.Name, e)
			}
		}
	}
	if s, ok := all.Of("Diamond"); !ok || len(s.Atoms()) != 8 {
		t.Error("diamond's cell")
	}
	if s, ok := all.Of("Quartz"); !ok || s.System != crystals.Trigonal || s.Lattice() != (crystals.Lattice{System: crystals.Hexagonal}) {
		t.Error("quartz's system and lattice")
	}
	if s, ok := all.Of("Beryl"); !ok || strings.Join(s.Elements(), " ") != "Al Be O Si" || len(s.Hidden()) == 0 {
		t.Error("beryl's atoms")
	}
}

// FR-062: of all that are held only graphite is drawn as sheets.
func TestGraphiteAloneIsSheets(t *testing.T) {
	t.Parallel()
	all := held(t)
	for i := range all.Structures {
		if s := &all.Structures[i]; s.Sheets() != (s.Key == "graphite") {
			t.Errorf("%s: sheets %v", s.Name, s.Sheets())
		}
	}
}

// FR-062: what beryl's page says holds of its record: six silicons joined by oxygen are a
// ring and an oxygen that nothing joins stands in its channel.
func TestBerylsRings(t *testing.T) {
	t.Parallel()
	all := held(t)
	s, _ := all.Of("Beryl")
	m := s.Model(s.Several)
	joined := make([][]int, len(m.Balls))
	for _, j := range m.Joins {
		joined[j[0]], joined[j[1]] = append(joined[j[0]], j[1]), append(joined[j[1]], j[0])
	}
	var walk func(i int, seen map[int]bool)
	walk = func(i int, seen map[int]bool) {
		seen[i] = true
		for _, o := range joined[i] {
			for _, si := range joined[o] {
				if m.Balls[o].Element == "O" && m.Balls[si].Element == "Si" && !seen[si] {
					walk(si, seen)
				}
			}
		}
	}
	const ring = 6
	most, alone := 0, 0
	for i, b := range m.Balls {
		if b.Element == "Si" {
			seen := map[int]bool{}
			walk(i, seen)
			most = max(most, len(seen))
		}
		if b.Element == "O" && len(joined[i]) == 0 {
			alone++
		}
	}
	if most != ring || alone == 0 {
		t.Errorf("rings of %d silicons and %d oxygens alone", most, alone)
	}
}

// FR-065: given every mineral of the gemstones, each has a structure or its system's cell;
// those that are no crystals have neither.
func TestEveryMineralHasAStructureOrASystem(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("testdata/minerals.json")
	if err != nil {
		t.Fatal(err)
	}
	var minerals []struct{ Page, System string }
	if err := json.Unmarshal(raw, &minerals); err != nil {
		t.Fatal(err)
	}
	all := held(t)
	var structures, systems, neither []string
	for _, m := range minerals {
		switch d := all.For(m.Page, m.System); {
		case d.Structure != nil:
			structures = append(structures, m.Page)
			if of, ok := crystals.SystemOf(m.System); ok && of != d.System {
				t.Errorf("%s is %s to its article and %s here", m.Page, m.System, d.System)
			}
		case d.Crystal:
			systems = append(systems, m.Page)
		default:
			neither = append(neither, m.Page)
		}
	}
	if want := []string{"Jet (gemstone)", "Obsidian", "Opal"}; !slices.Equal(neither, want) {
		t.Errorf("no crystal: %q, want %q", neither, want)
	}
	t.Log(len(structures), "with a structure:", structures)
	t.Log(len(systems), "with a system's cell:", systems)
}

// FR-063: a file with a wrong cell is refused, as is one that is not whole.
func TestABadStructuresFileIsRefused(t *testing.T) {
	t.Parallel()
	good := held(t)
	raw, err := EncodeStructures(good)
	if err != nil || !bytes.Equal(raw, structuresBuiltIn) {
		t.Fatalf("not written as it was read: %v", err)
	}
	for name, bad := range map[string][]byte{
		"empty": nil, "none": []byte("{}"), "cut": raw[:len(raw)/2], "too large": make([]byte, mostStructureBytes+1),
	} {
		if _, err := ReadStructures(bad); !errors.Is(err, ErrStructures) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, plant := range map[string]func(s *crystals.Structure){
		"a wrong density": func(s *crystals.Structure) { s.Density = s.Density.Shift(1) },
		"a wrong cell":    func(s *crystals.Structure) { s.Cell.Edges[0] = s.Cell.Edges[0].Shift(1) },
		"too many atoms":  func(s *crystals.Structure) { s.Cell.Atoms = append(s.Cell.Atoms, make([]solid.Atom, mostAtoms)...) },
		"too many cells":  func(s *crystals.Structure) { s.Several[0] = 1 << 40 },
		"no cells":        func(s *crystals.Structure) { s.Several[2] = 0 },
	} {
		all := held(t)
		plant(&all.Structures[0])
		if _, err := EncodeStructures(all); !errors.Is(err, ErrStructures) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
