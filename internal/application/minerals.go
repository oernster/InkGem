package application

import (
	"cmp"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"

	"inkgem/internal/domain/gems"
)

// MineralsView is a page of the minerals. What is kept has its number, so a new one goes at
// the end.
type MineralsView int

const (
	AllMinerals MineralsView = iota
	OneMineral
	MineralFigures
	mineralsViews
)

// MineralsAt is where the reader is among the minerals. What is kept has the names of its
// fields, so a new one is added and none is renamed.
type MineralsAt struct {
	View MineralsView
	// Mineral is the ID of the one last looked at, First that of the gemstone its page
	// shows first; empty for the first there is.
	Mineral, First string
	// BySystem lists them by their crystal systems and not by name.
	BySystem bool
}

// tileMineral is the stone on the subject's tile, as the approved front page has it.
const tileMineral = "aquamarine"

// MineralsTile is what the subject's tile shows.
type MineralsTile struct{ Of Likeness }

func (d *Desk) mineralsTile() (t MineralsTile) {
	if s := d.Stones.Stone(tileMineral); s != nil {
		t.Of = d.gemstoneShown(s)
	}
	return t
}

// mineralsTopic is the desk as this subject uses it.
type mineralsTopic struct{ subject }

func (t mineralsTopic) Heading() string {
	if t.page.Minerals.View == AllMinerals {
		return Minerals.String()
	}
	return t.mineral().Name
}

func (t mineralsTopic) Basis() string { return measured }

func (t mineralsTopic) Credits() string {
	if t.page.Minerals.View == AllMinerals {
		return "Formulas and crystal systems: " + wikipedia + "."
	}
	return figuresCredit(t.mineral())
}

func (t mineralsTopic) Reading() string {
	if t.page.Minerals.View == OneMineral {
		return t.mineral().Article
	}
	return ""
}

func (t mineralsTopic) Mend(p *Page) {
	at := &p.Minerals
	if at.View < 0 || at.View >= mineralsViews {
		at.View = AllMinerals
	}
	if s := t.Stones.Stone(at.Mineral); s == nil || !s.Species {
		at.Mineral, at.View = "", AllMinerals
	}
	if !slices.ContainsFunc(t.Stones.GemstonesOf(at.Mineral), func(s *gems.Stone) bool { return s.ID == at.First }) {
		at.First = ""
	}
}

func (t mineralsTopic) Enter() { t.page.Minerals.View = AllMinerals }
func (t mineralsTopic) Lead()  { t.page.Minerals.View = AllMinerals }

// Step goes round the minerals in the order of their list.
func (t mineralsTopic) Step(n int) {
	at := &t.page.Minerals
	if at.View != OneMineral {
		return
	}
	all := t.minerals()
	i := slices.Index(all, t.mineral())
	at.Mineral, at.First = all[(i+n+len(all))%len(all)].ID, ""
}

func (t mineralsTopic) Called() string {
	switch t.page.Minerals.View {
	case OneMineral:
		return t.mineral().Name
	case MineralFigures:
		return "All figures: " + t.mineral().Name
	}
	return Minerals.String() + " " + byWhat[t.page.Minerals.BySystem]
}

func (t mineralsTopic) Matter() (atlas.Thing, bool) {
	if t.page.Minerals.View == AllMinerals {
		return atlas.Thing{}, false
	}
	s := t.mineral()
	return atlas.Thing{Key: "mineral/" + s.ID, Name: s.Name, Sort: "Mineral"}, true
}

func (t mineralsTopic) Entries() (all []atlas.Findable[Page]) {
	for _, s := range t.Stones.Minerals() {
		also := slices.Clone(s.Also)
		if s.Article != s.Name { // titanite is the article on sphene
			also = append(also, plainTitle(s.Article))
		}
		all = append(all, atlas.Findable[Page]{
			Name: s.Name, Under: noted("Minerals", s.Words[gems.Formula].Text), Also: also,
			Page: Page{Subject: Minerals, Minerals: MineralsAt{View: OneMineral, Mineral: s.ID}},
		})
	}
	return all
}

func (t mineralsTopic) Behind() (heading string, words []string) {
	return Minerals.String(), t.behindStones(t.Stones.Minerals())
}

// mineral is the one showing.
func (d *Desk) mineral() *gems.Stone { return d.Stones.Stone(d.page.Minerals.Mineral) }

// minerals are all of them in the order of the list.
func (d *Desk) minerals() []*gems.Stone {
	all := d.Stones.Minerals()
	if d.page.Minerals.BySystem {
		slices.SortStableFunc(all, func(a, b *gems.Stone) int { return cmp.Compare(d.systemOf(a), d.systemOf(b)) })
	}
	return all
}

// SeeMineral shows the mineral with an ID; it stays where it is for one there is none of.
func (d *Desk) SeeMineral(id string) {
	if s := d.Stones.Stone(id); s != nil && s.Species {
		d.page.Subject = Minerals
		at := &d.page.Minerals
		at.View, at.Mineral, at.First = OneMineral, id, ""
	}
}

// SeeMineralAt shows the one in place i of the atlas's stones, as the list numbers them.
func (d *Desk) SeeMineralAt(i int) { d.SeeMineral(d.Stones.Stones[i].ID) }

// SeeMinerals goes to one of the pages of the minerals; SortMinerals lists them the other way.
func (d *Desk) SeeMinerals(v MineralsView) { d.page.Subject, d.page.Minerals.View = Minerals, v }
func (d *Desk) SortMinerals()              { d.page.Minerals.BySystem = !d.page.Minerals.BySystem }

// ItsAtoms goes to how the mineral showing is built, RayInMineral to a ray in it. Each is a
// button only where there is one.
func (d *Desk) ItsAtoms() {
	s := d.mineral()
	d.OpenCrystalOf(s.Article, s.CrystalSystem())
}

func (d *Desk) RayInMineral() { d.LightIn(lightOf(d.mineral())) }

// mineralTiles is how many gemstones stand side by side on a mineral's page; where there are
// more the last place turns to the next of them.
const mineralTiles = 4

// MoreGemstones turns to the next of the gemstones of the mineral showing, round from the
// last to the first.
func (d *Desk) MoreGemstones() {
	all := d.Stones.GemstonesOf(d.page.Minerals.Mineral)
	if from := d.firstShown(all) + mineralTiles - 1; from < len(all) {
		d.page.Minerals.First = all[from].ID
	} else {
		d.page.Minerals.First = ""
	}
}

// firstShown is the place of the gemstone that the page shows first.
func (d *Desk) firstShown(all []*gems.Stone) int {
	return max(0, slices.IndexFunc(all, func(s *gems.Stone) bool { return s.ID == d.page.Minerals.First }))
}

// byWhat is how the list is ordered, by whether that is by system.
var byWhat = map[bool]string{false: "by name", true: "by system"}

// systemNamed is a stone's crystal system in short, as a list has it.
func (d *Desk) systemNamed(s *gems.Stone) string {
	if name := s.CrystalSystem(); name != "" {
		return sentence(name)
	}
	return cmp.Or(strings.ToLower(s.Words[gems.System].Text), gems.NotKnown)
}
