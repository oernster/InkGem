package spectra

import (
	"errors"
	"math/rand/v2"
	"slices"
	"testing"

	"remarkablepro-common/domain/hues"
	"remarkablepro-common/domain/passage"
)

func same[T comparable](t *testing.T, what string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s: %v, not %v", what, got, want)
	}
}

// FR-080: the colours follow each other with no gap and no overlap, cut off where the light
// that is shown ends.
func TestTheColoursOfTheLight(t *testing.T) {
	t.Parallel()
	shown := Within(Violet, Red)
	same(t, "how many", len(shown), len(Parts))
	same(t, "the first", shown[0], Part{"violet", hues.Purple, Violet, 430})
	same(t, "the last", shown[len(shown)-1], Part{"red", hues.Red, 620, Red})
	for i, p := range shown[1:] {
		same(t, p.Name+" begins", p.From, shown[i].To)
	}
	same(t, "a part of one", len(Within(531, 540)), 1)
	for nm, name := range map[int]string{379: "", 430: "blue", 429: "violet", 531: "green", 749: "red", 750: ""} {
		same(t, "a colour", PartOf(nm), name)
	}
}

func TestABandInWords(t *testing.T) {
	t.Parallel()
	same(t, "as the paper has it", Band{From: 600, To: 570}.String(), "600-570")
	same(t, "in a sentence", Band{From: 600, To: 570}.Words(), "600 to 570")
	same(t, "its middle alone", Band{From: 680, To: 680}.Words(), "680")
	same(t, "a table", GreenStones.String(), "green")
}

func row() Row {
	return Row{Stone: "ruby", Paper: "Corundum", Page: 7, UpTo: 700, Below: 440, Bands: []Band{{From: 680, To: 680}, {From: 600, To: 570}}}
}

// FR-080: a row whose light and bands do not go from red to violet is refused.
func TestARowThatCannotBe(t *testing.T) {
	t.Parallel()
	good := row()
	same(t, "a good one", good.Check(), nil)
	same(t, "its key", good.Key(), "ruby/7.0")
	same(t, "its violet end", good.Lowest(), 440)
	good.Below = 0
	same(t, "of one that says none", good.Lowest(), 570)
	good.Bands = nil
	same(t, "nor a band", good.Lowest(), 700)
	for name, plant := range map[string]func(*Row){
		"no stone":                  func(r *Row) { r.Stone = "" },
		"no name in the paper":      func(r *Row) { r.Paper = "" },
		"no page":                   func(r *Row) { r.Page = 0 },
		"no table":                  func(r *Row) { r.Colour = Colours },
		"past red":                  func(r *Row) { r.UpTo = Red + 1 },
		"before violet":             func(r *Row) { r.Below = Violet - 1 },
		"no light at all":           func(r *Row) { r.Below = r.UpTo },
		"a band the wrong way":      func(r *Row) { r.Bands[1] = Band{From: 570, To: 600} },
		"bands in the wrong order":  func(r *Row) { slices.Reverse(r.Bands) },
		"a band where no light was": func(r *Row) { r.Bands[1].To = 430 },
	} {
		bad := row()
		plant(&bad)
		if err := bad.Check(); !errors.Is(err, ErrSpectra) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// FR-096: a curve is as high as it was measured and lies on a straight line between two
// places; nothing is said of what was not measured.
func TestTheHeightOfACurve(t *testing.T) {
	t.Parallel()
	c := Curve{At: []int{10, 20, 30}, Up: []int{0, 100, 50}}
	for at, up := range map[int]int{10: 0, 13: 30, 20: 100, 23: 85, 30: 50} {
		got, held := c.Height(at)
		same(t, "it is held", held, true)
		same(t, "its height", got, up)
	}
	for _, at := range []int{9, 31} {
		_, held := c.Height(at)
		same(t, "it is not held", held, false)
	}
	same(t, "a part", slices.Equal(c.Between(15, 25), []Point{{15, 50}, {20, 100}, {25, 75}}), true)
	same(t, "a part past the end", slices.Equal(c.Between(5, 35), []Point{{10, 0}, {20, 100}, {30, 50}}), true)
	same(t, "no part", len(c.Between(40, 50)), 0)
	same(t, "its top", Highest(c.Between(10, 30)), Point{20, 100})
	same(t, "its foot", Lowest(c.Between(10, 30)), Point{10, 0})
	for _, bad := range []Curve{{}, {At: []int{1, 2}, Up: []int{1}}, {At: []int{1, 1}, Up: []int{1, 2}}} {
		if err := bad.Check(); !errors.Is(err, ErrSpectra) {
			t.Errorf("%v: %v", bad, err)
		}
	}
}

// FR-095: a curve with fewer places is nowhere further from what was measured than it was
// allowed to be; no peak that is named is lost, however little it stands out.
func TestAThinnedCurveLosesNoPeak(t *testing.T) {
	t.Parallel()
	const places, within = 600, 40
	from := rand.New(rand.NewPCG(1, 2))
	var c Curve
	up := 0
	for i := range places {
		up += from.IntN(61) - 30
		c.At, c.Up = append(c.At, i*3), append(c.Up, up)
	}
	small := []int{c.At[100], c.At[101], c.At[333]}
	thin := c.Thinned(within, append(small, -1)...)
	if len(thin.At) >= places/2 {
		t.Errorf("%d places of %d are left", len(thin.At), places)
	}
	for i, at := range c.At {
		got, held := thin.Height(at)
		if off := max(got-c.Up[i], c.Up[i]-got); !held || off > within {
			t.Errorf("at %d it is %d off", at, off)
		}
	}
	for _, at := range small {
		if !slices.Contains(thin.At, at) {
			t.Errorf("the peak at %d is lost", at)
		}
	}
}

func record() Raman {
	return Raman{Stone: "quartz", Key: "ROD 1", Archive: "a", Address: "b", By: []string{"c"},
		Peaks: []Peak{{At: 4644, Share: 1000}, {At: 2050, Share: 300}}, Line: Curve{At: []int{1000, 2050, 4644}, Up: []int{0, 3, Whole}}}
}

// FR-095: a record with no name, no curve or a peak that is not on its curve is refused.
func TestARecordThatCannotBe(t *testing.T) {
	t.Parallel()
	good := record()
	same(t, "a good one", good.Check(), nil)
	for name, plant := range map[string]func(*Raman){
		"no key":                func(r *Raman) { r.Key = "" },
		"nobody measured it":    func(r *Raman) { r.By = nil },
		"no peak":               func(r *Raman) { r.Peaks = nil },
		"no curve":              func(r *Raman) { r.Line = Curve{} },
		"a peak off its curve":  func(r *Raman) { r.Peaks[0].At++ },
		"the weakest one first": func(r *Raman) { slices.Reverse(r.Peaks) },
	} {
		bad := record()
		plant(&bad)
		if err := bad.Check(); !errors.Is(err, ErrSpectra) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// FR-099: a record whose strongest peak no other of its mineral has is left out; where two
// agree against it, so is what else its instrument measured. One alone is kept.
func TestARecordThatDisagrees(t *testing.T) {
	t.Parallel()
	at := func(key, stone, device string, peaks ...int) Tried {
		out := Tried{Key: key, Stone: stone, Device: device}
		for _, p := range peaks {
			out.Peaks = append(out.Peaks, Peak{At: p})
		}
		return out
	}
	good := []Tried{at("a", "quartz", "one", 4644, 1280), at("b", "quartz", "two", 4600), at("c", "topaz", "bad", 9000)}
	same(t, "of those that agree", len(Disagreeing(good)), 0)
	out := Disagreeing(append(good, at("d", "quartz", "bad", 7000)))
	same(t, "of the planted one", out["d"], "no other record of the mineral has a peak where its strongest is")
	same(t, "of its instrument", out["c"], "its instrument disagrees with the others on another mineral")
	same(t, "and no more", len(out), 2)
	out = Disagreeing([]Tried{at("a", "ruby", "one", 4000), at("b", "ruby", "two", 7000), at("c", "topaz", "one", 9000)})
	same(t, "two that disagree are both out", out["a"] != "" && out["b"] != "", true)
	same(t, "with no instrument found at fault", out["c"], "")
}

func sample() Reflected {
	return Reflected{Stone: "malachite", Sample: "Malachite HS254.3B", Record: "2", Device: "Beckman", Points: 3, Beyond: 2,
		Line: Curve{At: []int{4000, 5300, 7200, 25000}, Up: []int{0, 20000, 9000, All}}}
}

// FR-096: a sample that was not measured in all the light we see or that sends back more than
// all of it is refused.
func TestASampleThatCannotBe(t *testing.T) {
	t.Parallel()
	good := sample()
	same(t, "a good one", good.Check(), nil)
	for name, plant := range map[string]func(*Reflected){
		"no instrument":      func(r *Reflected) { r.Device = "" },
		"no curve":           func(r *Reflected) { r.Line.Up = nil },
		"no violet":          func(r *Reflected) { r.Line.At[0]++ },
		"nothing past red":   func(r *Reflected) { r.Line = Curve{At: []int{4000, 7200}, Up: []int{1, 2}} },
		"more than there is": func(r *Reflected) { r.Line.Up[3]++ },
		"less than nothing":  func(r *Reflected) { r.Line.Up[0]-- },
	} {
		bad := sample()
		plant(&bad)
		if err := bad.Check(); !errors.Is(err, ErrSpectra) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func atlas() Atlas {
	pink := row()
	pink.Page, pink.Bands = 9, append(pink.Bands, Band{From: 560, To: 560})
	pink.Element = "chromium"
	return Atlas{Rows: []Row{row(), pink}, Records: []Raman{record()}, Reflected: []Reflected{sample()},
		Why:      []Why{{Stone: "ruby", Passages: []passage.Passage{{Article: "Ruby", Sentences: []string{"It is chromium."}}}}},
		Elements: []Element{{Name: "chromium", Stones: []string{"ruby"}}, {Name: "iron"}}}
}

// FR-080, FR-095, FR-096, FR-098, FR-100: what is held of a stone is found by its key and what
// is not held is nothing.
func TestWhatIsHeldOfAStone(t *testing.T) {
	t.Parallel()
	a := atlas()
	same(t, "it is one", a.Check(), nil)
	rows := a.RowsOf("ruby")
	same(t, "the row with the most bands first", rows[0].Page, 9)
	same(t, "a row", a.Row(rows[1].Key()).Page, 7)
	same(t, "records", len(a.RecordsOf("quartz")), 1)
	same(t, "a record", a.Record("ROD 1").Stone, "quartz")
	same(t, "a sample", a.ReflectedBy("malachite").Record, "2")
	same(t, "a cause", a.WhyOf("ruby").Stone, "ruby")
	same(t, "an element", a.ElementsOf("ruby")[0].Name, "chromium")
	same(t, "the stones", slices.Equal(a.Stones(), []string{"malachite", "quartz", "ruby"}), true)
	same(t, "nothing of another", len(a.RowsOf("jet"))+len(a.RecordsOf("jet"))+len(a.ElementsOf("jet")), 0)
	same(t, "nor under its key", a.Row("jet") == nil && a.Record("jet") == nil && a.ReflectedBy("jet") == nil && a.WhyOf("jet") == nil, true)
}

// FR-098: an atlas with two things of one key, a bad one or an element that no sentence names
// is refused.
func TestAnAtlasThatCannotBe(t *testing.T) {
	t.Parallel()
	for name, plant := range map[string]func(*Atlas){
		"a bad row":                 func(a *Atlas) { a.Rows[0].UpTo = 0 },
		"a row twice":               func(a *Atlas) { a.Rows[1].Page = 7 },
		"a bad record":              func(a *Atlas) { a.Records[0].By = nil },
		"a record twice":            func(a *Atlas) { a.Records = append(a.Records, a.Records[0]) },
		"a bad sample":              func(a *Atlas) { a.Reflected[0].Line = Curve{} },
		"two samples of a stone":    func(a *Atlas) { a.Reflected = append(a.Reflected, a.Reflected[0]) },
		"a cause without a word":    func(a *Atlas) { a.Why[0].Passages[0].Sentences = nil },
		"a cause twice":             func(a *Atlas) { a.Why = append(a.Why, a.Why[0]) },
		"a stone twice for one":     func(a *Atlas) { a.Elements[0].Stones = []string{"ruby", "ruby"} },
		"an element nothing says":   func(a *Atlas) { a.Elements[1].Stones = []string{"jet"} },
		"bands nothing says are so": func(a *Atlas) { a.Rows[1].Element = "iron" },
	} {
		a := atlas()
		plant(&a)
		if err := a.Check(); !errors.Is(err, ErrSpectra) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
