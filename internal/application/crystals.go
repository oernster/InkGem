package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"

	"inkgem/internal/domain/crystals"
)

// CrystalsView is a page about crystals. What is kept has its number, so a new one goes at
// the end.
type CrystalsView int

const (
	SevenSystems CrystalsView = iota
	FourteenLattices
	AllStructures
	OneStructure
	// OneCell is the cell of a mineral's system, where no structure of it is held (FR-065).
	OneCell
	crystalsViews
)

// CrystalsAt is where the reader is among the crystals. What is kept has the names of its
// fields, so a new one is added and none is renamed.
type CrystalsAt struct {
	View CrystalsView
	// Structure is the key of the one last looked at, Corner that structures are seen from a
	// corner and not straight on, Single that one cell is drawn and not several.
	Structure      string
	Corner, Single bool
	// Mineral is the title of the article on the one whose System's cell is shown.
	Mineral, System string
}

// CrystalsTile is what the subject's tile shows.
type CrystalsTile struct{ Lattice crystals.Lattice }

func (d *Desk) crystalsTile() CrystalsTile {
	return CrystalsTile{crystals.Lattice{System: crystals.Cubic, Centring: crystals.FaceCentred}}
}

// crystalsTopic is the desk as this subject uses it.
type crystalsTopic struct{ subject }

const (
	symmetryCredit  = "Kinds of symmetry: Wikipedia, CC BY-SA 4.0. Not to scale."
	latticeCredit   = "The fourteen lattices: Wikipedia, CC BY-SA 4.0. Not to scale."
	recordsCredit   = "Each is from the source named on its page."
	builtCredit     = "Built from its edge and its symmetry. Figures: Wikipedia, CC BY-SA 4.0."
	crystalDatabase = "Crystallography Open Database"
)

func (t crystalsTopic) Basis() string {
	if v := t.page.Crystals.View; v == AllStructures || v == OneStructure {
		return measured
	}
	return schematic
}

func (t crystalsTopic) Credits() string {
	switch t.page.Crystals.View {
	case FourteenLattices:
		return latticeCredit
	case AllStructures:
		return recordsCredit
	case OneStructure:
		s := t.structure()
		if s.Record == "" {
			return builtCredit
		}
		return publishedBy(s.Authors, true) + ", " + s.Year + ", " + crystalDatabase + " " + s.Record + ", public domain."
	}
	return symmetryCredit
}

func (t crystalsTopic) Reading() string {
	switch t.page.Crystals.View {
	case OneStructure:
		return t.structure().Pages[0]
	case OneCell:
		return t.page.Crystals.Mineral
	}
	return ""
}

func (t crystalsTopic) Mend(p *Page) {
	at := &p.Crystals
	if at.View < 0 || at.View >= crystalsViews {
		at.View = SevenSystems
	}
	if t.placeOf(at.Structure) < 0 {
		at.Structure = ""
	}
	if at.View == OneStructure && at.Structure == "" {
		at.View = AllStructures
	}
	if at.View != OneCell {
		at.Mineral, at.System = "", ""
		return
	}
	switch of := t.Structures.For(at.Mineral, at.System); {
	case of.Structure != nil: // it has come to be held since
		at.View, at.Structure, at.Mineral, at.System = OneStructure, of.Structure.Key, "", ""
	case !of.Crystal || at.Mineral == "":
		at.View, at.Mineral, at.System = SevenSystems, "", ""
	}
}

func (t crystalsTopic) Enter() { t.page.Crystals.View = SevenSystems }

// Lead goes to the list of the structures, which is the list of this subject.
func (t crystalsTopic) Lead() { t.page.Crystals.View = AllStructures }

func (t crystalsTopic) Step(n int) {
	at := &t.page.Crystals
	if at.View != OneStructure {
		return
	}
	if i := t.placeOf(at.Structure) + n; i >= 0 && i < len(t.Structures.Structures) {
		at.Structure = t.Structures.Structures[i].Key
	}
}

const (
	systemsTitle    = "Seven crystal systems"
	latticesTitle   = "Fourteen ways to repeat in space"
	structuresTitle = "Where the atoms stand"
)

func (t crystalsTopic) Called() string {
	switch t.page.Crystals.View {
	case FourteenLattices:
		return latticesTitle
	case AllStructures:
		return structuresTitle
	case OneStructure:
		return t.structure().Name
	case OneCell:
		return plainTitle(t.page.Crystals.Mineral)
	}
	return systemsTitle
}

func (t crystalsTopic) Matter() (atlas.Thing, bool) {
	if t.page.Crystals.View != OneStructure {
		return atlas.Thing{}, false
	}
	s := t.structure()
	return atlas.Thing{Key: "structure/" + s.Key, Name: s.Name, Sort: "Crystal structure"}, true
}

func (t crystalsTopic) Entries() (all []atlas.Findable[Page]) {
	for _, s := range t.Structures.Structures {
		all = append(all, atlas.Findable[Page]{
			Name: s.Name, Under: "Crystals: where its atoms stand", Also: s.Pages,
			Page: Page{Subject: Crystals, Crystals: CrystalsAt{View: OneStructure, Structure: s.Key}},
		})
	}
	return all
}

func (t crystalsTopic) Behind() (heading string, words []string) {
	words = []string{
		"The seven systems and the fourteen lattices are as Wikipedia's articles have them, under CC BY-SA 4.0. Their cells are drawn to show the rule and are of no one mineral.",
		"Where the atoms stand is from files of the " + crystalDatabase + " that are in the public domain by their own notice.",
		"The density of each cell is worked out here from its edges and its atoms. A structure is shown only where that is no more than 1.5% outside the range that Wikipedia gives for its mineral.",
		"A record is of one crystal, as warm as it was when it was measured. The balls show places, not sizes. A place that is less than half full is not drawn; one that several elements share shows the one there is most of.",
	}
	for _, s := range t.Structures.Structures {
		if s.Record == "" {
			words = append(words, s.Name+": built from the edge that Wikipedia gives and its symmetry, which leaves no place free.")
			continue
		}
		words = append(words, s.Name+": "+publishedBy(s.Authors, false)+", "+s.Year+"; "+crystalDatabase+" "+s.Record+".")
	}
	return Crystals.String(), words
}

// placeOf is where a structure stands among them all by its key; -1 for none.
func (d *Desk) placeOf(key string) int {
	return slices.IndexFunc(d.Structures.Structures, func(s crystals.Structure) bool { return s.Key == key })
}

// structure is the one showing.
func (d *Desk) structure() *crystals.Structure {
	return &d.Structures.Structures[d.placeOf(d.page.Crystals.Structure)]
}

// TheSevenSystems, TheFourteenLattices and EveryStructure go to those pages.
func (d *Desk) TheSevenSystems()     { d.page.Crystals.View = SevenSystems }
func (d *Desk) TheFourteenLattices() { d.page.Crystals.View = FourteenLattices }
func (d *Desk) EveryStructure()      { d.page.Crystals.View = AllStructures }

// OpenStructure shows the structure in place i of the list.
func (d *Desk) OpenStructure(i int) {
	d.page.Subject = Crystals
	d.page.Crystals.View, d.page.Crystals.Structure = OneStructure, d.Structures.Structures[i].Key
}

// OpenCrystalOf shows how the mineral an article is on is built: its structure, else the
// cell of its crystal system, as those words say (FR-065). It stays where it is for one
// that is no crystal, of which HasCrystal is false.
func (d *Desk) OpenCrystalOf(article, system string) {
	switch of := d.Structures.For(article, system); {
	case of.Structure != nil:
		d.OpenStructure(d.placeOf(of.Structure.Key))
	case of.Crystal:
		d.page.Subject = Crystals
		at := &d.page.Crystals
		at.View, at.Mineral, at.System = OneCell, article, system
	}
}

// HasCrystal says that OpenCrystalOf has something to show.
func (d *Desk) HasCrystal(article, system string) bool {
	return d.Structures.For(article, system).Crystal
}

// SeeFromCorner looks at structures from a corner or straight on.
func (d *Desk) SeeFromCorner(corner bool) { d.page.Crystals.Corner = corner }

// AnotherSize draws one cell where several are and several where there is one.
func (d *Desk) AnotherSize() { d.page.Crystals.Single = !d.page.Crystals.Single }

// OpenMineral goes to the page of the mineral whose crystal is showing, where the atlas
// has one.
func (d *Desk) OpenMineral() { _, d.page = mineralAmong(d.Things(), d.mineralsShown(), d.page) }

// mineralsShown are the titles of the articles on what is showing.
func (d *Desk) mineralsShown() []string {
	if d.page.Crystals.View == OneCell {
		return []string{plainTitle(d.page.Crystals.Mineral)}
	}
	s := d.structure()
	return append([]string{s.Name}, s.Pages...)
}

// mineralAmong is the first of some minerals that a search finds by its name, else by
// another of its names, with on gone to its page; it has no name where there is none and on
// stays as it is.
func mineralAmong(all []atlas.Findable[Page], called []string, on Page) (string, Page) {
	for _, names := range []func(f atlas.Findable[Page]) []string{
		func(f atlas.Findable[Page]) []string { return []string{f.Name} },
		func(f atlas.Findable[Page]) []string { return f.Also },
	} {
		for _, name := range called {
			for _, f := range all {
				if f.Page.Subject == Minerals && slices.ContainsFunc(names(f), func(n string) bool { return strings.EqualFold(n, name) }) {
					return f.Name, on.With(f.Page)
				}
			}
		}
	}
	return "", on
}

// plainTitle is an article's title without what tells it from another of that name.
func plainTitle(article string) string {
	name, _, _ := strings.Cut(article, " (")
	return name
}
