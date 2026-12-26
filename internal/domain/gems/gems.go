// Package gems is what the atlas knows of gemstones and of the minerals they are
// made of (FR-020 to FR-032): what each is, its figures as their sources give them
// and whose they are. A figure that is not held is not known; it is never nought.
package gems

import (
	"slices"
	"strings"
	"unicode"

	"remarkablepro-common/domain/passage"
)

// Kind is what a stone is.
type Kind uint8

// The kinds.
const (
	Variety Kind = iota
	Mineral
	Group
	Rock
	Mineraloid
	Organic
	Made
	Kinds
)

var kinds = [Kinds]string{"a variety of ", "a mineral", "a group of minerals", "a rock", "a mineraloid", "organic", "made by people"}

// Word is something a source says of a stone in words.
type Word uint8

// The words in the order a page gives them.
const (
	Formula Word = iota
	System
	SpaceGroup
	Class
	Habit
	Tenacity
	Cleavage
	Fracture
	Colouring
	Lustre
	Clarity
	Streak
	Optics
	Pleochroism
	Fluorescence
	Words
)

var words = [Words]string{"Formula", "Crystal system", "Space group", "Class", "Habit", "Tenacity", "Cleavage", "Fracture", "Colour", "Lustre", "Clarity", "Streak",
	"Optic sign", "Changes with direction", "Fluorescence"}

// String is the name of what is said.
func (w Word) String() string { return words[w] }

// Said is what a source says, with the mineral it says it of where that is not the
// stone itself (FR-025) and what was left out of it with the reason (FR-029).
type Said struct {
	Text string `json:",omitzero"`
	Of   string `json:",omitzero"`
	Left string `json:",omitzero"`
}

// Rays is how many a ray becomes inside a stone.
type Rays uint8

// How many there are; Untold where no source says.
const (
	Untold Rays = iota
	One
	Two
)

var inside = [...]string{"not known", "one", "two"}

// String is the number in words.
func (r Rays) String() string { return inside[r] }

// Picture is a stone's photograph: its file's name and page at the museum or on
// Wikimedia Commons, who made it and the licence it is passed on under.
type Picture struct {
	File, Page, Maker, Licence string
}

// Stone is a gemstone, a mineral or both.
type Stone struct {
	ID, Name string
	Also     []string `json:",omitempty"`
	Kind     Kind
	// Gem stands among the gemstones, Species among the minerals.
	Gem, Species bool
	// Of is the ID of the mineral it is a variety of; for a rock it is that of the mineral
	// that matters most in it.
	Of string `json:",omitzero"`
	// Family is what it stands under among the gemstones.
	Family string `json:",omitzero"`
	// Article is where its words and figures are from.
	Article  string
	Revision int64

	Words   [Words]Said
	Figures [Fields]Figure
	Rays    Rays
	// Strained is one that should give one ray and often shows two.
	Strained bool     `json:",omitzero"`
	Colours  []Colour `json:",omitempty"`

	// What it is, what gives it its colour, how it forms, where it is found and what
	// is to be known of its name.
	What, Coloured, Formation, Places, Naming passage.Passage
	// Picture is nil where no photograph of it may be passed on (FR-021).
	Picture *Picture `json:",omitempty"`
}

// Atlas is every stone by its ID.
type Atlas struct {
	Stones []Stone
	at     map[string]int
}

// New is an atlas of some stones in their order.
func New(stones []Stone) *Atlas {
	a := &Atlas{Stones: stones, at: map[string]int{}}
	for i, s := range stones {
		a.at[s.ID] = i
	}
	return a
}

// Stone is the one with an ID; nil where there is none.
func (a *Atlas) Stone(id string) *Stone {
	if i, has := a.at[id]; has {
		return &a.Stones[i]
	}
	return nil
}

func (a *Atlas) those(which func(*Stone) bool) (out []*Stone) {
	for i := range a.Stones {
		if which(&a.Stones[i]) {
			out = append(out, &a.Stones[i])
		}
	}
	return out
}

// Gemstones are those with a photograph and a page among the gemstones.
func (a *Atlas) Gemstones() []*Stone { return a.those(func(s *Stone) bool { return s.Gem }) }

// Minerals are those the gemstones are made of and those that explain them, by name
// (FR-030).
func (a *Atlas) Minerals() []*Stone {
	out := a.those(func(s *Stone) bool { return s.Species })
	slices.SortFunc(out, func(x, y *Stone) int { return strings.Compare(x.Name, y.Name) })
	return out
}

// Family is a mineral or a group with its gemstones (FR-020).
type Family struct {
	Name   string
	Stones []*Stone
}

// Families are the gemstones by what they belong to, in the atlas's order.
func (a *Atlas) Families() (out []Family) {
	for _, s := range a.Gemstones() {
		i := slices.IndexFunc(out, func(f Family) bool { return f.Name == s.Family })
		if i < 0 {
			i, out = len(out), append(out, Family{Name: s.Family})
		}
		out[i].Stones = append(out[i].Stones, s)
	}
	return out
}

// GemstonesOf are the gemstones of a mineral: itself if it is one, its varieties
// and theirs.
func (a *Atlas) GemstonesOf(id string) []*Stone {
	return a.those(func(s *Stone) bool {
		for up := s; s.Gem && up != nil; up = a.Stone(up.Of) {
			if up.ID == id {
				return true
			}
		}
		return false
	})
}

// Beside are the gemstones before and after one, round from the last to the first.
func (a *Atlas) Beside(id string) (before, after *Stone) {
	all := a.Gemstones()
	i := slices.IndexFunc(all, func(s *Stone) bool { return s.ID == id })
	if i < 0 {
		return nil, nil
	}
	return all[(i+len(all)-1)%len(all)], all[(i+1)%len(all)]
}

// Described says what a stone is: "a variety of beryl" (FR-022).
func (a *Atlas) Described(s *Stone) string {
	out := kinds[s.Kind]
	if s.Kind == Variety {
		out += Within(a.Stone(s.Of).Name)
	}
	return out
}

// Within is a name as it stands within a sentence.
func Within(name string) string {
	for i, r := range name {
		return string(unicode.ToLower(r)) + name[i+len(string(r)):]
	}
	return ""
}

// systems are the seven crystal systems with the other name of one.
var systems = []struct{ said, name string }{
	{"cubic", "cubic"}, {"isometric", "cubic"}, {"tetragonal", "tetragonal"}, {"orthorhombic", "orthorhombic"}, {"trigonal", "trigonal"},
	{"hexagonal", "hexagonal"}, {"monoclinic", "monoclinic"}, {"triclinic", "triclinic"},
}

// CrystalSystem is the first of the seven that a stone's source names; none for one
// that is not crystalline.
func (s *Stone) CrystalSystem() string {
	first, name := -1, ""
	said := strings.ToLower(s.Words[System].Text)
	for _, y := range systems {
		if at := strings.Index(said, y.said); at >= 0 && (first < 0 || at < first) {
			first, name = at, y.name
		}
	}
	return name
}

// Drawn is what stands where a stone has no photograph (FR-021): the crystal system
// whose shape is drawn or else the word for what it is.
func (a *Atlas) Drawn(s *Stone) (system, word string) {
	if system = s.CrystalSystem(); system != "" {
		return system, ""
	}
	return "", a.Described(s)
}
