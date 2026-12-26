package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"

	"inkgem/internal/domain/gems"
)

// GemstonesView is a page of the gemstones. What is kept has its number, so a new one goes
// at the end.
type GemstonesView int

const (
	AllFamilies GemstonesView = iota
	OneGemstone
	GemstoneFigures
	SideBySide
	WhichChanges // asks which of those side by side another takes the place of
	WhichGoes    // asks which is taken away
	PickGemstone
	RankedGemstones
	gemstonesViews
)

// GemstonesAt is where the reader is among the gemstones. What is kept has the names of its
// fields, so a new one is added and none is renamed.
type GemstonesAt struct {
	View GemstonesView
	// Stone is the ID of the one last looked at.
	Stone string
	// Beside are the IDs of those side by side; an empty one is none. Place is the one
	// that another is being picked for.
	Beside [gems.MostBeside]string
	Place  int
	// By is the figure they are ranked by, Least that the least comes first.
	By    gems.Field
	Least bool
}

// besideOpens are those side by side at first, as the approved drawing has them.
var besideOpens = []string{"diamond", "ruby", "emerald", "tanzanite"}

// GemstonesTile is what the subject's tile shows.
type GemstonesTile struct{ Of [4]Likeness }

func (d *Desk) gemstonesTile() (t GemstonesTile) {
	for i, id := range [len(t.Of)]string{"ruby", "emerald", "sapphire-blue", "citrine"} {
		if s := d.Stones.Stone(id); s != nil {
			t.Of[i] = d.gemstoneShown(s)
		}
	}
	return t
}

// gemstonesTopic is the desk as this subject uses it.
type gemstonesTopic struct{ subject }

func (t gemstonesTopic) Heading() string {
	switch t.page.Gemstones.View {
	case OneGemstone, GemstoneFigures:
		return t.gemstone().Name
	case PickGemstone:
		return "Choose a gemstone"
	}
	return Gemstones.String()
}

func (t gemstonesTopic) Basis() string { return measured }

const namesCredit = "Names: Wikipedia, CC BY-SA 4.0. Each photograph is credited on its stone's page."

func (t gemstonesTopic) Credits() string {
	switch at := t.page.Gemstones; at.View {
	case OneGemstone, GemstoneFigures:
		return figuresCredit(t.gemstone())
	case SideBySide, WhichChanges, WhichGoes:
		return "Figures: Wikipedia, CC BY-SA 4.0. Dispersion and photographs: see About these figures."
	case RankedGemstones:
		return t.rankedCredit(at.By)
	}
	return namesCredit
}

func (t gemstonesTopic) Reading() string {
	if t.page.Gemstones.View == OneGemstone {
		return t.gemstone().Article
	}
	return ""
}

func (t gemstonesTopic) Mend(p *Page) {
	at := &p.Gemstones
	if at.View < 0 || at.View >= gemstonesViews {
		at.View = AllFamilies
	}
	if s := t.Stones.Stone(at.Stone); s == nil || !s.Gem {
		at.Stone = ""
	}
	if (at.View == OneGemstone || at.View == GemstoneFigures) && at.Stone == "" {
		at.View = AllFamilies
	}
	if kept := t.gemstonesAmong(at.Beside[:]); len(kept) >= gems.FewestBeside {
		at.setBeside(kept)
	} else {
		at.setBeside(t.gemstonesAmong(slices.Concat(kept, besideOpens)))
	}
	at.Place = max(0, min(at.Place, len(at.beside())))
	if at.By >= gems.Fields {
		at.By = gems.Hardness
	}
}

// gemstonesAmong are the IDs that are of gemstones, each once.
func (d *Desk) gemstonesAmong(ids []string) (out []string) {
	for _, id := range ids {
		if s := d.Stones.Stone(id); s != nil && s.Gem && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

// beside are the IDs of those side by side.
func (at *GemstonesAt) beside() (ids []string) {
	for _, id := range at.Beside {
		if id != "" {
			ids = append(ids, id)
		}
	}
	return ids
}

func (at *GemstonesAt) setBeside(ids []string) {
	at.Beside = [gems.MostBeside]string{}
	copy(at.Beside[:], ids)
}

func (t gemstonesTopic) Enter() { t.page.Gemstones.View = AllFamilies }
func (t gemstonesTopic) Lead()  { t.page.Gemstones.View = AllFamilies }

func (t gemstonesTopic) Step(n int) {
	at := &t.page.Gemstones
	if at.View != OneGemstone {
		return
	}
	before, after := t.Stones.Beside(at.Stone)
	if at.Stone = after.ID; n < 0 {
		at.Stone = before.ID
	}
}

func (t gemstonesTopic) Called() string {
	switch at := t.page.Gemstones; at.View {
	case OneGemstone:
		return t.gemstone().Name
	case GemstoneFigures:
		return "All figures: " + t.gemstone().Name
	case SideBySide, WhichChanges, WhichGoes:
		var names []string
		for _, id := range at.beside() {
			names = append(names, t.Stones.Stone(id).Name)
		}
		return "Side by side: " + strings.Join(names, ", ")
	case PickGemstone:
		return "Choose a gemstone"
	case RankedGemstones:
		return "Ranked: " + gems.Within(at.By.String())
	}
	return "Gemstones by family"
}

// Matter is the stone; the lists, those side by side and the ranking are about no one.
func (t gemstonesTopic) Matter() (atlas.Thing, bool) {
	if v := t.page.Gemstones.View; v != OneGemstone && v != GemstoneFigures {
		return atlas.Thing{}, false
	}
	s := t.gemstone()
	return atlas.Thing{Key: "gemstone/" + s.ID, Name: s.Name, Sort: "Gemstone"}, true
}

func (t gemstonesTopic) Entries() (all []atlas.Findable[Page]) {
	for _, s := range t.Stones.Gemstones() {
		all = append(all, atlas.Findable[Page]{
			Name: s.Name, Under: "Gemstones: " + t.Stones.Described(s), Also: s.Also,
			Page: Page{Subject: Gemstones, Gemstones: GemstonesAt{View: OneGemstone, Stone: s.ID}},
		})
	}
	return all
}

func (t gemstonesTopic) Behind() (heading string, words []string) {
	return Gemstones.String(), t.behindStones(t.Stones.Gemstones())
}

// gemstone is the one showing.
func (d *Desk) gemstone() *gems.Stone { return d.Stones.Stone(d.page.Gemstones.Stone) }

// OpenGemstone shows the gemstone with an ID; it stays where it is for one there is none of.
func (d *Desk) OpenGemstone(id string) {
	if s := d.Stones.Stone(id); s != nil && s.Gem {
		d.page.Subject = Gemstones
		d.page.Gemstones.View, d.page.Gemstones.Stone = OneGemstone, id
	}
}

// OpenStone shows the gemstone in place i of the atlas's stones, as the pages number them.
func (d *Desk) OpenStone(i int) { d.OpenGemstone(d.Stones.Stones[i].ID) }

// SeeGemstones goes to one of the pages of the gemstones.
func (d *Desk) SeeGemstones(v GemstonesView) { d.page.Subject, d.page.Gemstones.View = Gemstones, v }

// numbered is where a stone stands among the atlas's own.
func (d *Desk) numbered(s *gems.Stone) int {
	return slices.IndexFunc(d.Stones.Stones, func(o gems.Stone) bool { return o.ID == s.ID })
}
