package gems

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/figures"
)

func digits(t *testing.T, text string) figures.Decimal {
	t.Helper()
	d, err := figures.Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// span is a range from its two ends in digits.
func span(t *testing.T, low, high string) Range {
	t.Helper()
	return Range{Low: digits(t, low), High: digits(t, high)}
}

func held(all ...Range) Figure { return Figure{Ranges: all} }

// some is a small atlas: beryl with its emerald, two corundums, diamond with its
// graphite, a mineraloid, a rock, an organic gem and one made by people.
func some(t *testing.T) *Atlas {
	t.Helper()
	word := func(of string, more ...string) (w [Words]Said) {
		w[System] = Said{Text: of}
		if len(more) > 0 {
			w[Formula] = Said{Text: more[0]}
		}
		return w
	}
	hard := func(low, high string) (f [Fields]Figure) {
		f[Hardness] = held(span(t, low, high))
		return f
	}
	beryl := Stone{ID: "beryl", Name: "Beryl", Kind: Mineral, Species: true, Words: word("Hexagonal", "Be₃Al₂Si₆O₁₈"), Figures: hard("7.5", "8")}
	emerald := Stone{ID: "emerald", Name: "Emerald", Kind: Variety, Gem: true, Of: "beryl", Family: "Beryl", Words: word("Hexagonal", "Be₃Al₂(SiO₃)₆"), Figures: hard("7.5", "8"), Rays: Two}
	emerald.Words[Cleavage] = Said{Text: "Imperfect", Of: "beryl"}
	emerald.Words[Colouring] = Said{Text: "Green"}
	emerald.Figures[Index] = held(Range{Low: digits(t, "1.564"), High: digits(t, "1.595")}, Range{Low: digits(t, "1.568"), High: digits(t, "1.602")})
	emerald.Figures[Index].Left = "which of the two is the ordinary ray's"
	emerald.Figures[Birefringence] = Figure{Ranges: []Range{span(t, "0.0040", "0.0070")}, Of: "beryl"}
	diamond := Stone{ID: "diamond", Name: "Diamond", Kind: Mineral, Gem: true, Species: true, Family: "Diamond", Words: word("Isometric", "C"), Figures: hard("10", "10"), Rays: One}
	opal := Stone{ID: "opal", Name: "Opal", Kind: Mineraloid, Gem: true, Family: "Rocks and mineraloids", Words: word("Amorphous"), Figures: hard("5.5", "6")}
	pearl := Stone{ID: "pearl", Name: "Pearl", Kind: Organic, Gem: true, Family: "Organic gems"}
	return New([]Stone{
		beryl, emerald,
		{ID: "corundum", Name: "Corundum", Also: []string{"Emery"}, Kind: Mineral, Species: true, Words: word("Trigonal", "Al₂O₃")},
		{ID: "ruby", Name: "Ruby", Kind: Variety, Gem: true, Of: "corundum", Family: "Corundum", Figures: hard("9", "9")},
		{ID: "sapphire", Name: "Blue sapphire", Kind: Variety, Gem: true, Of: "corundum", Family: "Corundum", Figures: hard("9", "9")},
		diamond,
		{ID: "graphite", Name: "Graphite", Kind: Mineral, Species: true, Words: word("Hexagonal", "C")},
		opal,
		{ID: "lapis", Name: "Lapis lazuli", Kind: Rock, Gem: true, Of: "lazurite", Family: "Rocks and mineraloids"},
		pearl,
		{ID: "zirconia", Name: "Cubic zirconia", Kind: Made, Gem: true, Family: "Made by people", Words: word("Cubic")},
	})
}

func ids(all []*Stone) string {
	var out []string
	for _, s := range all {
		out = append(out, s.ID)
	}
	return strings.Join(out, " ")
}

// Gemstones stand under their mineral or group, ruby and sapphire in one (FR-020).
func TestTheGemstonesStandInTheirFamilies(t *testing.T) {
	t.Parallel()
	var got []string
	for _, f := range some(t).Families() {
		got = append(got, f.Name+": "+ids(f.Stones))
	}
	want := []string{"Beryl: emerald", "Corundum: ruby sapphire", "Diamond: diamond", "Rocks and mineraloids: opal lapis", "Organic gems: pearl", "Made by people: zirconia"}
	if !slices.Equal(got, want) {
		t.Errorf("the families are %q", got)
	}
}

// A page says what its stone is; the next and the one before go round (FR-022).
func TestWhatAStoneIsAndWhatStandsBesideIt(t *testing.T) {
	t.Parallel()
	a := some(t)
	for id, want := range map[string]string{"emerald": "a variety of beryl", "opal": "a mineraloid", "lapis": "a rock", "pearl": "organic", "zirconia": "made by people", "diamond": "a mineral"} {
		if got := a.Described(a.Stone(id)); got != want {
			t.Errorf("%s is %q", id, got)
		}
	}
	before, after := a.Beside("emerald")
	if before.ID != "zirconia" || after.ID != "ruby" {
		t.Errorf("beside emerald stand %s and %s", before.ID, after.ID)
	}
	if b, n := a.Beside("beryl"); b != nil || n != nil || a.Stone("none") != nil {
		t.Error("something stands beside what is no gemstone")
	}
	if Within("") != "" {
		t.Error("no name has become one")
	}
}

// Without a photograph the crystal system is drawn or the word for what it is
// (FR-021); opal has no crystal system (FR-022).
func TestWhatIsDrawnWithoutAPhotograph(t *testing.T) {
	t.Parallel()
	a := some(t)
	if system, word := a.Drawn(a.Stone("diamond")); system != "cubic" || word != "" {
		t.Errorf("diamond is drawn as %q %q", system, word)
	}
	if system, word := a.Drawn(a.Stone("opal")); system != "" || word != "a mineraloid" {
		t.Errorf("opal is drawn as %q %q", system, word)
	}
	two := Stone{Words: [Words]Said{System: {Text: "Trigonal, once taken for hexagonal"}}}
	if got := two.CrystalSystem(); got != "trigonal" {
		t.Errorf("the first system named is %q", got)
	}
}

// Beryl's row names emerald; diamond and graphite are both C (FR-030).
func TestTheMineralsWithTheirGemstones(t *testing.T) {
	t.Parallel()
	a := some(t)
	if got := ids(a.Minerals()); got != "beryl corundum diamond graphite" {
		t.Errorf("the minerals are %q", got)
	}
	for id, want := range map[string]string{"beryl": "emerald", "corundum": "ruby sapphire", "diamond": "diamond", "graphite": ""} {
		if got := ids(a.GemstonesOf(id)); got != want {
			t.Errorf("the gemstones of %s are %q", id, got)
		}
	}
	if d, g := a.Stone("diamond").Words[Formula], a.Stone("graphite").Words[Formula]; d != g || d.Text != "C" {
		t.Error("diamond and graphite differ in their formula")
	}
}

// A name, another name, a formula and an American spelling each find a stone, its
// gemstones after it (FR-014 and FR-032).
func TestFind(t *testing.T) {
	t.Parallel()
	stones := some(t).Stones
	peridot := Stone{ID: "peridot", Name: "Peridot", Gem: true, Of: "olivine"}
	stones = append(stones, Stone{ID: "olivine", Name: "Olivine", Species: true}, peridot,
		Stone{ID: "jadeite", Name: "Jadeite", Also: []string{"Jade"}, Gem: true}, Stone{ID: "nephrite", Name: "Nephrite", Also: []string{"Jade"}, Gem: true},
		Stone{ID: "goshenite", Name: "Goshenite", Also: []string{"Colourless beryl"}, Of: "beryl", Gem: true})
	a := New(stones)
	for typed, want := range map[string]string{
		"beryl": "beryl emerald goshenite", "ber": "beryl goshenite emerald", "al2o3": "corundum ruby sapphire", "olivine": "olivine peridot",
		"jade": "jadeite nephrite", "Colorless": "goshenite", "emery": "corundum ruby sapphire", "zzz": "", "": "",
	} {
		if got := ids(a.Find(typed)); got != want {
			t.Errorf("%q finds %q, not %q", typed, got, want)
		}
	}
}

// The hardest first, equals by name, those without a figure at the foot (FR-027).
func TestRanked(t *testing.T) {
	t.Parallel()
	a := some(t)
	hard := a.Rank(Hardness)
	var got []string
	for _, r := range hard.Rows {
		got = append(got, r.Stone.ID+" "+r.Span.String())
	}
	if want := []string{"diamond 10", "sapphire 9", "ruby 9", "emerald 7.5 to 8", "opal 5.5 to 6"}; !slices.Equal(got, want) {
		t.Errorf("by hardness stand %q", got)
	}
	if ids(hard.NotKnown) != "lapis pearl zirconia" || hard.None != nil {
		t.Errorf("not known: %s", ids(hard.NotKnown))
	}
	split := a.Rank(Birefringence)
	if ids(split.None) != "diamond" || len(split.Rows) != 1 || len(split.NotKnown) != 6 {
		t.Errorf("by birefringence: %d, none %s, not known %s", len(split.Rows), ids(split.None), ids(split.NotKnown))
	}
}

// Stones side by side: what is not held is not known and what is of the mineral
// says so (FR-025 and FR-026).
func TestSideBySide(t *testing.T) {
	t.Parallel()
	a := some(t)
	got := map[string][]Said{}
	for _, r := range a.Compare("emerald", "diamond", "lapis", "opal") {
		got[r.Name] = r.Cells
	}
	unknown := Said{Text: NotKnown}
	for name, want := range map[string][]Said{
		"Made of":        {{Text: "beryl"}, {Text: "C"}, {Text: "a rock"}, {Text: "a mineraloid"}},
		"Crystal system": {{Text: "Hexagonal"}, {Text: "Isometric"}, unknown, {Text: "Amorphous"}},
		"Hardness":       {{Text: "7.5 to 8"}, {Text: "10"}, unknown, {Text: "5.5 to 6"}},
		"Index":          {{Text: "two of them, 1.564 to 1.602"}, unknown, unknown, unknown},
		"Rays inside":    {{Text: "two"}, {Text: "one"}, unknown, unknown},
		"Birefringence":  {{Text: "0.0040 to 0.0070", Of: "beryl"}, {Text: None}, unknown, unknown},
		"Cleavage":       {{Text: "Imperfect", Of: "beryl"}, unknown, unknown, unknown},
	} {
		if !slices.Equal(got[name], want) {
			t.Errorf("%s: %v", name, got[name])
		}
	}
}

// Every figure held is on the page that has them all, with what was left out of it
// (FR-023 and FR-029).
func TestTheSheetHasEverythingHeld(t *testing.T) {
	t.Parallel()
	a := some(t)
	s := *a.Stone("emerald")
	s.Figures[Dispersion].Left = "the source contradicts itself"
	s.Words[Streak].Left = "the source contradicts itself"
	rows := 0
	for _, sec := range s.Sheet() {
		for _, r := range sec.Rows {
			rows++
			if (r.Name == "Dispersion" || r.Name == "Streak") && (r.Cells[0].Text != NotKnown || r.Under == "") {
				t.Errorf("dispersion is %v", r)
			}
			if r.Name == "Index" && (r.Cells[0].Text != "1.564 to 1.595; 1.568 to 1.602" || r.Under == "") {
				t.Errorf("the index is %v", r)
			}
		}
	}
	if want := 4 + 3 + 2; rows != want {
		t.Errorf("%d rows, not %d", rows, want)
	}
	if got := a.Stone("pearl").Sheet(); got != nil {
		t.Errorf("a stone of which nothing is held has %v", got)
	}
}
