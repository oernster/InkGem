package sources

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"inkgem/internal/domain/gems"
)

// boxOf is an article's text with a box of some fields.
func boxOf(fields ...string) string {
	return "{{Infobox mineral\n| " + strings.Join(fields, "\n| ") + "\n}}\n'''It''' is a stone."
}

// some are the pages of a small atlas: beryl named the wrong way round from its
// sign, its emerald, moissanite against a record and glass without a box.
func some() map[string]string {
	return map[string]string{
		"Beryl": boxOf("name = Beryl", "formula = {{chem2|Be3Al2(SiO3)6}}", "system = [[Hexagonal crystal system|Hexagonal]]", "mohs = 7.5\u20138.0", "gravity = 2.63\u20132.92",
			"refractive = ''n''<sub>ω</sub> = 1.564\u20131.595<br>''n''<sub>ε</sub> = 1.568\u20131.602", "birefringence = ''δ'' = 0.0040\u20130.0070", "opticalprop = Uniaxial (−)", "cleavage = Imperfect on [0001]", "color = Green, blue"),
		"Emerald":    boxOf("name = Emerald", "formula = {{chem2|Be3Al2(SiO3)6}}", "colour = Green", "gravity = Average 2.76"),
		"Moissanite": boxOf("name = Moissanite", "formula = SiC", "system = hexagonal", "refractive = ''n''<sub>ω</sub> = 2.654 ''n''<sub>ε</sub> = 2.967", "dispersion = Strong"),
		"Glass":      "'''Glass''' is a solid.",
	}
}

const (
	sign     = "the names go one way and the sign the other"
	bothRays = "1.564\u20131.595\n1.568\u20131.602"
	inRecord = "main/SiC/nk/Wang-6H-e.yml"
)

func written() Written {
	what := func(s string) Quote { return Quote{Says: []string{s}} }
	return Written{
		Pages: map[string]int64{"Beryl": 1, "Emerald": 2, "Moissanite": 3, "Glass": 4},
		Stones: []WrittenStone{
			{ID: "beryl", Name: "Beryl", Kind: "mineral", Species: true, Article: "Beryl", Box: "Beryl", Smith: "Beryl", What: what("Beryl is a mineral.")},
			{ID: "emerald", Name: "Emerald", Kind: "variety", Of: "beryl", Family: "Beryl", Gem: true, Article: "Emerald", Box: "Emerald", What: what("Emerald is a beryl."),
				Coloured: Quote{From: "Beryl", Says: []string{"Emerald is coloured by chromium."}}, Picture: &WrittenPicture{File: "a.jpg", Maker: "A", Licence: "CC0"}},
			{ID: "moissanite", Name: "Moissanite", Kind: "made", Family: "Made by people", Gem: true, Article: "Moissanite", Box: "Moissanite", What: what("It is made.")},
			{ID: "glass", Name: "Glass", Kind: "made", Family: "Made by people", Gem: true, Article: "Glass", What: what("Glass is a solid."),
				Told: map[string]Told{"dispersion": {Shows: "0.010", Quote: what("It parts colours by 0.010.")}, "refractive": {Shows: "1.4\u20132.4", Quote: what("Optical glass has an index of 1.4 to 2.4.")}, "color": {Shows: "Green", Quote: what("It is often green.")}}},
		},
		Rulings: []Ruling{
			{Page: "Beryl", Field: "refractive", Shows: bothRays, Why: sign, Left: sign},
			{Page: "Moissanite", Field: "refractive", Shows: "nω = 2.654", Why: "measured", Left: "2.967", Against: &Quote{Record: inRecord}},
			{Page: "Emerald", Field: "formula", Shows: "Be₃Al₂(SiO₃)₆", Why: "the same", Wording: true},
		},
		Records: []Record{{Page: "Moissanite", File: inRecord, Ray: "e", Index: 2.68897, Dispersion: "0.125"}},
	}
}

func tables() Smith {
	return Smith{Index: map[string]string{"Garnet (Hessonite)": "1.745"}, Dispersion: map[string]string{"Beryl": "0.014"}}
}

func made(t *testing.T) map[string]gems.Stone {
	t.Helper()
	all, passed, err := Gems(written(), some(), tables())
	if err != nil || !slices.Equal(passed, []string{"Moissanite: dispersion: Strong"}) {
		t.Fatal(passed, err)
	}
	out := map[string]gems.Stone{}
	for _, s := range all {
		out[s.ID] = s
	}
	return out
}

// Emerald has 1.564 to 1.602 without a word on which index is the ordinary one, by
// its ruling; what only beryl's page gives is said to be of beryl (FR-025, FR-029).
func TestAStoneFromItsBoxAndItsMinerals(t *testing.T) {
	t.Parallel()
	all := made(t)
	e := all["emerald"]
	index := e.Figures[gems.Index]
	if index.Short() != "1.564 to 1.602" || index.String() != "1.564 to 1.595; 1.568 to 1.602" || index.Left != sign || index.Of != "beryl" {
		t.Errorf("emerald's index is %+v", index)
	}
	if got := e.Words[gems.Cleavage]; got.Text != "Imperfect on [0001]" || got.Of != "beryl" {
		t.Errorf("its cleavage is %+v", got)
	}
	if got := e.Figures[gems.Gravity]; got.Short() != "about 2.76" || got.Of != "" {
		t.Errorf("its specific gravity is %+v", got)
	}
	if got := e.Figures[gems.Dispersion]; got.Short() != "0.014" || got.Of != "beryl" || got.From != smithSays {
		t.Errorf("its dispersion is %+v", got)
	}
	if e.Rays != gems.Two || !slices.Equal(e.Colours, []gems.Colour{gems.Green}) || e.Coloured.Article != "Beryl" || e.Coloured.Revision != 1 || e.Picture.File != "a.jpg" {
		t.Errorf("emerald is %+v", e)
	}
	m := all["moissanite"]
	if got := m.Figures[gems.Index]; got.String() != "ordinary ray 2.654" || got.Left != "2.967" {
		t.Errorf("moissanite's index is %+v", got)
	}
	if got := m.Figures[gems.Dispersion]; got.Short() != "0.125" || got.From != recordSays {
		t.Errorf("its dispersion is %+v", got)
	}
	g := all["glass"]
	if g.Figures[gems.Index].Short() != "1.4 to 2.4" || g.Words[gems.Colouring].Text != "Green" || g.Rays != gems.Untold || g.Figures[gems.Hardness].Known() {
		t.Errorf("glass is %+v", g)
	}
}

// The command stops on a contradiction with no ruling and on a ruling that nothing
// asks for or that shows what no source says (FR-029).
func TestAContradictionNeedsARuling(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		change func(*Written, map[string]string)
		want   error
	}{
		"beryl's rays with no ruling":    {func(w *Written, _ map[string]string) { w.Rulings = w.Rulings[1:] }, ErrContradiction},
		"moissanite with no ruling":      {func(w *Written, _ map[string]string) { w.Rulings = slices.Delete(w.Rulings, 1, 2) }, ErrContradiction},
		"a birefringence of another gap": {func(_ *Written, p map[string]string) { swap(p, "Beryl", "0.0040\u20130.0070", "0.155") }, ErrContradiction},
		"a gap the three indices deny": {func(w *Written, p map[string]string) {
			p["Glass"], w.Stones[3].Box = boxOf("name = Glass", "refractive = ''n''<sub>α</sub> = 1.653 ''n''<sub>β</sub> = 1.659 ''n''<sub>γ</sub> = 1.693", "birefringence = 0.3", "system = Triclinic"), "Glass"
		}, ErrContradiction},
		"one ray in a crystal that parts it": {func(w *Written, p map[string]string) {
			p["Glass"], w.Stones[3].Box = boxOf("name = Glass", "opticalprop = Isotropic", "system = Triclinic"), "Glass"
		}, ErrContradiction},
		"an index another record denies": {func(w *Written, _ map[string]string) {
			w.Records = append(w.Records, Record{Page: "Beryl", File: "b.yml", Index: 1.7})
		}, ErrContradiction},
		"a variety heavier than its kind": {func(_ *Written, p map[string]string) { swap(p, "Emerald", "Average 2.76", "3.9") }, ErrContradiction},
		"a variety of another index":      {func(_ *Written, p map[string]string) { swap(p, "Emerald", "colour = Green", "refractive = 1.7") }, ErrContradiction},
		"a variety of another system":     {func(_ *Written, p map[string]string) { swap(p, "Emerald", "colour = Green", "system = Monoclinic") }, ErrContradiction},
		"an index of a third": {func(w *Written, p map[string]string) {
			p["Glass"], w.Stones[3].Box = boxOf("name = Glass", "refractive = 1.54\u20132.65"), "Glass"
		}, ErrContradiction},
		"rays of two axes for one": {func(_ *Written, p map[string]string) { swap(p, "Beryl", "Uniaxial", "Biaxial") }, ErrContradiction},
		"a space group its list denies": {func(w *Written, p map[string]string) {
			p["Glass"], w.Stones[3].Box = boxOf("name = Glass", "symmetry = ''F''{{overline|4}}3m (No. 216)")+"[[Category:Minerals in space group 227]]", "Glass"
		}, ErrContradiction},
		"a ruling on nothing": {func(w *Written, _ map[string]string) {
			w.Rulings = append(w.Rulings, Ruling{Page: "Beryl", Field: "mohs", Shows: "8.0", Why: "so"})
		}, ErrRuling},
		"a ruling with a new figure": {func(w *Written, _ map[string]string) { w.Rulings[0].Shows = "1.571" }, ErrRuling},
		"a ruling without a reason":  {func(w *Written, _ map[string]string) { w.Rulings[0].Why = "" }, ErrRuling},
		"a ruling on no field":       {func(w *Written, _ map[string]string) { w.Rulings[2].Field = "habit" }, ErrRuling},
		"evidence that no box holds": {func(w *Written, _ map[string]string) {
			w.Rulings[1].Against = &Quote{From: "Beryl", Field: "mohs", Says: []string{"9"}}
		}, ErrRuling},
		"evidence that no record is":     {func(w *Written, _ map[string]string) { w.Rulings[1].Against.Record = "none" }, ErrRuling},
		"evidence no table holds":        {func(w *Written, _ map[string]string) { w.Rulings[1].Against = &Quote{Smith: "Glass"} }, ErrRuling},
		"a figure of an unknown form":    {func(_ *Written, p map[string]string) { swap(p, "Emerald", "Average 2.76", "heavy, 2") }, ErrSource},
		"a figure its words lack":        {func(w *Written, _ map[string]string) { tell(w, "refractive", "1.5") }, ErrGem},
		"a colour its words lack":        {func(w *Written, _ map[string]string) { tell(w, "color", "Blue") }, ErrGem},
		"a field there is not":           {func(w *Written, _ map[string]string) { tell(w, "price", "1.4") }, ErrGem},
		"a kind there is not":            {func(w *Written, _ map[string]string) { w.Stones[0].Kind = "stone" }, ErrGem},
		"a mineral there is not":         {func(w *Written, _ map[string]string) { w.Stones[1].Of = "none" }, ErrGem},
		"a stone without its words":      {func(w *Written, _ map[string]string) { w.Stones[0].What = Quote{} }, ErrGem},
		"a name the table does not have": {func(w *Written, _ map[string]string) { w.Stones[0].Smith = "Berylline" }, ErrGem},
	} {
		in, pages := written(), some()
		c.change(&in, pages)
		if _, _, err := Gems(in, pages, tables()); !errors.Is(err, c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func swap(pages map[string]string, page, old, new string) {
	pages[page] = strings.Replace(pages[page], old, new, 1)
}

func tell(w *Written, field, shows string) {
	w.Stones[3].Told = map[string]Told{field: {Shows: shows, Quote: Quote{Says: []string{"An index of 1.4 for green glass."}}}}
}

// Where both of two figures are right the ruling says how and the figure stays.
func TestARulingThatBothAreRight(t *testing.T) {
	t.Parallel()
	in, pages := written(), some()
	swap(pages, "Emerald", "Average 2.76", "3.9")
	in.Rulings = append(in.Rulings, Ruling{Page: "Emerald", Field: "gravity", Shows: "3.9", Why: "other minerals are in it", Stands: true})
	all, _, err := Gems(in, pages, tables())
	if err != nil || all[1].Figures[gems.Gravity].Short() != "3.9" {
		t.Errorf("%v, %v", all, err)
	}
}

// Rays named as the sign has them ask for no ruling; a space group is ruled by the
// list its article stands in.
func TestABoxHeldToItsSignAndItsList(t *testing.T) {
	t.Parallel()
	in, pages := written(), some()
	in.Stones[3].Box, in.Stones[3].Told = "Glass", nil
	pages["Glass"] = boxOf("name = Calcite", "refractive = ''n''<sub>ω</sub> = 1.658 ''n''<sub>ε</sub> = 1.486", "opticalprop = Uniaxial (−)", "symmetry = Fm (No. 216)") + "[[Category:Minerals in space group 227]]"
	in.Rulings = append(in.Rulings, Ruling{Page: "Glass", Field: "symmetry", Shows: "No. 227", Why: "its list", Left: "No. 216"})
	all, _, err := Gems(in, pages, tables())
	if err != nil || all[3].Figures[gems.Index].String() != "ordinary ray 1.658; extraordinary ray 1.486" || all[3].Words[gems.SpaceGroup].Text != "No. 227" {
		t.Errorf("%v, %v", all, err)
	}
}

// A dispersion measured on the tourmalines says so on a stone of another name
// (FR-025).
func TestADispersionOfAnotherName(t *testing.T) {
	t.Parallel()
	in, smith := written(), tables()
	in.Stones[3].Told = nil
	in.Stones[3].Smith, smith.Dispersion["Tourmaline"] = "Tourmaline", "0.017"
	in.Stones[3].Naming = Quote{Says: []string{"Its name is old."}}
	all, _, err := Gems(in, some(), smith)
	if err != nil || all[3].Figures[gems.Dispersion].Of != "tourmaline" || all[0].Figures[gems.Dispersion].Of != "" || all[3].Naming.Article != "Glass" {
		t.Errorf("%v, %v", all, err)
	}
}

// Each kind of evidence stands where its source has it.
func TestARulingMayRestOnASentenceARecordATableOrABox(t *testing.T) {
	t.Parallel()
	for _, q := range []*Quote{{Smith: "Garnet (Hessonite)"}, {Record: inRecord}, {From: "Beryl", Field: "mohs", Says: []string{"7.5"}}, {Says: []string{"It is not so wide."}}} {
		in := written()
		in.Rulings[1].Against = q
		if _, _, err := Gems(in, some(), tables()); err != nil {
			t.Errorf("%+v: %v", q, err)
		}
	}
}

// Every sentence quoted is held to its article, also those that figures and rulings
// rest on.
func TestThePassagesAreAllThatIsQuoted(t *testing.T) {
	t.Parallel()
	in := written()
	in.Rulings[1].Against = &Quote{Says: []string{"It is not so wide."}}
	in.Stones[0].Formation, in.Stones[0].Places = Quote{Says: []string{"It forms."}}, Quote{Says: []string{"It is found."}}
	got := slices.Sorted(maps.Keys(GemPassages(in)))
	want := []string{"beryl, how it forms", "beryl, what it is", "beryl, where it is found", "emerald, its colour", "emerald, what it is", "glass, color", "glass, dispersion", "glass, refractive",
		"glass, what it is", "moissanite, what it is", "the ruling on Moissanite, refractive"}
	if !slices.Equal(got, want) {
		t.Errorf("%q", got)
	}
	if p := GemPassages(in)["the ruling on Moissanite, refractive"]; p.Article != "Moissanite" || p.Revision != 3 {
		t.Errorf("the ruling rests on %+v", p)
	}
}

// Templates that would hide the words round them are taken out first; an ion keeps
// its charge.
func TestTheWordsOfABox(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		field, given string
		word         gems.Word
		want         string
	}{
		{"cleavage", "Perfect on {{mset|{{overline|2}}01}}", gems.Cleavage, "Perfect on [2\u030501]"},
		{"formula", "{{chem|Fe|3|2+|Al|2|Si|3|O|12}}", gems.Formula, "Fe₃²⁺Al₂Si₃O₁₂"},
		{"formula", "Silica ({{chem2|SiO2|link=Silicon dioxide}})", gems.Formula, "Silica (SiO₂)"},
		{"formula", "(Na, Ca)AlSi<sub>3</sub>O<sub>8</sub>", gems.Formula, "(Na,Ca)AlSi₃O₈"},
		{"formula", "Silica (silicon dioxide, SiO<sub>2</sub>)", gems.Formula, "Silica (silicon dioxide, SiO₂)"},
		{"color", "colorless, gray, and yellow. often banded", gems.Colouring, "Colourless, grey and yellow. Often banded"},
		{"habit", "*granular", gems.Habit, "Granular"},
		{"habit", "a", gems.Habit, "a"},
	} {
		b, _, err := readBox("X", boxOf("name = X", c.field+" = "+c.given), nil)
		if got := b.words[c.word].Text; got != c.want || err != nil {
			t.Errorf("%s: %q, not %q, %v", c.given, got, c.want, err)
		}
	}
}

// How many rays there are is read from the optic sign, else from what there is.
func TestTheRaysInAStone(t *testing.T) {
	t.Parallel()
	for given, want := range map[string]string{
		"opticalprop = Single refractive, often anomalous double refractive": "one true 0 ", "opticalprop = Isotropic": "one false 0 ",
		"opticalprop = Uniaxial (+)": "two false 1 +", "opticalprop = Biaxial negative": "two false 2 \u2212", "opticalprop = Biaxial (+/-)": "two false 2 ",
		"opticalprop = Double refractive": "two false 0 ", "opticalprop = Translucent": "not known false 0 ", "system = Cubic": "one false 0 ",
		"birefringence = None": "one false 0 ", "birefringence = 0.009": "two false 0 ", "system = Trigonal": "not known false 0 ",
	} {
		b, _, err := readBox("X", boxOf("name = X", given), nil)
		if got := fmt.Sprint(b.rays, " ", b.strained, " ", b.axes, " ", b.sign); got != want || err != nil {
			t.Errorf("%s: %q, not %q, %v", given, got, want, err)
		}
	}
	b, _, _ := readBox("X", boxOf("name = X", "system = Cubic", "refractive = ''n''<sub>α</sub> = 2.369"), nil)
	if got := b.figures[gems.Index].String(); got != "2.369" {
		t.Errorf("the one index of a cubic crystal is %q", got)
	}
}

// Herbert Smith's tables as Project Gutenberg prints them.
func TestReadSmith(t *testing.T) {
	t.Parallel()
	const book = "TABLE III\r\n\r\n   _Refractive Indices of Gem-Stones_[8]\r\n\r\n  Opal                       1\u00b7454\r\n  Moonstone           1\u00b753          1\u00b754\r\n\r\n" +
		"   TABLE IV\r\n\r\n   _Colour-Dispersion of Gem-Stones_[9]\r\n\r\n  Garnet (Demantoid)  \u00b7057\r\n\r\n   TABLE V\r\n   _Character of the Refraction of Gem-Stones_\r\n (_b_) UNIAXIAL, POSITIVE\r\n      Quartz         \u00b7009\r\n (_c_) UNIAXIAL, NEGATIVE\r\n      Beryl          \u00b7007\r\n (_d_) BIAXIAL, POSITIVE\r\n      Topaz          \u00b7009\r\n"
	got, err := ReadSmith(book)
	if err != nil || len(got.Dispersion) != 1 || got.Dispersion["Garnet (Demantoid)"] != "0.057" || got.Index["Opal"] != "1.454" || got.Index["Moonstone"] != "1.53 to 1.54" ||
		len(got.Positive) != 2 || !got.Positive["Quartz"] || got.Positive["Beryl"] {
		t.Errorf("%v, %v", got, err)
	}
	twice := strings.Replace(book, "  Garnet (Demantoid)  \u00b7057\r\n", "  Garnet (Demantoid)  \u00b7057\r\n  Garnet (Demantoid)  \u00b7058\r\n", 1)
	for _, other := range []string{"another book", twice} {
		if _, err := ReadSmith(other); !errors.Is(err, ErrSource) {
			t.Errorf("%.20q gives %v", other, err)
		}
	}
}
