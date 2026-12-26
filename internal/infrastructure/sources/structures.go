package sources

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/domain/figures"
	"remarkablepro-common/domain/solid"
	"remarkablepro-common/infrastructure/cif"
	"remarkablepro-common/infrastructure/pinned"

	"inkgem/internal/domain/crystals"
)

// ErrStructure is something written down of a structure that its source does not say.
var ErrStructure = errors.New("not what the structure's source has")

// WrittenStructures is what is kept by hand beside packgem of the structures. Weights is
// the page of the elements' atomic weights. Left are the records looked at and not used,
// each with the reason.
type WrittenStructures struct {
	Weights    Piece
	Structures []WrittenStructure
	Left       []struct{ Name, File, Why string }
}

// WrittenStructure is one: a File of the Crystallography Open Database with its SHA-256
// or one Laid from an edge. Pages are the articles on the minerals it is the structure of.
// Beyond is how far past the last face, in parts of an edge, an atom is still drawn with
// those on it: graphite's sheets are not set down quite flat.
type WrittenStructure struct {
	Key, Name, System string
	Pages             []string
	File, Sum         string
	Laid              *WrittenCell
	Density           WrittenRange
	Pairs             []WrittenPair
	Several           [3]int
	Beyond            float64
	Note              string
}

// WrittenCell is a face-centred cube of one element whose places its symmetry sets,
// leaving only the edge, in ångströms: the atoms of Basis stand at each point.
type WrittenCell struct {
	Element, Group string
	Basis          [][3]float64
	Edge           string
	Piece
}

// WrittenRange is a mineral's published density in g/cm³: from Least to Most or a figure
// Of with so much Over and Under it.
type WrittenRange struct {
	Least, Most     string
	Of, Over, Under string
	Piece
}

// WrittenPair is two elements joined within so many picometres. Has is the fewest and the
// most of B that each A must then have.
type WrittenPair struct {
	A, B   string
	Within float64
	Has    [2]int
}

// Piece is where a figure was read: words of a page at a revision, written down as they
// stand there.
type Piece struct {
	Page     string
	Revision int64
	Says     string
}

// Revisions are the pages read by their titles.
func (w WrittenStructures) Revisions() map[string]int64 {
	out := map[string]int64{w.Weights.Page: w.Weights.Revision}
	for _, s := range w.Structures {
		out[s.Density.Page] = s.Density.Revision
		if s.Laid != nil {
			out[s.Laid.Page] = s.Laid.Revision
		}
	}
	return out
}

// Structures makes the structures from the wikitexts of the pages by title and the files
// of the database by name, each held to its mineral's density (FR-062, FR-063).
func Structures(in WrittenStructures, pages map[string]string, files map[string][]byte) (out crystals.Atlas, faults error) {
	weights := weighed(pages[in.Weights.Page])
	used := map[string]bool{}
	for _, w := range in.Structures {
		used[w.File] = true
		s, err := w.read(pages, files, weights)
		if err != nil {
			faults = errors.Join(faults, fmt.Errorf("%s: %w", w.Name, err))
			continue
		}
		out.Structures = append(out.Structures, s)
	}
	for _, l := range in.Left {
		if used[l.File] || l.Why == "" {
			faults = errors.Join(faults, fmt.Errorf("%w: %s is used or left out for no reason", ErrStructure, l.Name))
		}
	}
	if faults == nil {
		faults = out.Check()
	}
	return out, faults
}

const (
	toKilograms = 3 // powers of ten from g/cm³ to kg/m³
	toPM        = 2 // powers of ten from ångströms to picometres
	digits      = 4 // of a density worked out
)

func (w WrittenStructure) read(pages map[string]string, files map[string][]byte, weights map[string]float64) (s crystals.Structure, err error) {
	s = crystals.Structure{Key: w.Key, Name: w.Name, Pages: w.Pages, Several: w.Several, Note: w.Note}
	known := false
	if s.System, known = crystals.SystemOf(w.System); !known {
		return s, fmt.Errorf("%w: the system %q", ErrStructure, w.System)
	}
	if w.Laid != nil {
		err = w.Laid.lay(&s, pages)
	} else {
		err = w.record(&s, files)
	}
	if err != nil {
		return s, err
	}
	s.Cell.Beyond = w.Beyond
	if s.Least, s.Most, err = w.Density.read(pages); err != nil {
		return s, err
	}
	for _, a := range s.Cell.Atoms {
		if weights[a.Element] == 0 {
			return s, fmt.Errorf("%w: no atomic weight of %q", ErrStructure, a.Element)
		}
	}
	s.Density = figures.Near(s.Cell.Density(func(element string) float64 { return weights[element] }), digits)
	for _, p := range w.Pairs {
		s.Pairs = append(s.Pairs, solid.Pair{A: p.A, B: p.B, Within: p.Within})
	}
	return s, w.joined(&s)
}

// record fills in a structure from its file, which must be the version named.
func (w WrittenStructure) record(s *crystals.Structure, files map[string][]byte) error {
	body := files[w.File]
	if err := pinned.Check(w.File, w.Sum, body); err != nil {
		return err
	}
	e, err := cif.Read(string(body))
	if err != nil {
		return err
	}
	if e.Number == "" || e.Number+cifEnds != w.File || len(e.Authors) == 0 || e.Year == "" {
		return fmt.Errorf("%w: it is number %q, of %s by %q", ErrStructure, e.Number, e.Year, e.Authors)
	}
	s.Cell, s.Group, s.Record, s.Authors, s.Year = e.Cell, e.Group, e.Number, e.Authors, e.Year
	return nil
}

const cifEnds = ".cif"

// lay fills in a structure from its edge.
func (w WrittenCell) lay(s *crystals.Structure, pages map[string]string) error {
	if err := w.holds(pages, w.Edge); err != nil {
		return err
	}
	edge, err := figures.Parse(w.Edge)
	if err != nil {
		return err
	}
	points := crystals.Lattice{System: crystals.Cubic, Centring: crystals.FaceCentred}.Cell()
	s.Cell, s.Group = solid.Cell{Angles: points.Angles}, w.Group
	for i := range s.Cell.Edges {
		s.Cell.Edges[i] = edge.Shift(toPM)
	}
	for _, p := range points.Atoms {
		for _, b := range w.Basis {
			s.Cell.Atoms = append(s.Cell.Atoms, solid.Atom{Element: w.Element, At: [3]float64{p.At[0] + b[0], p.At[1] + b[1], p.At[2] + b[2]}})
		}
	}
	return nil
}

// holds checks that a page says a piece and that the piece has each figure.
func (p Piece) holds(pages map[string]string, shown ...string) error {
	if p.Says == "" || !strings.Contains(pages[p.Page], p.Says) {
		return fmt.Errorf("%w: %s does not say %q", ErrStructure, p.Page, p.Says)
	}
	has := number.FindAllString(p.Says, -1)
	for _, n := range shown {
		if !slices.Contains(has, n) {
			return fmt.Errorf("%w: %q does not have %q", ErrStructure, p.Says, n)
		}
	}
	return nil
}

var number = regexp.MustCompile(`\d*\.?\d+`)

// read is a range in kg/m³.
func (r WrittenRange) read(pages map[string]string) (least, most figures.Decimal, err error) {
	written := []string{r.Least, r.Most}
	if r.Of != "" {
		written = []string{r.Of, r.Over, r.Under}
	}
	if err := r.holds(pages, written...); err != nil {
		return least, most, err
	}
	var of []figures.Decimal
	for _, text := range written {
		d, err := figures.Parse(leading(text))
		if err != nil {
			return least, most, err
		}
		of = append(of, d.Shift(toKilograms))
	}
	if r.Of != "" {
		return of[0].Less(of[2]), of[0].Plus(of[1]), nil
	}
	return of[0], of[1], nil
}

// leading is a number with the nought that a source may leave out before its point.
func leading(text string) string {
	if strings.HasPrefix(text, ".") {
		return "0" + text
	}
	return text
}

// joined checks that the pairs give each atom the neighbours its kind has and that no two
// atoms stand where only joined ones could.
func (w WrittenStructure) joined(s *crystals.Structure) error {
	for _, p := range w.Pairs {
		c := s.Cell
		c.Atoms = s.Atoms()
		got := c.Around(p.A, []solid.Pair{{A: p.A, B: p.B, Within: p.Within}})
		if got.Fewest != p.Has[0] || got.Most != p.Has[1] {
			return fmt.Errorf("%w: %s has %d to %d of %s within %v pm, not %v", ErrStructure, p.A, got.Fewest, got.Most, p.B, p.Within, p.Has)
		}
	}
	if a, b, far, ok := s.Crowded(); ok {
		return fmt.Errorf("%w: %s stands %.0f pm from %s and is not joined to it", ErrStructure, a, far, b)
	}
	return nil
}

var (
	weightLine = regexp.MustCompile(`(?m)^\|\s*([A-Z][a-z]?)\s*=\s*(.*)$`)
	weightIn   = regexp.MustCompile(`\{\{val\|\s*(\d+(?:\.\d+)?)`)
)

// weighed are the atomic weights of the elements by symbol, the middle of a range where
// that is what is published.
func weighed(page string) map[string]float64 {
	out := map[string]float64{}
	for _, line := range weightLine.FindAllStringSubmatch(page, -1) {
		all := weightIn.FindAllStringSubmatch(line[2], -1)
		for _, one := range all {
			v, _ := strconv.ParseFloat(one[1], 64) // the pattern lets only a number by
			out[line[1]] += v / float64(len(all))
		}
	}
	return out
}
