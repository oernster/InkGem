package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"

	. "inkgem/internal/application"
	"inkgem/internal/domain/crystals"
	"inkgem/internal/domain/gems"
)

// mineral is the page of one of them.
func mineral(id string) (desk, MineralPage) {
	d := opened()
	d.SeeMineral(id)
	return d, d.TheMineral()
}

// FR-030: each mineral has its formula, its crystal system and its gemstones; beryl's row
// names emerald and aquamarine; diamond and graphite are both C, which is why graphite is
// there.
func TestTheMineralsPage(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Minerals)
	of := d.TheMinerals()
	rows := map[string]MineralRow{}
	for i, r := range of.Rows {
		rows[r.Name] = r
		if r.Formula == "" || r.System == "" || (len(r.Gemstones) == 0) == (r.None == "") {
			t.Errorf("a row that says too little: %+v", r)
		}
		if i > 0 && r.Name < of.Rows[i-1].Name {
			t.Errorf("%s stands after %s", r.Name, of.Rows[i-1].Name)
		}
		same(t, "where it opens", d.Stones.Stones[r.At].Name, r.Name)
	}
	same(t, "beryl's", slices.Contains(rows["Beryl"].Gemstones, "emerald") && slices.Contains(rows["Beryl"].Gemstones, "aquamarine"), true)
	same(t, "diamond", rows["Diamond"].Formula, "C")
	same(t, "graphite", rows["Graphite"].Formula, "C")
	same(t, "why it is here", rows["Graphite"].None, "none: it explains diamond")
	same(t, "how it stands", of.Order, "By name")
	same(t, "what stands round it", d.Head(), atlas.Head{Subject: int(Minerals), Title: "Minerals", Kind: "Measured", Credit: "Formulas and crystal systems: Wikipedia, CC BY-SA 4.0."})
	same(t, "an article", d.Article(), "")
}

// FR-030: the list stands by crystal system too, one system after another; it turns to the
// mineral last looked at and the arrows go in its order.
func TestTheMineralsBySystem(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeMineral("quartz")
	d.First()
	d.SortMinerals()
	of := d.TheMinerals()
	same(t, "how it stands", of.Order, "By system")
	same(t, "the one last seen", of.Rows[of.Chosen].Name, "Quartz")
	var systems []string
	for _, r := range of.Rows {
		if n := len(systems); n == 0 || systems[n-1] != r.System {
			systems = append(systems, r.System)
		}
	}
	for i := range crystals.Systems {
		same(t, "one after another", systems[i], crystals.System(i).String())
	}
	d.SeeMineral("quartz")
	d.Move(1)
	same(t, "the next", d.TheMineral().Name, of.Rows[(of.Chosen+1)%len(of.Rows)].Name)
	d.Move(-1)
	d.Move(-1)
	same(t, "the one before", d.TheMineral().Name, of.Rows[(of.Chosen+len(of.Rows)-1)%len(of.Rows)].Name)
	d.SeeMinerals(MineralFigures)
	d.Move(1)
	same(t, "elsewhere they go nowhere", d.Page().Minerals.View, MineralFigures)
}

// FR-031: corundum's page has all of its figures; it leads to ruby, to its structure and to
// its measured index.
func TestCorundumsPage(t *testing.T) {
	t.Parallel()
	d, page := mineral("corundum")
	var labels []string
	for _, r := range page.Rows {
		labels = append(labels, r.Label)
	}
	same(t, "its figures", strings.Join(labels, ", "), "Crystal system, Space group, Habit, Cleavage, Fracture, Lustre, Streak, Hardness, Specific gravity, Index, Birefringence, Dispersion")
	same(t, "its formula", page.Formula.Value, "Al₂O₃")
	same(t, "its class", page.Class, "Oxide mineral, hematite group")
	same(t, "its words", len(page.Words) > 0 && page.Must > 0, true)
	same(t, "its article", d.Article(), "Corundum")
	same(t, "its title", d.Head().Title, "Corundum")
	holds(t, d.Head().Credit, "Figures and words: Wikipedia, CC BY-SA 4.0.", "Dispersion: G. F. Herbert Smith, 1919.")
	same(t, "notes are about", d.Write().Title, "Corundum")
	same(t, "ruby is there", page.Gemstones[0].Name, "Ruby")
	d.OpenStone(page.Gemstones[0].At)
	same(t, "and opens", d.TheGemstone().Name, "Ruby")

	d.SeeMineralAt(d.at(t, "corundum"))
	same(t, "the button to its atoms", page.Built, "Its atoms")
	d.ItsAtoms()
	same(t, "its structure", d.TheCrystal().Name, "Corundum")
	d.SeeMineral("corundum")
	same(t, "the button to its light", page.Light, true)
	d.RayInMineral()
	same(t, "its index", d.Page().Subject, Light)
	same(t, "of corundum", d.TheLight().Stone, "Corundum")
}

// FR-031: where no structure is held the button leads to the cell of the system; what is no
// crystal has none; what is not held is not known.
func TestMineralsWithLess(t *testing.T) {
	t.Parallel()
	d, page := mineral("turquoise")
	same(t, "turquoise's button", page.Built, "Its cell")
	same(t, "its space group", told(t, page.Rows, "Space group").Value, gems.NotKnown)
	d.ItsAtoms()
	same(t, "its cell", d.TheCrystal().System, crystals.Triclinic)
	bare := gems.Stone{ID: "a", Name: "A", Species: true, Kind: gems.Mineral}
	d.Stones = gems.New([]gems.Stone{bare, {ID: "b", Name: "B", Species: true, Kind: gems.Mineral, Words: [gems.Words]gems.Said{gems.System: {Text: "Amorphous"}}}})
	d.SeeMineral("a")
	page = d.TheMineral()
	same(t, "with nothing held", page.Built, "")
	same(t, "its class", page.Class, "Class: not known")
	same(t, "its gemstones", page.None, "None.")
	d.SeeMinerals(AllMinerals)
	same(t, "its system", d.TheMinerals().Rows[0].System, gems.NotKnown)
	same(t, "one that is none", d.TheMinerals().Rows[1].System, "amorphous")
	d.SortMinerals()
	same(t, "in their order still", d.TheMinerals().Rows[0].Name, "A")
}

// FR-031: each of a mineral's gemstones comes to be shown, four places at a time, whatever
// their number.
func TestEachGemstoneOfAMineralIsShown(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, s := range d.Stones.Minerals() {
		d.SeeMineral(s.ID)
		all, seen := d.Stones.GemstonesOf(s.ID), map[string]bool{}
		for range all {
			page := d.TheMineral()
			places := len(page.Gemstones)
			if page.More != "" {
				places++
			}
			if len(page.Gemstones) == 0 || places > 4 {
				t.Fatalf("%s: %d places", s.ID, places)
			}
			for _, g := range page.Gemstones {
				seen[g.Name] = true
			}
			d.MoreGemstones()
		}
		same(t, s.ID+"'s gemstones", len(seen), len(all))
	}
	d.SeeMineral("beryl")
	first, n := d.TheMineral(), len(d.Stones.GemstonesOf("beryl"))
	for ; d.TheMineral().More != "The first ones"; n -= 3 {
		if n < 0 {
			t.Fatal("the last ones never come")
		}
		d.MoreGemstones()
	}
	d.MoreGemstones()
	same(t, "after the last the first", d.TheMineral().Gemstones[0], first.Gemstones[0])
}

// FR-032: jadeite and nephrite are two gemstones of two minerals, each with its own
// figures; jade is no stone and Find has both for it.
func TestTheTwoJades(t *testing.T) {
	t.Parallel()
	d, jadeite := gemstone("jadeite")
	d.OpenGemstone("nephrite")
	nephrite := d.TheGemstone()
	same(t, "of the same", jadeite.Mineral == nephrite.Mineral, false)
	same(t, "as heavy", told(t, jadeite.Rows, "Specific gravity").Value == told(t, nephrite.Rows, "Specific gravity").Value, false)
	for _, s := range d.Stones.Stones {
		same(t, "a stone called jade", s.Name == "Jade", false)
	}
	var found []string
	for _, r := range d.Find("jade").Rows {
		if strings.HasPrefix(r.Under, "Gemstones") {
			found = append(found, r.Name)
		}
	}
	same(t, "what Find has first", strings.Join(found[:2], " "), "Jadeite Nephrite")
}

// FR-006: given a mineral that is there no longer, the list is shown; a gemstone that is
// not its own gives way to its first. Each page has a name of its own.
func TestAPlaceAmongTheMineralsIsMended(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		kept, want MineralsAt
		name       string
	}{
		{MineralsAt{View: 99, BySystem: true}, MineralsAt{BySystem: true}, "Minerals by system"},
		{MineralsAt{View: OneMineral, Mineral: "gone"}, MineralsAt{}, "Minerals by name"},
		{MineralsAt{View: OneMineral, Mineral: "ruby"}, MineralsAt{}, "Minerals by name"},
		{MineralsAt{View: OneMineral, Mineral: "beryl", First: "ruby"}, MineralsAt{View: OneMineral, Mineral: "beryl"}, "Beryl"},
		{MineralsAt{View: MineralFigures, Mineral: "beryl", First: "emerald"}, MineralsAt{View: MineralFigures, Mineral: "beryl", First: "emerald"}, "All figures: Beryl"},
	} {
		d := opened(Page{Subject: Minerals, Minerals: c.kept})
		d.Return(0)
		same(t, "mended", d.Page().Minerals, c.want)
		d.Keep()
		rows, _ := d.Bookmarks()
		same(t, "its name", rows[0].Name, c.name)
	}
	d := opened()
	d.SeeMineral("gone")
	d.SeeMineral("ruby")
	same(t, "what is no mineral", d.Page().Subject, Front)
}
