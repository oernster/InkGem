package sources

import (
	"errors"
	"io/fs"
	"strings"
	"testing"

	"remarkablepro-common/domain/figures"
	"remarkablepro-common/infrastructure/pinned"

	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/optics"
)

// Files as the database writes them, with figures of nobody's.
const (
	equation = `# waived via CC0 1.0

REFERENCES: |
    1) A. First and B. Second.
    <a href="https://example.com/1"><i>Appl. Opt.</i> <b>1</b>, 2 (1963)</a>
COMMENTS: |
    Ordinary ray (o). Room temperature.
CONDITIONS:
    direction: o
DATA:
  - type: formula 2
    wavelength_range: 0.3 2.5
    coefficients: 0 1.04 6.0e-3 0.23 0.02 1.01 103.5
  - type: tabulated k
    data: |
        0.300 2.8607E-06
        0.400 1.0E-08
PROPERTIES:
    nd: 1.5
`
	rows = `REFERENCES: |
    C. Third. Another paper, 1965.
CONDITIONS:
    temperature: 293
DATA:
  - type: tabulated n
    data: |
        0.40 1.8650
        0.50 1.8450
        0.70 1.8285
`
	bookText = `   _Refractive Indices of Gem-Stones_

  Opal                       1·454
  Beryl               1·578         1·585

   TABLE

       IV. COLOUR-DISPERSION OF GEM-STONES    303

                               TABLE IV

                 _Colour-Dispersion of Gem-Stones_[9]

  Beryl               ·014
  Garnet (Almandine)  ·024


                                TABLE V

              _Character of the Refraction of Gem-Stones_

                       (_c_) UNIAXIAL, NEGATIVE

      Beryl          ·007

  Each edge
is seen twice. It turns dark.
`
)

// asked is a made-up archive with what is written of it.
type asked struct {
	in     WrittenOptics
	files  map[string]string
	book   string
	stones *gems.Atlas
}

// twoIndices are the stones with one of them, whose article gives an index for each ray.
func twoIndices(ordinary, extraordinary string) *gems.Atlas {
	s := gems.Stone{ID: "painite", Article: "Painite"}
	for i, text := range []string{ordinary, extraordinary} {
		d, _ := figures.Parse(text)
		s.Figures[gems.Index].Ranges = append(s.Figures[gems.Index].Ranges, gems.Range{Low: d, High: d, Ray: gems.Ordinary + gems.Ray(i)})
	}
	return gems.New([]gems.Stone{s})
}

func asking() asked {
	a := asked{files: map[string]string{"in/a-o.yml": equation, "in/t.yml": strings.ReplaceAll(rows, "\n", "\r\n")}, book: bookText, stones: twoIndices("1.8159", "1.7875")}
	a.in = WrittenOptics{Folder: "in/", Agree: "0.003", Book: pinned.Source{Name: "book"},
		Records: []WrittenIndex{
			{Key: "a", File: "a-o.yml", Material: "glass", Note: "a note", By: "A. First and B. Second", Year: 1963},
			{Key: "t", File: "t.yml", Material: "garnet", By: "C. Third and others", Year: 1965}},
		Stones:  []optics.Stone{{Key: "ruby", Records: []string{"a", "t"}, Stands: "measured on glass"}},
		Doubles: []WrittenDouble{{Key: "beryl", Smith: "Beryl"}, {Key: "painite", Gem: "painite"}},
		Quoted:  optics.Quoted{Edges: "Each edge is seen twice.", Turned: "It turns dark."},
	}
	a.in.Told = append(a.in.Told, struct {
		Of     string
		Stones []string
	}{"Beryl", []string{"emerald"}})
	a.in.Left = append(a.in.Left, struct{ File, Why string }{"x.yml", "it is another's"})
	return a
}

func (a asked) made() (optics.Atlas, error) {
	for i, r := range a.in.Records {
		if r.Sum == "" {
			a.in.Records[i].Sum = pinned.Sum([]byte(a.files["in/"+r.File]))
		}
	}
	if a.in.Book.Sum == "" {
		a.in.Book.Sum = pinned.Sum([]byte(a.book))
	}
	return Optics(a.in, func(path string) ([]byte, error) {
		if text, is := a.files[path]; is {
			return []byte(text), nil
		}
		return nil, fs.ErrNotExist
	}, []byte(a.book), a.stones)
}

// FR-040 to FR-045: a record is read with its figures digit for digit, its range, ray,
// temperature and paper; a spread has the digits the book gives it.
func TestARecordIsReadAsWritten(t *testing.T) {
	t.Parallel()
	all, err := asking().made()
	if err != nil {
		t.Fatal(err)
	}
	a, of := all.Record("a"), all.Record("t")
	if a.Ray != optics.Ordinary || a.Form != optics.Poles || a.Temperature != "room temperature" || a.Note != "a note" ||
		a.Paper != (optics.Paper{By: "A. First and B. Second", Year: 1963, Address: "https://example.com/1"}) {
		t.Errorf("read as %+v", a)
	}
	var said []string
	for _, c := range append(a.Constants, a.Low, a.High) {
		said = append(said, c.String())
	}
	if got := strings.Join(said, " "); got != "0 1.04 0.0060 0.23 0.02 1.01 103.5 0.3 2.5" {
		t.Errorf("its figures are %s", got)
	}
	if of.Form != optics.Table || of.Ray != optics.Only || of.Temperature != "293 K" || of.Paper.Address != "" || len(of.Rows) != 3 ||
		of.Rows[1].Index.String() != "1.8450" || of.Low.String() != "0.40" || of.High.String() != "0.70" {
		t.Errorf("the table is read as %+v", of)
	}
	if told, is := all.ToldOf("emerald"); !is || told.Spread.String() != "0.014" {
		t.Errorf("of emerald is told %+v", told)
	}
	if _, stands := all.Of("ruby"); stands != "measured on glass" {
		t.Errorf("ruby is %q", stands)
	}
	for i, want := range []string{"1.585 and 1.578 of G. F. Herbert Smith, 1919, public domain", "1.8159 and 1.7875 of Wikipedia, Painite, CC BY-SA 4.0"} {
		if d := all.Doubles[i]; d.Told[0].String()+" and "+d.Told[1].String()+" of "+d.From != want {
			t.Errorf("%s has %v of %s", d.Key, d.Told, d.From)
		}
	}
}

// The three rays of a stone are told by the names the database gives them.
func TestTheRayIsRead(t *testing.T) {
	t.Parallel()
	for way, want := range map[string]optics.Ray{"e": optics.Extraordinary, "gamma": optics.OneOfThree} {
		a := asking()
		a.files["in/b-"+way+".yml"] = strings.Replace(equation, "direction: o", "direction: "+way, 1)
		a.in.Records[0].File = "b-" + way + ".yml"
		all, err := a.made()
		if err != nil {
			t.Fatal(err)
		}
		if r := all.Record("a"); r.Ray != want || (r.Axis == way) != (want == optics.OneOfThree) {
			t.Errorf("%s is read as %v along %q", way, r.Ray, r.Axis)
		}
	}
}

// Whatever is wrong with a file, with the book or with what is written by hand stops the
// making of the data.
func TestAFaultStopsTheMaking(t *testing.T) {
	t.Parallel()
	file := func(from, to string) func(*asked) {
		return func(a *asked) { a.files["in/a-o.yml"] = strings.Replace(equation, from, to, 1) }
	}
	table := func(from, to string) func(*asked) {
		return func(a *asked) { a.files["in/t.yml"] = strings.Replace(rows, from, to, 1) }
	}
	for what, spoil := range map[string]func(*asked){
		"another version":        func(a *asked) { a.in.Records[0].Sum = pinned.Sum(nil) },
		"another book":           func(a *asked) { a.in.Book.Sum = pinned.Sum(nil) },
		"a file not there":       func(a *asked) { a.in.Records[0].File = "z.yml" },
		"another author":         file("B. Second", "D. Fourth"),
		"another year":           file("(1963)", "(1964)"),
		"another ray":            file("direction: o", "direction: e"),
		"an unknown ray":         table("temperature: 293", "direction: x"),
		"a gas":                  file("formula 2", "formula 6"),
		"no data":                file("DATA", "NOTES"),
		"two ranges":             file("tabulated k", "formula 2"),
		"no range":               file("wavelength_range", "range"),
		"no constants":           file("coefficients", "constants"),
		"a constant of letters":  file("1.04", "1.O4"),
		"a constant left out":    file("1.04 ", ""),
		"a pole in its range":    file("103.5", "0.25"),
		"a figure changed":       file("1.04", "-1.04"),
		"a table that absorbs":   table("tabulated n", "tabulated nk"),
		"a table of nothing":     table("        0.40 1.8650\n        0.50 1.8450\n        0.70 1.8285\n", ""),
		"a row of three":         table("0.50 1.8450", "0.50 1.8450 0.1"),
		"a row of letters":       table("0.50 1.8450", "0.50 x"),
		"a row that rises":       table("1.8450", "1.8750"),
		"rows out of order":      table("0.50 ", "0.30 "),
		"used and left out":      func(a *asked) { a.in.Left[0].File = "t.yml" },
		"left out for no reason": func(a *asked) { a.in.Left[0].Why = "" },
		"no table in the book":   func(a *asked) { a.book = strings.Replace(bookText, "_Colour-Dispersion", "_Hardness", 1) },
		"a stone twice in it":    func(a *asked) { a.book = strings.Replace(bookText, "Garnet (Almandine)", "Beryl             ", 1) },
		"a spread not in it":     func(a *asked) { a.in.Told[0].Of = "Topaz" },
		"a stone of no record":   func(a *asked) { a.in.Stones[0].Records = []string{"q"} },
		"records too far apart": func(a *asked) {
			a.in.Records[1].Material = "glass"
			a.files["in/t-o.yml"] = a.files["in/t.yml"]
			a.in.Records[1].File = "t-o.yml"
		},
		"two rays of a stone the book has not": func(a *asked) { a.in.Doubles[0].Smith = "Topaz" },
		"two rays with one index in the book":  func(a *asked) { a.book = strings.Replace(bookText, "         1·585", "", 1) },
		"two rays of no stone":                 func(a *asked) { a.in.Doubles[1].Gem = "none" },
		"two rays with one index":              func(a *asked) { a.stones.Stones[0].Figures[gems.Index].Ranges = nil },
		"a sentence not in the book":           func(a *asked) { a.in.Quoted.Turned = "It stays dark." },
		"no word of how far that":              func(a *asked) { a.in.Agree = "" },
	} {
		a := asking()
		spoil(&a)
		if _, err := a.made(); err == nil {
			t.Errorf("%s: the data is made", what)
		} else {
			t.Logf("%s: %v", what, err)
		}
	}
	a := asking()
	a.in.Records[0].Sum = pinned.Sum(nil)
	if _, err := a.made(); !errors.Is(err, pinned.ErrChanged) {
		t.Errorf("another version is refused with %v", err)
	}
}
