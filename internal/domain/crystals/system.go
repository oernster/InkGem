// Package crystals is how the atoms of a gemstone are set out: the seven systems its
// cell may be of, the fourteen lattices its points may repeat on and the structures
// measured, each held to its mineral's density (REQUIREMENTS.md FR-060 to FR-065).
package crystals

import (
	"strings"

	"remarkablepro-common/domain/figures"
	"remarkablepro-common/domain/solid"
)

// System is one of the seven: what turning a crystal leaves as it was. It is told by
// the crystal's symmetry; a lattice is told by its points (FR-061). Quartz is trigonal
// on a lattice whose cell is hexagonal.
type System int

const (
	Cubic System = iota
	Tetragonal
	Orthorhombic
	Hexagonal
	Trigonal
	Monoclinic
	Triclinic
	Systems
)

// box is a cell's edges in hundredths of the first and its angles in degrees.
type box struct{ edges, angles [3]int64 }

// kinds are each system's names, its rule and a cell that keeps it, as wide as it is
// drawn: no mineral's own.
var kinds = [Systems]struct {
	name  string
	rule  string
	other string // what else a source may call it
	drawn box
}{
	Cubic:        {"Cubic", "a = b = c; all 90°", "isometric", box{[3]int64{100, 100, 100}, [3]int64{90, 90, 90}}},
	Tetragonal:   {"Tetragonal", "a = b; all 90°", "", box{[3]int64{100, 100, 145}, [3]int64{90, 90, 90}}},
	Orthorhombic: {"Orthorhombic", "a, b, c differ; all 90°", "", box{[3]int64{100, 135, 165}, [3]int64{90, 90, 90}}},
	Hexagonal:    {"Hexagonal", "a = b; 90°, 90°, 120°", "", box{[3]int64{100, 100, 140}, [3]int64{90, 90, 120}}},
	Trigonal:     {"Trigonal", "a = b; one threefold axis", "rhombohedral", box{[3]int64{100, 100, 100}, [3]int64{75, 75, 75}}},
	Monoclinic:   {"Monoclinic", "a, b, c differ; two of 90°", "", box{[3]int64{100, 125, 150}, [3]int64{90, 110, 90}}},
	Triclinic:    {"Triclinic", "a, b, c differ; none need be 90°", "", box{[3]int64{100, 120, 150}, [3]int64{75, 105, 80}}},
}

// Known says that a system is one of the seven.
func (s System) Known() bool { return s >= 0 && s < Systems }

func (s System) String() string {
	if !s.Known() {
		return ""
	}
	return kinds[s].name
}

// Rule is what holds of the edges and the angles of its cell.
func (s System) Rule() string {
	if !s.Known() {
		return ""
	}
	return kinds[s].rule
}

// Cell is a cell of the system with none of a mineral's lengths (FR-060, FR-065).
func (s System) Cell() (c solid.Cell) {
	if !s.Known() {
		return c
	}
	for i := range c.Edges {
		c.Edges[i], c.Angles[i] = figures.Decimal{Digits: kinds[s].drawn.edges[i]}, figures.Decimal{Digits: kinds[s].drawn.angles[i]}
	}
	c.Times = one
	return c
}

// one is a cell alone.
var one = [3]int{1, 1, 1}

// SystemOf is the first system that the words of a source name; false for none, as of
// opal, which is no crystal.
func SystemOf(words string) (of System, ok bool) {
	words = strings.ToLower(words)
	first := len(words)
	for s, k := range kinds {
		for _, name := range []string{strings.ToLower(k.name), k.other} {
			if at := strings.Index(words, name); name != "" && at >= 0 && at < first {
				first, of, ok = at, System(s), true
			}
		}
	}
	return of, ok
}

// keeps says that a measured cell is one that a crystal of the system may have. A
// trigonal crystal's is a rhombohedron or stands on a rhombus as a hexagonal one's.
func (s System) keeps(c *solid.Cell) bool {
	got := c.System()
	switch s {
	case Trigonal:
		return got == solid.HexagonalCell || got == solid.RhombohedralCell
	case Hexagonal:
		return got == solid.HexagonalCell
	}
	return s.Known() && got == strings.ToLower(s.String())
}
