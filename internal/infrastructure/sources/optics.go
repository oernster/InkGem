package sources

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/domain/figures"
	"remarkablepro-common/infrastructure/pinned"

	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/optics"
)

// ErrOptics is a record or a book that is not as it should be.
var ErrOptics = errors.New("not an index as its record gives it")

// WrittenIndex is a record chosen by hand: its file with the SHA-256 it must have, what was
// measured, by whom and when. The figures, the ray, the temperature and the paper's address
// are the file's own.
type WrittenIndex struct {
	Key, File, Sum, Material, Note, By string
	Year                               int
}

// WrittenOptics is what is kept by hand beside packgem. Agree is as far apart as two records
// of one material may lie at the yellow of sodium. Left are the records looked at and not
// used, each with the reason.
type WrittenOptics struct {
	Archive pinned.Source
	Folder  string // of the records in the archive
	Agree   string
	Records []WrittenIndex
	Stones  []optics.Stone
	Book    pinned.Source
	Told    []struct {
		Of     string
		Stones []string
	}
	Doubles []WrittenDouble
	Quoted  optics.Quoted
	Left    []struct{ File, Why string }
}

// Optics makes the indices from the files of the refractiveindex.info database, which open
// gives by their path in it; the spreads are from the text of G. F. Herbert Smith's book of
// 1919 (FR-040 to FR-046). The two indices of a stone with no records are the book's or those
// of its article, which the stones hold (FR-091).
func Optics(in WrittenOptics, open func(path string) ([]byte, error), book []byte, stones *gems.Atlas) (out optics.Atlas, faults error) {
	used := map[string]bool{}
	for _, w := range in.Records {
		used[w.File] = true
		body, err := open(in.Folder + w.File)
		if err == nil {
			err = pinned.Check(w.File, w.Sum, body)
		}
		r := optics.Record{}
		if err == nil {
			r, err = readIndex(w, string(body))
		}
		if err != nil {
			faults = errors.Join(faults, fmt.Errorf("%s: %w", w.Key, err))
			continue
		}
		out.Records = append(out.Records, r)
	}
	for _, l := range in.Left {
		if used[l.File] || l.Why == "" {
			faults = errors.Join(faults, fmt.Errorf("%w: %s is used or left out for no reason", ErrOptics, l.File))
		}
	}
	out.Stones = in.Stones
	smith, err := ReadSmith(string(book))
	faults = errors.Join(faults, pinned.Check(in.Book.Name, in.Book.Sum, book), err, agree(out.Records, in.Agree))
	for _, t := range in.Told {
		spread, err := figures.Parse(smith.Dispersion[t.Of])
		if err != nil {
			faults = errors.Join(faults, fmt.Errorf("%w: no spread of %s", ErrOptics, t.Of))
		}
		out.Told = append(out.Told, optics.Told{Of: t.Of, Spread: spread, Stones: t.Stones})
	}
	for _, w := range in.Doubles {
		d, err := w.double(smith, stones)
		faults = errors.Join(faults, err)
		out.Doubles = append(out.Doubles, d)
	}
	out.Quoted = in.Quoted
	faults = errors.Join(faults, quoted(string(book), in.Quoted.Edges), quoted(string(book), in.Quoted.Turned))
	if faults == nil {
		faults = out.Check()
	}
	return out, faults
}

// The words of a record's file: its parts, each headed at the margin, the kinds of data and
// what is read out of its notes.
var (
	indexPart    = regexp.MustCompile(`(?m)^([A-Z]+):.*$`)
	indexData    = regexp.MustCompile(`(?m)^  - type: (.+?) *$`)
	indexRange   = regexp.MustCompile(`(?m)^    wavelength_range: (\S+) (\S+) *$`)
	indexNumbers = regexp.MustCompile(`(?m)^    coefficients: (.+?) *$`)
	indexRow     = regexp.MustCompile(`(?m)^        (\S+) (\S+) *$`)
	indexWay     = regexp.MustCompile(`(?m)^    direction: (\S+) *$`)
	indexFileWay = regexp.MustCompile(`-(o|e|alpha|beta|gamma)\.yml$`)
	indexWarm    = regexp.MustCompile(`[Rr]oom temperature|\d+ °C`)
	indexKelvin  = regexp.MustCompile(`(?m)^    temperature: (\d+) *$`)
	indexLink    = regexp.MustCompile(`href="([^"]+)"`)
)

const (
	indexTable  = "tabulated n"
	indexAbsorb = "tabulated k" // beside an equation; how little the glass takes away
)

// indexForms are the database's names of the equations. Those of a gas and of a bare sum of
// powers belong to nothing here.
var indexForms = map[string]optics.Form{
	"formula 1": optics.SquaredPoles, "formula 2": optics.Poles, "formula 4": optics.Powers, indexTable: optics.Table,
}

// split is a text cut before each match, under the match's first group.
func split(text string, by *regexp.Regexp) (names, bodies []string) {
	at := by.FindAllStringSubmatchIndex(text, -1)
	for i, m := range at {
		end := len(text)
		if i+1 < len(at) {
			end = at[i+1][0]
		}
		names, bodies = append(names, text[m[2]:m[3]]), append(bodies, text[m[1]:end])
	}
	return names, bodies
}

// readIndex reads a record out of its file, held to what is written of it.
func readIndex(w WrittenIndex, text string) (optics.Record, error) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	parts := map[string]string{}
	names, bodies := split(text, indexPart)
	for i, name := range names {
		parts[name] = bodies[i]
	}
	r := optics.Record{Key: w.Key, Material: w.Material, Note: w.Note, File: w.File, Paper: optics.Paper{By: w.By, Year: w.Year}}
	says := parts["REFERENCES"]
	for _, name := range strings.Split(w.By, " and ") {
		if name != "others" && !strings.Contains(says, name) {
			return r, fmt.Errorf("%w: %q is not named in it", ErrOptics, name)
		}
	}
	if !strings.Contains(says, strconv.Itoa(w.Year)) {
		return r, fmt.Errorf("%w: it is not of %d", ErrOptics, w.Year)
	}
	if m := indexLink.FindStringSubmatch(says); m != nil {
		r.Paper.Address = m[1]
	}
	if warm := indexWarm.FindString(parts["COMMENTS"]); warm != "" {
		r.Temperature = strings.ToLower(warm[:1]) + warm[1:]
	} else if m := indexKelvin.FindStringSubmatch(parts["CONDITIONS"]); m != nil {
		r.Temperature = m[1] + " K"
	}
	if err := indexRay(&r, parts["CONDITIONS"]); err != nil {
		return r, err
	}
	if err := indexFigures(&r, parts["DATA"]); err != nil {
		return r, err
	}
	return r, sound(&r)
}

// indexRay reads which ray a record is of, which its conditions say or the name of its file.
func indexRay(r *optics.Record, conditions string) error {
	way := ""
	for _, m := range [][]string{indexWay.FindStringSubmatch(conditions), indexFileWay.FindStringSubmatch(r.File)} {
		if m == nil {
			continue
		}
		if way != "" && way != m[1] {
			return fmt.Errorf("%w: it is of the ray %s and of %s", ErrOptics, way, m[1])
		}
		way = m[1]
	}
	switch way {
	case "":
	case "o":
		r.Ray = optics.Ordinary
	case "e":
		r.Ray = optics.Extraordinary
	case "alpha", "beta", "gamma":
		r.Ray, r.Axis = optics.OneOfThree, way
	default:
		return fmt.Errorf("%w: a ray called %q", ErrOptics, way)
	}
	return nil
}

// indexFigures reads the first of a record's data, an equation or a table; anything beside
// it but an absorption, such as a second range, is refused.
func indexFigures(r *optics.Record, data string) (err error) {
	kinds, bodies := split(data, indexData)
	form, known := optics.Form(0), len(kinds) > 0
	if known {
		form, known = indexForms[kinds[0]]
	}
	if !known || slices.ContainsFunc(kinds[1:], func(k string) bool { return k != indexAbsorb }) {
		return fmt.Errorf("%w: data of the kinds %q", ErrOptics, kinds)
	}
	r.Form = form
	read := func(s string) figures.Decimal {
		d, fault := figures.Parse(strings.ToUpper(s)) // the power of ten stands after an e
		if fault != nil {
			err = errors.Join(err, fmt.Errorf("%q: %w", s, fault))
		}
		return d
	}
	if form == optics.Table {
		rows := indexRow.FindAllStringSubmatch(bodies[0], -1)
		if len(rows) == 0 || len(rows) != strings.Count(strings.TrimSpace(bodies[0]), "\n") {
			return fmt.Errorf("%w: a table with %d rows read", ErrOptics, len(rows))
		}
		for _, m := range rows {
			r.Rows = append(r.Rows, optics.Row{At: read(m[1]), Index: read(m[2])})
		}
		r.Low, r.High = r.Rows[0].At, r.Rows[len(r.Rows)-1].At
		return err
	}
	ends, numbers := indexRange.FindStringSubmatch(bodies[0]), indexNumbers.FindStringSubmatch(bodies[0])
	if ends == nil || numbers == nil {
		return fmt.Errorf("%w: an equation with no range or no constants", ErrOptics)
	}
	r.Low, r.High = read(ends[1]), read(ends[2])
	for _, c := range strings.Fields(numbers[1]) {
		r.Constants = append(r.Constants, read(c))
	}
	return err
}

// sound refuses a record whose index does not fall steadily from the short end of its range
// to the long one, as that of anything clear does: a pole inside the range breaks it.
func sound(r *optics.Record) error {
	if err := r.Check(); err != nil {
		return err
	}
	const steps = 2000
	low, high := r.Range()
	last := math.Inf(1)
	for i := range steps + 1 {
		at := min(high, low+(high-low)*optics.Nanometres(i)/steps)
		n, _ := r.Index(at)
		if !(n < last && n > 1) {
			return fmt.Errorf("%w: its index is %v at %v nm and %v just before", ErrOptics, n, at, last)
		}
		last = n
	}
	return nil
}

// agree refuses two records of one material and ray that lie too far apart.
func agree(records []optics.Record, within string) error {
	most, faults := figures.Parse(within)
	for i, r := range records {
		for _, s := range records[:i] {
			if r.Material != s.Material || r.Ray != s.Ray || r.Axis != s.Axis {
				continue
			}
			a, one := r.Index(optics.Sodium)
			b, other := s.Index(optics.Sodium)
			if !one || !other || math.Abs(a-b) > most.Float() {
				faults = errors.Join(faults, fmt.Errorf("%w: %s has %.4f and %s %.4f", ErrOptics, r.Key, a, s.Key, b))
			}
		}
	}
	return faults
}
