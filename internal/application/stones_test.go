package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/passage"

	. "inkgem/internal/application"
	"inkgem/internal/domain/crystals"
	"inkgem/internal/domain/gems"
)

// rowsOf are the rows of all the parts of a page of figures.
func rowsOf(of SheetPage) (labels, values []string) {
	for _, g := range of.Groups {
		for _, r := range g.Rows {
			labels, values = append(labels, r.Label), append(values, r.Value)
		}
	}
	return labels, values
}

// FR-023: given any stone, all its figures has every figure and every word held of it, each
// case of a figure included: as many as the data has.
func TestAllItsFigures(t *testing.T) {
	t.Parallel()
	d := opened()
	check := func(s *gems.Stone, of SheetPage) {
		t.Helper()
		labels, values := rowsOf(of)
		value := func(label string) string {
			if i := slices.Index(labels, label); i >= 0 {
				return values[i]
			}
			return gems.NotKnown
		}
		held, shown := 0, 0
		for f := range gems.Fields {
			if s.Figures[f].Known() {
				held++
			}
			if !strings.HasPrefix(value(f.String()), gems.NotKnown) && !strings.HasPrefix(value(f.String()), gems.None) {
				shown++
			}
			for _, r := range s.Figures[f].Ranges {
				holds(t, value(f.String()), r.High.String(), r.Low.String())
			}
		}
		same(t, s.ID+"'s figures", shown, held)
		for w, said := range s.Words {
			if said.Text != "" {
				holds(t, value(gems.Word(w).String()), said.Text)
			}
		}
		all := strings.Join(values, "\n")
		for _, p := range []passage.Passage{s.What, s.Coloured, s.Formation, s.Places, s.Naming} {
			holds(t, all, p.Sentences...)
		}
		same(t, s.ID+"'s rays", slices.Contains(labels, "Rays inside"), s.Rays != gems.Untold)
		holds(t, value("Rays inside"), s.Rays.String())
	}
	for _, s := range d.Stones.Gemstones() {
		d.OpenGemstone(s.ID)
		d.SeeGemstones(GemstoneFigures)
		check(s, d.TheGemstoneFigures())
	}
	for _, s := range d.Stones.Minerals() {
		d.SeeMineral(s.ID)
		check(s, d.TheMineralFigures())
	}
}

// FR-023: the page says what a figure holds for, where one that is not its article's is from
// and leads back, to the mineral and to the light in the stone where there is any.
func TestWhereAllItsFiguresLead(t *testing.T) {
	t.Parallel()
	d, _ := gemstone("emerald")
	of := d.TheGemstoneFigures()
	same(t, "back", of.Back, "Emerald")
	same(t, "its mineral", of.Mineral, "Beryl")
	same(t, "its light", of.Light, false)
	for _, g := range of.Groups {
		for _, r := range g.Rows {
			if r.Label == "Dispersion" {
				same(t, "the lines it is between", r.Note, "B to G, of beryl")
				holds(t, r.Value, "From G. F. Herbert Smith, 1919")
			}
		}
	}
	d.OpenGemstone("diamond")
	of = d.TheGemstoneFigures()
	same(t, "a mineral's own", of.Mineral, "")
	same(t, "diamond's light", of.Light, true)
	d.ItsLight()
	same(t, "opens", d.TheLight().Stone, "Diamond")
}

// FR-023: strain that parts a ray is said; what no source tells and words that no article
// has are left out.
func TestWhatIsSaidOfTheRays(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Stones = gems.New([]gems.Stone{{ID: "a", Name: "A", Gem: true, Kind: gems.Mineral, Rays: gems.One, Strained: true}, {ID: "b", Name: "B", Gem: true, Kind: gems.Mineral}})
	d.OpenGemstone("a")
	_, values := rowsOf(d.TheGemstoneFigures())
	holds(t, strings.Join(values, "\n"), "one; strain in it often makes two")
	d.OpenGemstone("b")
	labels, _ := rowsOf(d.TheGemstoneFigures())
	same(t, "rays", slices.Contains(labels, "Rays inside"), false)
}

// FR-014: a mineral is found before its gemstones; a formula finds it; a group's name finds
// its gemstone; other names and what the other subjects have are found too.
func TestFindingStones(t *testing.T) {
	t.Parallel()
	d := opened()
	names := func(typed string) (out []string) {
		for _, r := range d.Find(typed).Rows {
			out = append(out, r.Name)
		}
		return out
	}
	beryl := d.Find("beryl").Rows
	same(t, "beryl first", beryl[0].Name, "Beryl")
	holds(t, beryl[0].Under, "Minerals", "Be₃Al₂(SiO₃)₆")
	for i, g := range d.Stones.GemstonesOf("beryl") {
		same(t, "then its gemstones", slices.Contains(names("beryl")[1:], g.Name), true)
		if i == 0 {
			d.Look(d.Find("beryl").Rows[0].At)
			same(t, "it opens", d.TheMineral().Name, "Beryl")
		}
	}
	same(t, "al2o3", names("al2o3")[0], "Corundum")
	same(t, "olivine", slices.Contains(names("olivine"), "Peridot"), true)
	same(t, "a name that a thing has once", len(names("quartz")), len(slices.Compact(slices.Clone(names("quartz")))))
	for typed, under := range map[string]string{"emerald": "Gemstones: a variety of beryl"} {
		same(t, typed, d.Find(typed).Rows[0].Under, under)
	}
}

// FR-062, FR-031: given any structure, its page leads to its mineral, which leads back to
// it; a mineral whose article has another name is found by that.
func TestEachStructureLeadsToItsMineral(t *testing.T) {
	t.Parallel()
	d := opened()
	led := 0
	for i, s := range d.Structures.Structures {
		d.OpenStructure(i)
		page := d.TheCrystal()
		has := slices.ContainsFunc(d.Stones.Minerals(), func(m *gems.Stone) bool { return slices.Contains(s.Pages, m.Article) })
		same(t, s.Name+" has a button", page.Mineral != "", has)
		if !has {
			continue
		}
		led++
		d.OpenMineral()
		same(t, "the subject", d.Page().Subject, Minerals)
		same(t, "its button", d.TheMineral().Built, "Its atoms")
		d.ItsAtoms()
		same(t, "and back", d.TheCrystal().Name, page.Name)
	}
	same(t, "most do", led > len(d.Structures.Structures)/2, true)
}

// FR-031, FR-065: given any mineral that is a crystal, its atoms or the cell of its system
// have a button that leads back to it, whatever its article is called. A group is drawn as
// one of its own, as olivine is as forsterite: there it leads to that one.
func TestEachMineralComesBackFromItsCrystal(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, m := range d.Stones.Minerals() {
		d.SeeMineral(m.ID)
		drawn := d.TheMineral().Crystal
		if d.TheMineral().Built == "" {
			continue
		}
		d.ItsAtoms()
		same(t, m.ID+"'s crystal", d.Page().Subject, Crystals)
		d.OpenMineral()
		same(t, m.ID+" from its crystal", d.Page().Subject, Minerals)
		if back := d.TheMineral(); back.Name != m.Name {
			same(t, m.ID+"'s atoms", drawn.Structure != nil && back.Crystal.Structure == drawn.Structure, true)
		}
	}
}

// FR-060: each system names minerals of the atlas's own gemstones that are of it, never what
// people make.
func TestTheGemstonesOfASystem(t *testing.T) {
	t.Parallel()
	d := opened()
	_, all := d.TheSystems()
	for _, c := range all {
		for _, name := range strings.Split(c.Gemstones, ", ") {
			i := slices.IndexFunc(d.Stones.Minerals(), func(m *gems.Stone) bool { return strings.EqualFold(m.Name, name) })
			if i < 0 {
				t.Errorf("%s: %q is no mineral", c.System, name)
				continue
			}
			m := d.Stones.Minerals()[i]
			of, _ := crystals.SystemOf(m.CrystalSystem())
			same(t, name+"'s system", of, c.System)
			same(t, name+" has gemstones", len(d.Stones.GemstonesOf(m.ID)) > 0, true)
		}
	}
}

// FR-040: the light in a stone stands under the ID of the stone: a key that is none of them
// is of nothing that the atlas has a page of.
func TestTheKeysOfTheLight(t *testing.T) {
	t.Parallel()
	d := opened()
	lit := 0
	for _, s := range d.Optics.Stones {
		if d.Stones.Stone(s.Key) != nil {
			lit++
			continue
		}
		d.LightIn(s.Key)
		for _, other := range d.Stones.Stones {
			same(t, s.Key+" is "+other.ID, strings.EqualFold(other.Name, d.TheLight().Stone), false)
		}
	}
	same(t, "some have a page", lit > 0, true)
	for _, s := range d.Stones.Gemstones() {
		d.OpenGemstone(s.ID)
		if d.TheGemstone().Light {
			d.ItsLight()
			same(t, s.ID+"'s light", d.Page().Subject, Light)
		}
	}
}
