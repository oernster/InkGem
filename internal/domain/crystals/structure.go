package crystals

import (
	"errors"
	"fmt"
	"math"
	"slices"

	"remarkablepro-common/domain/figures"
	"remarkablepro-common/domain/solid"
)

// Off is how far outside its mineral's published density a structure's own may lie, in
// parts of it (FR-063).
const Off = 0.015

// ErrStructure is a structure that is not what its mineral is known to be.
var ErrStructure = errors.New("not the structure of its mineral")

// Structure is where the atoms of a mineral are, by one published record (FR-062).
type Structure struct {
	Key  string // its own, which never changes
	Name string
	// Pages are the titles of the articles on the minerals that it is the structure of.
	Pages  []string
	System System
	Group  string // the name of its symmetry, as the record writes it
	// Cell is the cell with every place, its edges in picometres.
	Cell solid.Cell
	// Pairs are the elements that are joined and within how many picometres.
	Pairs []solid.Pair
	// Record is the number of its file at the Crystallography Open Database, empty for one
	// built from an edge and a symmetry; Authors and Year are who published it and when.
	Record  string
	Authors []string
	Year    string
	// Density is worked out from the cell and its atoms; Least and Most are the mineral's
	// published range. All are in kg/m³.
	Density, Least, Most figures.Decimal
	// Several is how many cells are drawn each way where more than one is.
	Several [3]int
	Note    string // what a reader should know of this record, if anything
}

// Lattice is the one of the fourteen it repeats on.
func (s *Structure) Lattice() Lattice {
	l, _ := latticeOf(s.System, s.Group, &s.Cell)
	return l
}

// halfFull is how much of a place must be filled for a ball to stand there.
const halfFull = 0.5

// place is one place of a cell with all that share it: the most of one element.
type place struct {
	main  solid.Atom
	total float64
}

func (s *Structure) places() (out []place) {
	const hair = 1e-3 // in parts of an edge
	for _, a := range s.Cell.Atoms {
		i := slices.IndexFunc(out, func(p place) bool {
			for w := range a.At {
				if math.Abs(a.At[w]-p.main.At[w]) > hair {
					return false
				}
			}
			return true
		})
		if i < 0 {
			out = append(out, place{a, a.Fills()})
			continue
		}
		out[i].total += a.Fills()
		if a.Fills() > out[i].main.Fills() {
			out[i].main = a
		}
	}
	return out
}

// Atoms are those drawn of a cell: at each place that is at least half full the element
// there is most of (FR-062). There are 8 in diamond's.
func (s *Structure) Atoms() (out []solid.Atom) {
	for _, p := range s.places() {
		if p.total >= halfFull {
			out = append(out, solid.Atom{Element: p.main.Element, At: p.main.At})
		}
	}
	return out
}

// Elements are those of the atoms drawn, each once, in the order of the alphabet.
func (s *Structure) Elements() []string { return named(s.Atoms()) }

// Hidden are the elements of the cell that no ball stands for: they fill a place less than
// half or share one with more of another.
func (s *Structure) Hidden() []string {
	shown := s.Elements()
	return slices.DeleteFunc(named(s.Cell.Atoms), func(e string) bool { return slices.Contains(shown, e) })
}

// Shares says that some place of its cell is not filled by one element alone.
func (s *Structure) Shares() bool {
	return slices.ContainsFunc(s.Cell.Atoms, func(a solid.Atom) bool { return a.Fills() != 1 })
}

func named(of []solid.Atom) (out []string) {
	for _, a := range of {
		if !slices.Contains(out, a.Element) {
			out = append(out, a.Element)
		}
	}
	slices.Sort(out)
	return out
}

// Model is what is drawn of so many cells each way: one cell where that is nothing.
func (s *Structure) Model(times [3]int) solid.Model {
	c := s.drawn()
	if c.Times = times; times == [3]int{} {
		c.Times = one
	}
	return c.Model(s.Pairs)
}

// flat is how far above one another two atoms of one sheet may be, in picometres.
const flat = 10

// Sheets says that its atoms are joined in flat sheets alone, one over another, as
// graphite's are: a single cell of it shows too little of a sheet to be told for one.
func (s *Structure) Sheets() bool {
	m := s.Model(one)
	return len(m.Joins) > 0 && !slices.ContainsFunc(m.Joins, func(j [2]int) bool {
		const up = 2 // the way that is upright to the first two edges
		return math.Abs(m.Balls[j[0]].At[up]-m.Balls[j[1]].At[up]) > flat
	})
}

// Around is how many neighbours the atoms of an element are joined to in the whole
// crystal and how far off they are.
func (s *Structure) Around(element string) solid.Around {
	c := s.drawn()
	return c.Around(element, s.Pairs)
}

func (s *Structure) drawn() solid.Cell {
	c := s.Cell
	c.Atoms = s.Atoms()
	return c
}

// clear is how near two atoms can stand that are not joined, in picometres. The oxygens of
// one carbonate, the nearest that do, are 222 apart.
const clear = 200

// Crowded finds two atoms that stand nearer than any do that are not joined, as a wrong
// place in a record has them.
func (s *Structure) Crowded() (a, b string, far float64, ok bool) {
	m := s.Model(one)
	joined := map[[2]int]bool{}
	for _, j := range m.Joins {
		joined[j] = true
	}
	for i, p := range m.Balls {
		for j, q := range m.Balls[:i] {
			if far := solid.Apart(p.At, q.At); far < clear && !joined[[2]int{j, i}] {
				return q.Element, p.Element, far, true
			}
		}
	}
	return "", "", 0, false
}

// Nanometres are the lengths of the edges.
func (s *Structure) Nanometres() (out [3]figures.Decimal) {
	const fromPicometres = -3 // powers of ten
	for i, e := range s.Cell.Edges {
		out[i] = e.Shift(fromPicometres)
	}
	return out
}

// Check holds a structure to its system, to its symmetry and to its mineral's density
// (FR-063).
func (s *Structure) Check() error {
	fault := func(what string, of ...any) error {
		return fmt.Errorf("%w: %s: %s", ErrStructure, s.Name, fmt.Sprintf(what, of...))
	}
	switch _, known := latticeOf(s.System, s.Group, &s.Cell); {
	case s.Key == "" || s.Name == "" || len(s.Pages) == 0 || len(s.Atoms()) == 0:
		return fault("no key, name, page or atoms")
	case !s.System.keeps(&s.Cell):
		return fault("a %s cell is not one of a %s crystal", s.Cell.System(), s.System)
	case !known:
		return fault("%q is on none of the fourteen lattices", s.Group)
	case s.Least.Float() <= 0 || s.Least.Float() > s.Most.Float():
		return fault("no published density to hold it to")
	case !solid.Agrees(s.Density.Float(), s.Least.Float(), s.Most.Float(), Off):
		return fault("its cell weighs %s kg/m³, not %s to %s", s.Density, s.Least, s.Most)
	}
	return nil
}

// Atlas is every structure held.
type Atlas struct{ Structures []Structure }

// Check holds each to Structure.Check and lets no key or page stand for two.
func (a *Atlas) Check() (faults error) {
	keys, pages := map[string]bool{}, map[string]bool{}
	for i := range a.Structures {
		s := &a.Structures[i]
		faults = errors.Join(faults, s.Check())
		if keys[s.Key] {
			faults = errors.Join(faults, fmt.Errorf("%w: two are %s", ErrStructure, s.Key))
		}
		keys[s.Key] = true
		for _, p := range s.Pages {
			if pages[p] {
				faults = errors.Join(faults, fmt.Errorf("%w: two are of %s", ErrStructure, p))
			}
			pages[p] = true
		}
	}
	return faults
}

// Of is the structure of the mineral an article is on; false when none is held.
func (a *Atlas) Of(page string) (*Structure, bool) {
	i := slices.IndexFunc(a.Structures, func(s Structure) bool { return slices.Contains(s.Pages, page) })
	if i < 0 {
		return nil, false
	}
	return &a.Structures[i], true
}

// Drawing is what is shown of how a mineral is built: its Structure; where that is
// nil the cell of its System marked Schematic. Crystal is false for one that is no
// crystal, of which neither is.
type Drawing struct {
	Structure *Structure
	System    System
	Crystal   bool
}

// For is what to draw of the mineral an article is on, whose crystal system is as those
// words say (FR-065).
func (a *Atlas) For(page, system string) Drawing {
	if s, ok := a.Of(page); ok {
		return Drawing{Structure: s, System: s.System, Crystal: true}
	}
	s, ok := SystemOf(system)
	return Drawing{System: s, Crystal: ok}
}
