package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"

	. "inkgem/internal/application"
	"inkgem/internal/domain/gems"
)

// at is where a stone stands among the atlas's own, as the pages number them.
func (d desk) at(t *testing.T, id string) int {
	t.Helper()
	i := slices.IndexFunc(d.Stones.Stones, func(s gems.Stone) bool { return s.ID == id })
	if i < 0 {
		t.Fatalf("no stone %s", id)
	}
	return i
}

// told is the row of a page with a label.
func told(t *testing.T, rows []atlas.Row, label string) atlas.Row {
	t.Helper()
	for _, r := range rows {
		if r.Label == label {
			return r
		}
	}
	t.Fatalf("no row %q", label)
	return atlas.Row{}
}

// gemstone is the page of one of them.
func gemstone(id string) (desk, GemstonePage) {
	d := opened()
	d.OpenGemstone(id)
	return d, d.TheGemstone()
}

// FR-020: at least 60 gemstones stand by family, each once, a family's rows after one
// another; ruby and sapphire are in one family and the last three are rocks and
// mineraloids, organic and made.
func TestTheFamiliesPage(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Gemstones)
	all := d.Stones.Families()
	familyOf, seen := map[string]string{}, 0
	for _, row := range d.TheFamilies().Rows {
		tiles := 0
		for _, part := range row {
			family, _, _ := strings.Cut(part.Title, ": ")
			for _, tile := range part.Of {
				familyOf[tile.Name] = family
				seen++
				same(t, "nothing is being picked", tile.On, false)
			}
			tiles += len(part.Of)
		}
		if tiles == 0 || tiles > 4 {
			t.Errorf("%d gemstones in a row", tiles)
		}
	}
	same(t, "each once", len(familyOf) == seen && seen == len(d.Stones.Gemstones()), true)
	same(t, "enough of them", seen >= 60, true)
	same(t, "ruby's family", familyOf["Ruby"], familyOf["Blue sapphire"])
	last := all[len(all)-3:]
	for i, kind := range []string{"Opal", "Amber", "Cubic zirconia"} {
		same(t, kind+"'s family", familyOf[kind], last[i].Name)
	}
	same(t, "what stands round it", d.Head(), atlas.Head{Subject: int(Gemstones), Title: "Gemstones", Kind: "Measured", Credit: "Names: Wikipedia, CC BY-SA 4.0. Each photograph is credited on its stone's page."})
}

// FR-020: two small families share a row and one longer than a row has another, numbered.
func TestHowFamiliesShareRows(t *testing.T) {
	t.Parallel()
	d := opened()
	of := func(n int, family string) (out []gems.Stone) {
		for i := range n {
			id := family + string(rune('a'+i))
			out = append(out, gems.Stone{ID: id, Name: id, Gem: true, Species: true, Kind: gems.Mineral, Family: family})
		}
		return out
	}
	d.Stones = gems.New(slices.Concat(of(1, "A"), of(3, "B"), of(5, "C")))
	var rows []string
	for _, row := range d.TheFamilies().Rows {
		var parts []string
		for _, p := range row {
			parts = append(parts, p.Title)
		}
		rows = append(rows, strings.Join(parts, " | "))
	}
	same(t, "the rows", strings.Join(rows, "\n"), "A | B\nC\nC: 2 of 2")
}

// FR-021: given a stone with no photograph, its crystal system's cell is shown and said to
// be; one with neither has the word for what it is; no page shows another stone's picture.
func TestWhatIsShownWithoutAPhotograph(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, s := range d.Stones.Gemstones() {
		d.OpenGemstone(s.ID)
		page := d.TheGemstone()
		same(t, s.ID+"'s picture", page.Key, s.ID)
		same(t, s.ID+" has one", page.Photographed, s.Picture != nil)
		if s.Picture != nil {
			holds(t, page.Credit, s.Picture.Maker, s.Picture.Licence)
		} else {
			holds(t, page.Credit, "No photograph of it is held.")
			same(t, "one of the two", page.Crystal.Crystal, page.Word == "")
		}
	}
	jet := *d.Stones.Stone("jet")
	jet.Picture = nil
	diamond := *d.Stones.Stone("diamond")
	diamond.Picture = nil
	d.Stones = gems.New([]gems.Stone{jet, diamond})
	d.OpenGemstone("jet")
	same(t, "jet", d.TheGemstone().Word, "organic")
	holds(t, d.TheGemstone().Credit, "This is what it is.")
	d.OpenGemstone("diamond")
	holds(t, d.TheGemstone().Credit, "This is a cell of its crystal system.")
	same(t, "a list's", d.TheFront().Gemstones.Of[0], Likeness{})
	same(t, "the minerals' tile", d.TheFront().Minerals, MineralsTile{})
}

// FR-022: emerald's page has the figures of the approved drawing; it is a variety of beryl.
func TestEmeraldsPage(t *testing.T) {
	t.Parallel()
	d, page := gemstone("emerald")
	var rows []string
	for _, r := range page.Rows {
		rows = append(rows, r.Label+" ("+r.Note+"): "+r.Value)
	}
	same(t, "its figures", strings.Join(rows, "; "), "Crystal system (): Hexagonal; Hardness (Mohs): 7.5 to 8; Specific gravity (): about 2.76; Index (two of them): 1.564 to 1.602; Birefringence (): 0.0040 to 0.0070; Dispersion (B to G, of beryl): 0.014")
	same(t, "what it is", page.What, "A variety of beryl")
	same(t, "its formula", page.Formula.Value, "Be₃Al₂(SiO₃)₆")
	same(t, "what it is made of", page.Mineral, "Beryl")
	same(t, "its article", d.Article(), "Emerald")
	same(t, "its colour is told", strings.Contains(strings.Join(page.Words, " "), "chromium"), true)
	holds(t, page.Note, "cannot show a stone's true colour")
	holds(t, d.Head().Credit, "Wikipedia, CC BY-SA 4.0", "Dispersion: G. F. Herbert Smith, 1919")
	same(t, "notes are about", d.Write().Title, "Emerald")
}

// FR-022: opal is a mineraloid and names no crystal system; a rock whose source names none
// has no row for one and what is not held is not known.
func TestStonesThatAreNoCrystals(t *testing.T) {
	t.Parallel()
	_, opal := gemstone("opal")
	same(t, "what opal is", opal.What, "A mineraloid")
	same(t, "its system", told(t, opal.Rows, "Crystal system").Value, "none: amorphous")
	same(t, "a mineral", opal.Mineral, "")
	_, lapis := gemstone("lapis-lazuli")
	same(t, "what lapis lazuli is", lapis.What, "A rock")
	same(t, "its first figure", lapis.Rows[0].Label, "Hardness")
	same(t, "not held", lapis.Formula.Value, gems.NotKnown)
	same(t, "what it is made of", lapis.Mineral, "Lazurite")
}

// FR-022: what gives a stone its colour is said to be not known where it is, never for one
// that has none.
func TestWhatIsSaidOfTheColour(t *testing.T) {
	t.Parallel()
	const unknown = "What gives it its own: not known."
	d := opened()
	coloured := gems.Stone{ID: "a", Name: "A", Gem: true, Kind: gems.Mineral, Colours: []gems.Colour{gems.Red}}
	clear := gems.Stone{ID: "b", Name: "B", Gem: true, Kind: gems.Mineral, Colours: []gems.Colour{gems.Colourless}}
	d.Stones = gems.New([]gems.Stone{coloured, clear})
	d.OpenGemstone("a")
	same(t, "a red one", strings.Contains(d.TheGemstone().Note, unknown), true)
	d.OpenGemstone("b")
	same(t, "a colourless one", strings.Contains(d.TheGemstone().Note, unknown), false)
	same(t, "its system", told(t, d.TheGemstone().Rows, "Crystal system").Value, gems.NotKnown)
}

// FR-022: the colours and the lustre are told in one line, whosever they are; also in fewer
// words where that is long.
func TestHowAStoneLooks(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, c := range []struct{ colour, lustre, of, look, brief string }{
		{"Red", "Vitreous", "", "Red; vitreous lustre", "Red; vitreous lustre"},
		{"Red, more or less", "Vitreous, greasy", "corundum", "Red, more or less (of corundum); lustre vitreous, greasy (of corundum)", "Red; lustre vitreous, greasy (of corundum)"},
		{"Various", "", "", "Colours: various", "Red"},
		{"", "Pearly", "opal", "Pearly lustre (of opal)", "Red; pearly lustre (of opal)"},
	} {
		s := gems.Stone{ID: "a", Name: "A", Gem: true, Kind: gems.Mineral, Colours: []gems.Colour{gems.Red}}
		if c.colour != "" {
			s.Words[gems.Colouring] = gems.Said{Text: c.colour, Of: c.of}
		}
		if c.lustre != "" {
			s.Words[gems.Lustre] = gems.Said{Text: c.lustre, Of: c.of}
		}
		d.Stones = gems.New([]gems.Stone{s})
		d.OpenGemstone("a")
		same(t, "in full", d.TheGemstone().Look, c.look)
		same(t, "in brief", d.TheGemstone().Brief, c.brief)
	}
}

// FR-022: the arrows go to the gemstones before and after, round from the last to the
// first; elsewhere they go nowhere.
func TestTheGemstonesBeforeAndAfter(t *testing.T) {
	t.Parallel()
	d, first := gemstone("emerald")
	before, after := d.Stones.Beside("emerald")
	d.Move(1)
	same(t, "after", d.TheGemstone().Name, after.Name)
	d.Move(-1)
	d.Move(-1)
	same(t, "before", d.TheGemstone().Name, before.Name)
	for range d.Stones.Gemstones() {
		d.Move(1)
	}
	same(t, "all the way round", d.TheGemstone().Name, before.Name)
	same(t, "another than the first", first.Name == before.Name, false)
	d.SeeGemstones(RankedGemstones)
	d.Move(1)
	same(t, "on a list", d.Page().Gemstones.Stone, before.ID)
}

// FR-024: a range has both its ends: beryl's hardness is 7.5 to 8.
func TestARangeHasBothEnds(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeMineral("beryl")
	holds(t, told(t, d.TheMineral().Rows, "Hardness").Value, "7.5 to 8")
}

// FR-025: a figure that is the mineral's says so beside it, for every gemstone, on its page
// and among all its figures.
func TestWhoseAFigureIs(t *testing.T) {
	t.Parallel()
	d := opened()
	marked := 0
	for _, s := range d.Stones.Gemstones() {
		d.OpenGemstone(s.ID)
		page, sheet := d.TheGemstone(), d.TheGemstoneFigures()
		for f := range gems.Fields {
			held := s.Figures[f]
			if !held.Known() || held.Of == "" {
				continue
			}
			marked++
			whose := "of " + gems.Within(held.Of)
			holds(t, told(t, page.Rows, f.String()).Note, whose)
			for _, g := range sheet.Groups {
				for _, r := range g.Rows {
					if r.Label == f.String() {
						holds(t, r.Note, whose)
					}
				}
			}
		}
	}
	same(t, "some are", marked > 0, true)
}

// FR-029: given a source that contradicts itself, only what agrees is shown and what was
// left out is told: emerald's indices with no ray named, moissanite's without 2.967.
func TestWhatIsLeftOut(t *testing.T) {
	t.Parallel()
	d, page := gemstone("emerald")
	value := told(t, page.Rows, "Index").Value
	same(t, "emerald's index", value, "1.564 to 1.602")
	for _, c := range []struct{ id, left string }{{"emerald", "ordinary"}, {"moissanite", "2.967"}} {
		d.OpenGemstone(c.id)
		said := told(t, d.TheGemstone().Rows, "Index")
		same(t, c.id+" on its page", strings.Contains(said.Value+said.Note, c.left), false)
		for _, g := range d.TheGemstoneFigures().Groups {
			for _, r := range g.Rows {
				if r.Label != "Index" {
					continue
				}
				shown, left, _ := strings.Cut(r.Value, ". Left out: ")
				same(t, c.id+" shown", strings.Contains(shown, c.left), false)
				holds(t, left, c.left)
			}
		}
	}
	var behind string
	for _, b := range d.Figures().Body {
		behind += b.Text + "\n"
	}
	holds(t, behind, "Left out of its index: ", "2.967")
}

// FR-003, FR-004: About these figures names each stone's article with its revision and each
// photograph's file, where it is kept, its maker and its licence.
func TestTheStonesAndTheirPhotographsAreNamed(t *testing.T) {
	t.Parallel()
	d := opened()
	for subject, all := range map[Subject][]*gems.Stone{Gemstones: d.Stones.Gemstones(), Minerals: d.Stones.Minerals()} {
		d.Show(subject)
		var words []string
		for _, b := range d.Figures().Body {
			words = append(words, b.Text)
		}
		holds(t, strings.Join(words, "\n"), "CC BY-SA 4.0", "G. F. Herbert Smith, Gem-Stones, 1919", "an order and not equal")
		for _, s := range all {
			at := slices.IndexFunc(words, func(w string) bool { return strings.HasPrefix(w, s.Name+": "+s.Article+", revision ") })
			if at < 0 {
				t.Errorf("%s is not named", s.ID)
				continue
			}
			if p := s.Picture; p != nil {
				holds(t, words[at], p.File, p.Maker, p.Licence, "Photograph: ")
			}
			for _, w := range s.Words {
				if w.Left != "" {
					holds(t, words[at], w.Left)
				}
			}
		}
	}
	same(t, "one kept elsewhere", KeptAt("https://www.si.edu/object/a:b"), "www.si.edu/object/a:b")
	same(t, "an address that is none", KeptAt("://"), "Wikimedia Commons")
}
