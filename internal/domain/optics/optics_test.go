package optics

import (
	"errors"
	"math"
	"strings"
	"testing"

	"remarkablepro-common/domain/figures"
)

func read(t *testing.T, text string) figures.Decimal {
	t.Helper()
	d, err := figures.Parse(strings.ToUpper(text))
	if err != nil {
		t.Fatalf("%q: %v", text, err)
	}
	return d
}

func equation(t *testing.T, key string, form Form, low, high, constants string) Record {
	t.Helper()
	r := Record{Key: key, Form: form, Low: read(t, low), High: read(t, high)}
	for _, c := range strings.Fields(constants) {
		r.Constants = append(r.Constants, read(t, c))
	}
	return r
}

// diamond is F. Peter's of 1923 and rows are W. L. Bond's of garnet's cousin YAG, 1965.
func diamond(t *testing.T) Record {
	return equation(t, "diamond", SquaredPoles, "0.226", "0.760", "0 0.3306 0.1750 4.3356 0.1060")
}

const rows = "0.40 1.8650 0.45 1.8532 0.50 1.8450 0.60 1.8347 0.70 1.8285 0.80 1.8245"

func table(t *testing.T, of string) Record {
	t.Helper()
	r := Record{Key: "table", Form: Table}
	for f := strings.Fields(of); len(f) > 0; f = f[2:] {
		r.Rows = append(r.Rows, Row{At: read(t, f[0]), Index: read(t, f[1])})
	}
	r.Low, r.High = r.Rows[0].At, r.Rows[len(r.Rows)-1].At
	return r
}

func near(a, b, by float64) bool { return math.Abs(a-b) <= by }

// lastOfFour is half of the fourth place behind the point.
const lastOfFour = 0.00005

// FR-040, FR-041, FR-043: the figures the requirements accept a diamond by.
func TestADiamondIsAsAccepted(t *testing.T) {
	t.Parallel()
	r := diamond(t)
	n, held := r.Index(Sodium)
	if !held || !near(n, 2.4173, lastOfFour) {
		t.Errorf("its index is %v", n)
	}
	if spread, held := r.Spread(); !held || !near(spread, 0.0444, lastOfFour) {
		t.Errorf("its spread is %v", spread)
	}
	if critical, is := Critical(n, Air); !is || !near(float64(critical), 24.44, 0.005) {
		t.Errorf("no light leaves past %v°", critical)
	}
	m := Meet(n, Air, 20)
	if m.Past || !near(float64(m.Angle), 55.77, 0.005) || !near(m.Thrown.Unpolarised, 0.198, 0.0005) {
		t.Errorf("at 20° inside it goes out at %v° with %v thrown back", m.Angle, m.Thrown.Unpolarised)
	}
}

// NFR-ACCURATE-002: every form agrees with a value its own record states beside its
// constants or in its rows. Schott's catalogue states the index of its glasses at the
// yellow line of helium. The third form has no such value and is held to a reckoning by
// another program.
func TestAnIndexIsItsRecords(t *testing.T) {
	t.Parallel()
	const helium Nanometres = 587.5618
	bk7 := equation(t, "N-BK7", Poles, "0.3", "2.5", "0 1.03961212 0.00600069867 0.231792344 0.0200179144 1.01046945 103.560653")
	sf10 := equation(t, "SF10", Poles, "0.38", "2.5", "0 1.61625977 0.0127534559 0.259229334 0.0581983954 1.07762317 116.60768")
	rutile := equation(t, "rutile", Powers, "0.43", "1.53", "5.913 0.2441 0 0.0803 1 0 0 0 1")
	beryl := equation(t, "alexandrite", Powers, "0.25", "2.6", "1.78522 1.21202 2 0.01262 1 0 0 0 0 -0.01681 2")
	for _, c := range []struct {
		of   Record
		at   Nanometres
		want float64
	}{{bk7, helium, 1.5168}, {sf10, helium, 1.72825}, {rutile, Sodium, 2.61291}, {beryl, Sodium, 1.74273}} {
		if got, held := c.of.Index(c.at); !held || !near(got, c.want, 0.000006) {
			t.Errorf("%s at %v nm is %v, want %v", c.of.Key, c.at, got, c.want)
		}
	}
	// At 1 µm the term alexandrite does not use is nought over nought.
	if got, held := beryl.Index(1000); !held || !(got > 1.7 && got < 1.75) {
		t.Errorf("alexandrite at 1 µm is %v", got)
	}
	of := table(t, rows)
	for _, row := range of.Rows {
		if got, held := of.Index(Nanometres(row.At.Shift(toNanometres).Float())); !held || got != row.Index.Float() {
			t.Errorf("the row at %v µm gives %v, want %v", row.At, got, row.Index)
		}
	}
}

// Between two rows a table lies between them; a row left out comes back nearer than a
// straight line would bring it.
func TestATableIsReadBetweenItsRows(t *testing.T) {
	t.Parallel()
	without := table(t, strings.Replace(rows, "0.60 1.8347 ", "", 1))
	got, held := without.Index(600)
	if straight := (1.8450 + 1.8285) / 2; !held || !near(got, 1.8347, 0.0001) || near(straight, 1.8347, 0.001) {
		t.Errorf("the row left out is read as %v", got)
	}
}

// FR-044: just past either end of a record nothing is given, nor is a spread that needs it.
func TestOutsideItsRangeARecordSaysNothing(t *testing.T) {
	t.Parallel()
	for _, r := range []Record{diamond(t), table(t, rows)} {
		low, high := r.Range()
		for _, at := range []Nanometres{low, high} {
			if _, held := r.Index(at); !held {
				t.Errorf("%s has nothing at its end %v nm", r.Key, at)
			}
		}
		for _, at := range []Nanometres{low - 0.001, high + 0.001, 0, Nanometres(math.NaN()), Nanometres(math.Inf(1))} {
			if n, held := r.Index(at); held || n != 0 {
				t.Errorf("%s has %v at %v nm", r.Key, n, at)
			}
		}
	}
	for _, ends := range [][2]string{{"0.44", "0.76"}, {"0.226", "0.68"}} {
		r := diamond(t)
		r.Low, r.High = read(t, ends[0]), read(t, ends[1])
		if spread, held := r.Spread(); held || spread != 0 {
			t.Errorf("from %v a spread of %v is given", ends, spread)
		}
	}
}

// FR-042: straight on the share is ((n − 1)/(n + 1))² each way, along the surface it is
// all and at Brewster's angle the light polarised in the page all goes on.
func TestHowMuchIsThrownBack(t *testing.T) {
	t.Parallel()
	const tiny = 1e-14
	for _, n := range []float64{1.4338, 1.768, 2.4173, 2.909} {
		want := (n - 1) / (n + 1) * (n - 1) / (n + 1)
		for _, m := range []Meeting{Meet(Air, n, Upright), Meet(n, Air, Upright)} {
			if !near(m.Thrown.Unpolarised, want, tiny) || !near(m.Thrown.Across, m.Thrown.InPage, tiny) || m.Angle != 0 {
				t.Errorf("straight on %v throws back %+v, want %v", n, m.Thrown, want)
			}
		}
		for _, way := range [][2]float64{{Air, n}, {n, Air}} {
			at := Meet(way[0], way[1], Brewster(way[0], way[1]))
			if at.Thrown.InPage > tiny || at.Thrown.Across < want {
				t.Errorf("from %v to %v Brewster's angle throws back %+v", way[0], way[1], at.Thrown)
			}
		}
		if along := Meet(Air, n, Flat); along.Past || !near(along.Thrown.Unpolarised, 1, tiny) {
			t.Errorf("along the surface %+v", along)
		}
		// What goes on, sent back, goes out as it came in.
		in := Meet(Air, n, 50)
		if out := Meet(n, Air, in.Angle); !near(float64(out.Angle), 50, 1e-9) || !near(out.Thrown.Across, in.Thrown.Across, 1e-12) {
			t.Errorf("sent back it goes out at %v", out.Angle)
		}
	}
}

// FR-041: past the critical angle all is thrown back; light going in has no such angle.
func TestNoWayOut(t *testing.T) {
	t.Parallel()
	const n = 2.4173
	critical, is := Critical(n, Air)
	if !is || Meet(n, Air, critical-0.001).Past {
		t.Error("light just inside the critical angle does not leave")
	}
	if m := Meet(n, Air, critical+0.001); !m.Past || m.Thrown != shares(1, 1) || m.On != (Shares{}) || m.Angle != 0 {
		t.Errorf("past it %+v", m)
	}
	if angle, is := Critical(Air, n); is || angle != 0 {
		t.Errorf("light going in has a critical angle of %v", angle)
	}
}

// NFR-ACCURATE-003: over every tenth of a degree and every index of a stone the light
// thrown back and the light going on add up to what came, to a part in a million million.
func TestNoPowerIsLostAtASurface(t *testing.T) {
	t.Parallel()
	const part = 1e-12
	for index := 1.3; index < 3.5; index += 0.01 {
		for tenth := range 901 {
			for _, way := range [][2]float64{{Air, index}, {index, Air}} {
				m := Meet(way[0], way[1], Degrees(tenth)/10)
				for _, sum := range []float64{m.Thrown.Across + m.On.Across, m.Thrown.InPage + m.On.InPage, m.Thrown.Unpolarised + m.On.Unpolarised} {
					if !near(sum, 1, part) {
						t.Fatalf("from %v to %v at %v tenths of a degree %v is left", way[0], way[1], tenth, sum)
					}
				}
			}
		}
	}
}

func atlas(t *testing.T) Atlas {
	o, e := table(t, rows), table(t, rows)
	o.Key, o.Ray, e.Key, e.Ray = "o", Ordinary, "e", Extraordinary
	return Atlas{
		Records: []Record{diamond(t), o, e},
		Stones:  []Stone{{Key: "diamond", Records: []string{"diamond"}}, {Key: "ruby", Records: []string{"o", "e"}, Stands: "measured on colourless sapphire"}},
		Told:    []Told{{Of: "Beryl", Spread: read(t, "0.014"), Stones: []string{"emerald"}}},
	}
}

// FR-045 and FR-046: a stone finds its records and whose they are; a spread told of it
// names the stone the book means.
func TestWhoseIndexItIs(t *testing.T) {
	t.Parallel()
	a := atlas(t)
	if err := a.Check(); err != nil {
		t.Fatal(err)
	}
	of, stands := a.Of("ruby")
	if len(of) != 2 || of[0].Ray != Ordinary || stands != "measured on colourless sapphire" || !a.Split("ruby") {
		t.Errorf("ruby stands on %d records, %q", len(of), stands)
	}
	if of, stands := a.Of("diamond"); len(of) != 1 || of[0].Key != "diamond" || stands != "" || a.Split("diamond") {
		t.Errorf("diamond stands on %d records, %q", len(of), stands)
	}
	if of, _ := a.Of("emerald"); of != nil || a.Record("emerald") != nil {
		t.Error("emerald has a record")
	}
	if told, is := a.ToldOf("emerald"); !is || told.Of != "Beryl" || told.Spread.String() != "0.014" {
		t.Errorf("of emerald is told %+v", told)
	}
	if _, is := a.ToldOf("ruby"); is {
		t.Error("a book tells of ruby")
	}
}

// A record that cannot be one is refused, as is an atlas that does not hold together.
func TestWhatCannotBeIsRefused(t *testing.T) {
	t.Parallel()
	for what, spoil := range map[string]func(*Atlas){
		"a constant too few":     func(a *Atlas) { a.Records[0].Constants = a.Records[0].Constants[:4] },
		"no constants":           func(a *Atlas) { a.Records[0].Constants = nil },
		"constants of no pair":   func(a *Atlas) { a.Records[0].Constants = a.Records[0].Constants[:1] },
		"too few for its form":   func(a *Atlas) { a.Records[0].Form = Powers },
		"too many constants":     func(a *Atlas) { a.Records[0].Constants = make([]figures.Decimal, mostConstants+2) },
		"an equation with rows":  func(a *Atlas) { a.Records[0].Rows = a.Records[1].Rows },
		"an unknown form":        func(a *Atlas) { a.Records[0].Form = Forms },
		"an unknown ray":         func(a *Atlas) { a.Records[0].Ray = -1 },
		"an axis of one index":   func(a *Atlas) { a.Records[0].Axis = "alpha" },
		"a range turned round":   func(a *Atlas) { a.Records[0].Low = a.Records[0].High },
		"an index below 1":       func(a *Atlas) { a.Records[0].Constants[3].Digits = -a.Records[0].Constants[3].Digits },
		"a pole at an end":       func(a *Atlas) { a.Records[0].Constants[2] = a.Records[0].Low },
		"a table past its range": func(a *Atlas) { a.Records[1].High.Digits++ },
		"a table with constants": func(a *Atlas) { a.Records[1].Constants = a.Records[0].Constants },
		"rows out of order":      func(a *Atlas) { a.Records[1].Rows[2].At = a.Records[1].Rows[1].At },
		"a row of 1":             func(a *Atlas) { a.Records[1].Rows[2].Index = figures.Decimal{Digits: 1} },
		"a table of one row":     func(a *Atlas) { a.Records[1].Rows = a.Records[1].Rows[:1] },
		"two of one key":         func(a *Atlas) { a.Records[1].Key = "diamond" },
		"a record of no key":     func(a *Atlas) { a.Records[1].Key = "" },
		"a stone twice":          func(a *Atlas) { a.Stones[1].Key = "diamond" },
		"a stone of no key":      func(a *Atlas) { a.Stones[1].Key = "" },
		"a stone of no record":   func(a *Atlas) { a.Stones[1].Records = nil },
		"a record not there":     func(a *Atlas) { a.Stones[1].Records = []string{"x"} },
		"a spread of nothing":    func(a *Atlas) { a.Told[0].Spread.Digits = 0 },
		"told of no stone":       func(a *Atlas) { a.Told[0].Stones = nil },
		"told of one measured":   func(a *Atlas) { a.Told[0].Stones = []string{"ruby"} },
	} {
		a := atlas(t)
		spoil(&a)
		if err := a.Check(); !errors.Is(err, ErrRecord) {
			t.Errorf("%s is taken: %v", what, err)
		}
	}
}
