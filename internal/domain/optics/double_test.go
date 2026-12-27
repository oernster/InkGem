package optics

import (
	"errors"
	"testing"

	"remarkablepro-common/domain/figures"
)

// two is an atlas with a stone of two records and one of two figures told.
func two() Atlas {
	at := func(digits int64) figures.Decimal { return figures.Decimal{Digits: digits, Places: 3} }
	record := func(key string, ray Ray, index int64) Record {
		return Record{Key: key, Material: "spar", Paper: Paper{By: "A. Nobody", Year: 1900}, Form: Table, Ray: ray, Low: at(400), High: at(700),
			Rows: []Row{{At: at(400), Index: at(index + 10)}, {At: at(700), Index: at(index)}}}
	}
	return Atlas{Records: []Record{record("o", Ordinary, 1650), record("e", Extraordinary, 1480)},
		Doubles: []Double{{Key: "spar", Records: []string{"o", "e"}}, {Key: "zircon", Told: []figures.Decimal{at(1927), at(1980)}, From: "a book"}}}
}

// FR-091: a stone of two rays has its two indices from its records or from what is told.
func TestTheTwoIndices(t *testing.T) {
	t.Parallel()
	a := two()
	if err := a.Check(); err != nil {
		t.Fatal(err)
	}
	spar, ok := a.Double("spar")
	if o, e := a.Indices(spar); !ok || !(o > 1.65 && o < 1.66) || !(e > 1.48 && e < 1.49) {
		t.Errorf("spar has %v and %v", o, e)
	}
	zircon, _ := a.Double("zircon")
	if o, e := a.Indices(zircon); o != 1.927 || e != 1.98 {
		t.Errorf("zircon has %v and %v", o, e)
	}
	if _, ok := a.Double("diamond"); ok {
		t.Error("diamond splits light")
	}
}

func TestAStoneThatIsNoneOfTwoRays(t *testing.T) {
	t.Parallel()
	for what, spoil := range map[string]func(*Atlas){
		"no key":            func(a *Atlas) { a.Doubles[0].Key = "" },
		"one key twice":     func(a *Atlas) { a.Doubles[1].Key = "spar" },
		"a record too few":  func(a *Atlas) { a.Doubles[0].Records = a.Doubles[0].Records[:1] },
		"no such record":    func(a *Atlas) { a.Doubles[0].Records[1] = "x" },
		"the rays changed":  func(a *Atlas) { a.Doubles[0].Records = []string{"e", "o"} },
		"no yellow":         func(a *Atlas) { a.Records[1].Rows[0].At.Digits, a.Records[1].Low.Digits = 650, 650 },
		"one figure":        func(a *Atlas) { a.Doubles[1].Told = a.Doubles[1].Told[:1] },
		"nobody's":          func(a *Atlas) { a.Doubles[1].From = "" },
		"both in one":       func(a *Atlas) { a.Doubles[1].Records = []string{"o"} },
		"one index":         func(a *Atlas) { a.Doubles[1].Told[1] = a.Doubles[1].Told[0] },
		"less than nothing": func(a *Atlas) { a.Doubles[1].Told[0].Digits = 900 },
	} {
		a := two()
		spoil(&a)
		if err := a.Check(); !errors.Is(err, ErrRecord) {
			t.Errorf("%s: %v", what, err)
		}
	}
}
