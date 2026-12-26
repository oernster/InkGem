package application

import (
	"cmp"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"

	"inkgem/internal/domain/crystals"
	"inkgem/internal/domain/gems"
)

// MineralRow is a mineral with its gemstones (FR-030). None is what is said where it has
// none.
type MineralRow struct {
	At                    int
	Name, Formula, System string
	Gemstones             []string
	None                  string
}

// MineralsPage is the list of them. Order is the button that sorts it the other way and
// says how it stands; Chosen the row of the one last looked at.
type MineralsPage struct {
	Rows   []MineralRow
	Order  string
	Chosen int
}

// TheMinerals is that page.
func (d *Desk) TheMinerals() MineralsPage {
	page := MineralsPage{Order: sentence(byWhat[d.page.Minerals.BySystem])}
	for i, s := range d.minerals() {
		if s.ID == d.page.Minerals.Mineral {
			page.Chosen = i
		}
		row := MineralRow{At: d.numbered(s), Name: s.Name, Formula: d.worded(s, gems.Formula).Value, System: d.systemNamed(s)}
		for _, g := range d.Stones.GemstonesOf(s.ID) {
			row.Gemstones = append(row.Gemstones, gems.Within(g.Name))
		}
		if len(row.Gemstones) == 0 {
			row.None = d.whyNone(s)
		}
		page.Rows = append(page.Rows, row)
	}
	return page
}

// systemOf is where a stone's crystal system stands among the seven; after them for none.
func (d *Desk) systemOf(s *gems.Stone) crystals.System {
	if of, ok := crystals.SystemOf(s.CrystalSystem()); ok {
		return of
	}
	return crystals.Systems
}

// whyNone says why a mineral with no gemstones is here: one made of the same as a gemstone's
// mineral explains that (FR-030).
func (d *Desk) whyNone(s *gems.Stone) string {
	const none = "none"
	for _, o := range d.Stones.Minerals() {
		formula := o.Words[gems.Formula].Text
		if o != s && formula != "" && formula == s.Words[gems.Formula].Text && len(d.Stones.GemstonesOf(o.ID)) > 0 {
			return none + ": it explains " + gems.Within(o.Name)
		}
	}
	return none
}

// MineralPage is one mineral (FR-031).
type MineralPage struct {
	Likeness
	Name, Credit, Class string
	Formula             atlas.Row
	Rows                []atlas.Row
	// Words are whole passages, the first Must of which stand on the page before those
	// that do where there is room.
	Words []string
	Must  int
	// Gemstones are those showing; None is said where there are none and More where there
	// are others, on the place that turns to them.
	Gemstones  []GemstoneTile
	None, More string
	// Built is the button to its crystal; empty for one that is none. Light says that its
	// index was measured over the colours.
	Built string
	Light bool
}

// mineralWords are the rows of a mineral's page before its figures; its class stands by its
// formula.
var mineralWords = []gems.Word{gems.SpaceGroup, gems.Habit, gems.Cleavage, gems.Fracture, gems.Lustre, gems.Streak}

// TheMineral is that page.
func (d *Desk) TheMineral() MineralPage {
	s := d.mineral()
	page := MineralPage{
		Likeness: d.mineralShown(s), Name: s.Name, Class: s.Words[gems.Class].Text, Formula: d.worded(s, gems.Formula),
		Words: passagesOf(s), Must: len(passages(s.What)), Light: d.isLit(lightOf(s)),
	}
	page.Credit = pictureCredit(s, page.Likeness)
	if page.Class == "" {
		page.Class = "Class: " + gems.NotKnown
	}
	row, _ := d.systemRow(s)
	page.Rows = append(page.Rows, row)
	for _, w := range mineralWords {
		page.Rows = append(page.Rows, d.worded(s, w))
	}
	for f := range gems.Fields {
		page.Rows = append(page.Rows, d.figured(s, f))
	}
	switch {
	case page.Crystal.Structure != nil:
		page.Built = "Its atoms"
	case page.Crystal.Crystal:
		page.Built = "Its cell"
	}
	d.itsGemstones(&page, s)
	return page
}

func (d *Desk) itsGemstones(page *MineralPage, s *gems.Stone) {
	all := d.Stones.GemstonesOf(s.ID)
	if len(all) == 0 {
		page.None = sentence(d.whyNone(s)) + "."
	}
	if len(all) > mineralTiles {
		from := d.firstShown(all)
		to := min(from+mineralTiles-1, len(all))
		page.More = "The first ones"
		if left := len(all) - to; left > 0 {
			page.More = howMany(left, "more", "more")
		}
		all = all[from:to]
	}
	for _, g := range all {
		page.Gemstones = append(page.Gemstones, d.gemstoneTile(g))
	}
}

// gemstonesOf are the minerals of the gemstones of a system by their names in a sentence:
// those whose structures are held first, in the order of those, then the others in the
// atlas's (FR-060). A thing that only people make is passed over.
func (d *Desk) gemstonesOf(s crystals.System) (names []string) {
	var of []*gems.Stone
	for _, g := range d.Stones.Gemstones() {
		m := d.mineralOf(g)
		if g.Kind != gems.Made && g.Kind != gems.Rock && m != nil && d.systemOf(m) == s && !slices.Contains(of, m) {
			of = append(of, m)
		}
	}
	slices.SortStableFunc(of, func(a, b *gems.Stone) int { return cmp.Compare(d.builtAt(a), d.builtAt(b)) })
	for _, m := range of {
		names = append(names, strings.ToLower(m.Name))
	}
	return names
}

// builtAt is the place of a mineral's structure among those held; after them for none.
func (d *Desk) builtAt(s *gems.Stone) int {
	if of, ok := d.Structures.Of(s.Article); ok {
		return d.placeOf(of.Key)
	}
	return len(d.Structures.Structures)
}
