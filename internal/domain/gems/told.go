package gems

import (
	"cmp"
	"slices"
	"strings"

	"remarkablepro-common/domain/figures"
	"remarkablepro-common/domain/letters"
)

// NotKnown is said where no source gives a figure.
const NotKnown = "not known"

// None is said of the birefringence of a stone that does not split a ray.
const None = "none"

// Ranked is a gemstone with the span it is ranked by.
type Ranked struct {
	Stone *Stone
	Span  Range
}

// Ranking is the gemstones by one figure (FR-027).
type Ranking struct {
	Of   Field
	Rows []Ranked // the greatest first
	// None are those that do not split a ray, so have no birefringence; NotKnown
	// those no source gives a figure for.
	None, NotKnown []*Stone
}

// Rank orders the gemstones by a figure.
func (a *Atlas) Rank(by Field) Ranking {
	out := Ranking{Of: by}
	for _, s := range a.Gemstones() {
		span, known := s.Figures[by].Span()
		switch {
		case known:
			out.Rows = append(out.Rows, Ranked{Stone: s, Span: span})
		case by == Birefringence && s.Rays == One:
			out.None = append(out.None, s)
		default:
			out.NotKnown = append(out.NotKnown, s)
		}
	}
	slices.SortStableFunc(out.Rows, func(x, y Ranked) int {
		return cmp.Or(above(x.Span, y.Span), strings.Compare(x.Stone.Name, y.Stone.Name))
	})
	return out
}

// Row is a figure or a word of one stone or of several beside one another.
type Row struct {
	Name, Under string
	Cells       []Said
}

// The most and the fewest stones that stand side by side (FR-026).
const (
	FewestBeside = 2
	MostBeside   = 4
)

// Compare sets some stones side by side, a row for each thing told of them.
func (a *Atlas) Compare(ids ...string) (out []Row) {
	row := func(name, under string, of func(*Stone) Said) {
		r := Row{Name: name, Under: under}
		for _, id := range ids {
			told := of(a.Stone(id))
			told.Text = cmp.Or(told.Text, NotKnown)
			r.Cells = append(r.Cells, told)
		}
		out = append(out, r)
	}
	field := func(f Field) { row(f.String(), f.Under(), func(s *Stone) Said { return s.brief(f) }) }
	row("Made of", "", func(s *Stone) Said { return Said{Text: a.madeOf(s)} })
	row(System.String(), "", func(s *Stone) Said { return s.Words[System] })
	field(Hardness)
	field(Gravity)
	field(Index)
	row("Rays inside", "", func(s *Stone) Said { return Said{Text: s.Rays.String()} })
	field(Birefringence)
	field(Dispersion)
	row(Cleavage.String(), "", func(s *Stone) Said { return s.Words[Cleavage] })
	return out
}

// madeOf is the mineral a stone is a variety of or else its formula.
func (a *Atlas) madeOf(s *Stone) string {
	if up := a.Stone(s.Of); up != nil && s.Kind != Rock {
		return Within(up.Name)
	}
	return cmp.Or(s.Words[Formula].Text, kinds[s.Kind])
}

// brief is a figure in one line: its span, "none" for the birefringence of a stone
// that splits no ray and how many indices there are where there are several.
func (s *Stone) brief(f Field) Said {
	held := s.Figures[f]
	out := Said{Text: held.Short(), Of: held.Of}
	switch {
	case f == Birefringence && !held.Known() && s.Rays == One:
		out.Text = None
	case f == Index && (held.Two() || held.Known() && s.Rays == Two):
		out.Text = "two of them, " + out.Text
	}
	return out
}

// Section is a part of the page that has every figure of a stone.
type Section struct {
	Name string
	Rows []Row
}

// sections are what each part has: its words, then its figures between two of them.
var sections = []struct {
	name   string
	first  []Word
	fields []Field
	last   []Word
}{
	{"What it is", []Word{Formula, Class, System, SpaceGroup, Habit}, nil, nil},
	{"Strength and weight", nil, []Field{Hardness, Gravity}, []Word{Tenacity, Cleavage, Fracture}},
	{"Look", []Word{Colouring, Lustre, Clarity, Streak}, nil, nil},
	{"Light", nil, []Field{Index, Birefringence, Dispersion}, []Word{Optics, Pleochroism, Fluorescence}},
}

// Sheet is every figure and word held of a stone (FR-023). Under each is what was
// left out of it, if anything (FR-029).
func (s *Stone) Sheet() (out []Section) {
	for _, part := range sections {
		sec := Section{Name: part.name}
		say := func(all []Word) {
			for _, w := range all {
				if said := s.Words[w]; said.Text != "" || said.Left != "" {
					sec.Rows = append(sec.Rows, Row{Name: w.String(), Under: said.Left, Cells: []Said{{Text: cmp.Or(said.Text, NotKnown), Of: said.Of}}})
				}
			}
		}
		say(part.first)
		for _, f := range part.fields {
			held := s.Figures[f]
			if text := held.String(); text != "" || held.Left != "" {
				sec.Rows = append(sec.Rows, Row{Name: f.String(), Under: held.Left, Cells: []Said{{Text: cmp.Or(text, NotKnown), Of: held.Of}}})
			}
		}
		say(part.last)
		if len(sec.Rows) > 0 {
			out = append(out, sec)
		}
	}
	return out
}

// spelt puts the American spelling of a word in the atlas's, so that either finds
// it (REQUIREMENTS.md 4.2).
var spelt = strings.NewReplacer("color", "colour", "gray", "grey", "aluminum", "aluminium", "sulphur", "sulfur", "sulphide", "sulfide", "luster", "lustre", "jewelry", "jewellery")

func folded(name string) string { return spelt.Replace(letters.Fold(figures.OnLine(name))) }

// Find lists the stones whose name, other name or formula has a word that starts
// with what was typed (FR-014): one called just that first with its gemstones, then
// those found by their name, by another name and by a formula, then the gemstones
// of all these.
func (a *Atlas) Find(typed string) (out []*Stone) {
	typed = folded(typed)
	add := func(all ...*Stone) {
		for _, s := range all {
			if !slices.Contains(out, s) {
				out = append(out, s)
			}
		}
	}
	look := func(whole bool, of func(*Stone) []string) {
		var names []string
		var whose []int
		for i := range a.Stones {
			for _, n := range of(&a.Stones[i]) {
				names, whose = append(names, folded(n)), append(whose, i)
			}
		}
		for _, i := range letters.Find(names, typed) {
			if !whole || names[i] == typed {
				add(&a.Stones[whose[i]])
			}
		}
	}
	name := func(s *Stone) []string { return []string{s.Name} }
	look(true, name)
	itsOwn := func() {
		for _, s := range slices.Clone(out) {
			add(a.GemstonesOf(s.ID)...)
		}
	}
	itsOwn()
	look(false, name)
	look(false, func(s *Stone) []string { return s.Also })
	look(false, func(s *Stone) []string { return []string{s.Words[Formula].Text} })
	itsOwn()
	return out
}
