package packed

import (
	_ "embed" // what the indices are checked against
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"

	"remarkablepro-common/domain/figures"

	"inkgem/internal/domain/cut"
	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/optics"
)

// checks holds indices from outside this code: Worked are each equation's at the lines D, B
// and G by another program (0 where its record does not reach) and Tables are the rows
// between 400 and 700 nm that a maker of windows publishes of the same materials, in
// micrometres.
//
//go:embed testdata/optics-checks.json
var checks []byte

func builtIn(t *testing.T) optics.Atlas {
	t.Helper()
	all, err := Optics()
	if err != nil {
		t.Fatal(err)
	}
	return all
}

func index(t *testing.T, all *optics.Atlas, key string, at optics.Nanometres) float64 {
	t.Helper()
	r := all.Record(key)
	if r == nil {
		t.Fatalf("no record %s", key)
	}
	n, _ := r.Index(at)
	return n
}

// NFR-ACCURATE-002: every equation gives what another program made of it, every row of a
// table comes back as written and the published tables of the same materials agree.
func TestEveryIndexIsRight(t *testing.T) {
	t.Parallel()
	var in struct {
		Worked []struct {
			Key     string
			D, B, G float64
		}
		Tables []struct {
			Key, File string
			Rows      [][2]string
		}
	}
	if err := json.Unmarshal(checks, &in); err != nil {
		t.Fatal(err)
	}
	all := builtIn(t)
	tables := 0
	for _, r := range all.Records {
		if r.Form == optics.Table {
			tables++
		}
		for _, row := range r.Rows {
			if n, held := r.Index(optics.Nanometres(row.At.Shift(3).Float())); !held || n != row.Index.Float() {
				t.Errorf("%s at %v µm is %v, written %v", r.Key, row.At, n, row.Index)
			}
		}
	}
	if len(in.Worked)+tables != len(all.Records) {
		t.Errorf("%d equations and %d tables are checked of %d records", len(in.Worked), tables, len(all.Records))
	}
	const lastOfFive = 0.000005001
	for _, w := range in.Worked {
		for at, want := range map[optics.Nanometres]float64{optics.Sodium: w.D, optics.LineB: w.B, optics.LineG: w.G} {
			if n := index(t, &all, w.Key, at); math.Abs(n-want) > lastOfFive {
				t.Errorf("%s at %v nm is %.6f, want %.5f", w.Key, at, n, want)
			}
		}
	}
	for _, table := range in.Tables {
		most := 0.0
		for _, row := range table.Rows {
			at, err := figures.Parse(row[0])
			n, fault := figures.Parse(row[1])
			if err := errors.Join(err, fault); err != nil {
				t.Fatal(err)
			}
			most = max(most, math.Abs(index(t, &all, table.Key, optics.Nanometres(at.Shift(3).Float()))-n.Float()))
		}
		t.Logf("%s lies %.5f from %s at most, over %d rows", table.Key, most, table.File, len(table.Rows))
		const apart = 0.0011
		if most > apart {
			t.Errorf("%s lies %.5f from %s", table.Key, most, table.File)
		}
	}
}

// FR-040 and FR-043: a diamond's index and spread.
func TestTheDiamondBuiltIn(t *testing.T) {
	t.Parallel()
	all := builtIn(t)
	of, _ := all.Of("diamond")
	n, _ := of[0].Index(optics.Sodium)
	spread, held := of[0].Spread()
	if got := figures.Near(n, 5).String(); got != "2.4173" || !held || figures.Near(spread, 3).String() != "0.0444" {
		t.Errorf("its index is %s and its spread %v", got, spread)
	}
}

// FR-044: each record is asked for a wavelength just past each of its ends.
func TestNoRecordIsExtended(t *testing.T) {
	t.Parallel()
	all := builtIn(t)
	for i := range all.Records {
		r := &all.Records[i]
		low, high := r.Range()
		for at, want := range map[optics.Nanometres]bool{low: true, high: true, low - 0.01: false, high + 0.01: false} {
			if n, held := r.Index(at); held != want || (n > 1) != want {
				t.Errorf("%s has %v at %v nm, %v", r.Key, n, at, held)
			}
		}
	}
}

// FR-045: every record names its material and its paper; a coloured stone says on whose
// record it stands and no stone both has a record and is told of by the book.
func TestWhoseIndexEachIs(t *testing.T) {
	t.Parallel()
	all := builtIn(t)
	for _, r := range all.Records {
		if r.Material == "" || r.Paper.By == "" || r.Paper.Year == 0 || r.File == "" {
			t.Errorf("%s does not say whose it is", r.Key)
		}
	}
	for stone, want := range map[string]string{
		"ruby": "measured on colourless sapphire", "sapphire-blue": "measured on colourless sapphire", "amethyst": "measured on quartz",
		"chrysoberyl": "measured on alexandrite", "alexandrite": "", "diamond": "",
	} {
		if of, stands := all.Of(stone); len(of) == 0 || stands != want {
			t.Errorf("%s stands on %d records, %q", stone, len(of), stands)
		}
	}
	for stone, want := range map[string][2]string{"emerald": {"Beryl", "0.014"}, "peridot": {"Peridot", "0.020"}, "grossular": {"Garnet (Hessonite)", "0.028"}} {
		if told, is := all.ToldOf(stone); !is || told.Of != want[0] || told.Spread.String() != want[1] {
			t.Errorf("of %s is told %+v", stone, told)
		}
	}
	for stone, want := range map[string]bool{"ruby": true, "quartz": true, "diamond": false, "spinel": false} {
		if all.Split(stone) != want {
			t.Errorf("%s has one index of two: %v", stone, !want)
		}
	}
}

// NFR-ACCURATE-003 and FR-051 over every index held, at both ends of the colours and at
// sodium's: no light is lost at a surface nor in a cut stone.
func TestNoLightIsLostInAnyStone(t *testing.T) {
	t.Parallel()
	const part = 1e-12
	all := builtIn(t)
	for i := range all.Records {
		r := &all.Records[i]
		for _, at := range []optics.Nanometres{optics.LineB, optics.Sodium, optics.LineG} {
			n, held := r.Index(at)
			if !held {
				continue
			}
			for tenth := range 901 {
				for _, way := range [][2]float64{{optics.Air, n}, {n, optics.Air}} {
					m := optics.Meet(way[0], way[1], optics.Degrees(tenth)/10)
					if sum := m.Thrown.Unpolarised + m.On.Unpolarised; math.Abs(sum-1) > part {
						t.Fatalf("%s at %v tenths of a degree keeps %v", r.Key, tenth, sum)
					}
				}
			}
			if a := cut.Usual().Account(n); math.Abs(a.Whole()-1) > part {
				t.Errorf("cut, %s keeps %v", r.Key, a.Whole())
			}
		}
	}
}

// FR-091: nineteen stones split a ray in two. Where the indices are an article's, both lie in
// the range that the atlas of gemstones has from the same article.
func TestTheStonesOfTwoRays(t *testing.T) {
	t.Parallel()
	all := builtIn(t)
	if len(all.Doubles) != 19 {
		t.Errorf("%d stones of two rays, not 19", len(all.Doubles))
	}
	from, err := Sources()
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, d := range all.Doubles {
		s := from.Stones.Stone(d.Key)
		if s == nil {
			t.Errorf("there is no stone %s", d.Key)
			continue
		}
		if !strings.Contains(d.From, "Wikipedia") {
			continue
		}
		in, known := s.Figures[gems.Index].Span()
		if !known {
			t.Errorf("no index of %s is held", d.Key)
			continue
		}
		checked++
		for _, n := range d.Told {
			if n.Float() < in.Low.Float()-1e-9 || n.Float() > in.High.Float()+1e-9 {
				t.Errorf("%s: %v lies outside %v", d.Key, n, in)
			}
		}
	}
	if checked != 6 {
		t.Errorf("%d checked against their article, not 6", checked)
	}
}

// What is written is read back whole; a file cut short, one of nothing and one with more of
// anything than an atlas has are refused.
func TestPackingOptics(t *testing.T) {
	t.Parallel()
	raw, err := EncodeOptics(builtIn(t))
	if err != nil || string(raw) != string(opticsBuiltIn) {
		t.Errorf("written again the file is another: %v", err)
	}
	if again, err := ReadOptics(raw); err != nil || !reflect.DeepEqual(again, builtIn(t)) {
		t.Errorf("read back it is another: %v", err)
	}
	for _, bad := range []string{"", "{}", string(raw[:len(raw)/2]), strings.Repeat(" ", mostIndexBytes+1)} {
		if all, err := ReadOptics([]byte(bad)); !errors.Is(err, ErrOptics) || all.Records != nil {
			t.Errorf("%d bytes are taken: %v", len(bad), err)
		}
	}
	for what, spoil := range map[string]func(*optics.Atlas){
		"records":            func(a *optics.Atlas) { a.Records = make([]optics.Record, mostIndices+1) },
		"stones":             func(a *optics.Atlas) { a.Stones = make([]optics.Stone, mostIndexed) },
		"rows":               func(a *optics.Atlas) { a.Records[0].Rows = make([]optics.Row, mostIndexRows+1) },
		"constants":          func(a *optics.Atlas) { a.Records[0].Constants = make([]figures.Decimal, mostNames+1) },
		"places":             func(a *optics.Atlas) { a.Records[0].Constants[1].Places = 1 << 30 },
		"noughts":            func(a *optics.Atlas) { a.Records[0].Low.Places = -1 << 30 },
		"a stone's":          func(a *optics.Atlas) { a.Stones[0].Records = make([]string, mostNames+1) },
		"stones told of":     func(a *optics.Atlas) { a.Told[0].Stones = make([]string, mostNames+1) },
		"places told":        func(a *optics.Atlas) { a.Told[0].Spread.Places = -1 },
		"stones of two rays": func(a *optics.Atlas) { a.Doubles = make([]optics.Double, mostNames+1) },
		"figures of one":     func(a *optics.Atlas) { a.Doubles[0].Told = make([]figures.Decimal, mostNames+1) },
		"places of one":      func(a *optics.Atlas) { a.Doubles[len(a.Doubles)-1].Told[0].Places = 1 << 30 },
		"an index below 1":   func(a *optics.Atlas) { a.Records[0].Constants[3].Digits *= -1 },
	} {
		all := builtIn(t)
		spoil(&all)
		if _, err := EncodeOptics(all); !errors.Is(err, ErrOptics) {
			t.Errorf("too many or too few %s are taken: %v", what, err)
		}
	}
	endless := builtIn(t)
	endless.Records = append(endless.Records, optics.Record{})
	if _, err := EncodeOptics(endless); !errors.Is(err, optics.ErrRecord) {
		t.Errorf("an empty record is taken: %v", err)
	}
}
