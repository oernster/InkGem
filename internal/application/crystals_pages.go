package application

import (
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/figures"
	"remarkablepro-common/domain/solid"

	"inkgem/internal/domain/crystals"
)

// SystemCard is one of the seven systems with gemstones that belong to it.
type SystemCard struct {
	System    crystals.System
	Rule      []string // what holds of its edges, then of its angles
	Gemstones string
}

// mostGemstones is how many are named under a system.
const mostGemstones = 3

// TheSystems are the seven (FR-060).
func (d *Desk) TheSystems() (title string, all []SystemCard) {
	for s := range crystals.Systems {
		of := d.gemstonesOf(s)
		all = append(all, SystemCard{s, strings.Split(s.Rule(), "; "), strings.Join(of[:min(mostGemstones, len(of))], ", ")})
	}
	return systemsTitle, all
}

// LatticesPage is the fourteen lattices with what a reader should know of them (FR-061);
// Brief is that in fewer words.
type LatticesPage struct {
	Title, Words, Brief string
	Of                  []crystals.Lattice
}

// TheLattices is that page.
func (d *Desk) TheLattices() LatticesPage {
	return LatticesPage{
		Title: latticesTitle, Of: crystals.Lattices[:],
		Words: "A red point is one besides those at the corners. Quartz is trigonal, yet its lattice is the hexagonal one: a crystal's system and its lattice are two things.",
		Brief: "Red points are those besides the corners. System and lattice are two things: quartz is trigonal on the hexagonal lattice.",
	}
}

// StructuresPage is every structure held; Chosen is the place of the one last looked at.
type StructuresPage struct {
	Title  string
	Of     []crystals.Structure
	Chosen int
}

// TheStructures is that page (FR-062).
func (d *Desk) TheStructures() StructuresPage {
	return StructuresPage{structuresTitle, d.Structures.Structures, max(0, d.placeOf(d.page.Crystals.Structure))}
}

// CrystalPage is one mineral's crystal: its structure or the cell of its system.
type CrystalPage struct {
	crystals.Drawing
	Name, Seen      string
	Corner, Several bool
	// Size is the button to so many cells as are not drawn, Mineral that to the page of the
	// mineral; empty where there is none.
	Size, Mineral  string
	Rows           []atlas.Row
	Words          string
	Earlier, Later bool
}

// counted are the numbers of cells drawn, in words.
var counted = map[int]string{1: "one", 2: "two", 4: "four", 8: "eight", 9: "nine"}

func cells(n int) string {
	if n == 1 {
		return counted[n] + " cell"
	}
	return counted[n] + " cells"
}

// TheCrystal is the page of the structure showing or of the cell in its place.
func (d *Desk) TheCrystal() CrystalPage {
	at := d.page.Crystals
	var page CrystalPage
	if at.View == OneCell {
		page = d.cellPage()
	} else {
		page = d.structurePage()
	}
	page.Mineral, _ = mineralAmong(d.Things(), d.mineralsShown(), d.page)
	return page
}

func (d *Desk) structurePage() CrystalPage {
	at, s, i := d.page.Crystals, d.structure(), d.placeOf(d.page.Crystals.Structure)
	page := CrystalPage{
		Drawing: crystals.Drawing{Structure: s, System: s.System, Crystal: true}, Name: s.Name,
		Corner: at.Corner, Several: !at.Single, Earlier: i > 0, Later: i < len(d.Structures.Structures)-1,
		Rows: structureRows(s), Words: aboutStructure(s),
	}
	all := cells(s.Several[0] * s.Several[1] * s.Several[2])
	shown, other := all, cells(1)
	if at.Single {
		shown, other = other, all
	}
	seen := "seen from above, "
	if at.Corner {
		seen = "seen from a corner, "
	}
	page.Seen, page.Size = seen+shown, strings.ToUpper(other[:1])+other[1:]
	return page
}

// cellPage says whose atoms are not drawn and what is in their place (FR-065).
func (d *Desk) cellPage() CrystalPage {
	at := d.page.Crystals
	of := d.Structures.For(at.Mineral, at.System)
	name := plainTitle(at.Mineral)
	return CrystalPage{
		Drawing: of, Name: name, Seen: "a cell of its system",
		Rows:  []atlas.Row{atlas.Plain("Crystal system", of.System.String()), atlas.Plain("Its rule", of.System.Rule())},
		Words: "The atlas holds no record of where the atoms of " + strings.ToLower(name) + " stand, so its atoms are not drawn. This is a cell of its crystal system with a point at each corner; it has none of the mineral's own lengths.",
	}
}

const (
	density    = " g/cm³"
	nanometres = " nm"
	degrees    = "°"
	picometres = 1000 // in a nanometre
	// toCubicCentimetres are the powers of ten from kg/m³ to g/cm³.
	toCubicCentimetres = -3
	// asKnown is how many digits of a density worked out are shown, as many as the ranges it
	// is held to have.
	asKnown = 3
)

func structureRows(s *crystals.Structure) []atlas.Row {
	var edges, angles []string
	for _, e := range s.Nanometres() {
		if v := e.String(); !slices.Contains(edges, v) {
			edges = append(edges, v)
		}
	}
	for _, a := range s.Cell.Angles {
		angles = append(angles, whole(a).String()+degrees)
	}
	group, _, _ := strings.Cut(s.Group, ":") // after it is how the record's axes are set
	least, most := s.Least.Shift(toCubicCentimetres).String(), s.Most.Shift(toCubicCentimetres).String()
	if least != most {
		least += " to " + most
	}
	return []atlas.Row{
		atlas.Plain("Edges of the cell", listed(edges)+nanometres),
		atlas.Plain("Angles", strings.Join(angles, ", ")),
		atlas.Plain("Space group", strings.ReplaceAll(group, " ", "")),
		atlas.Plain("Density worked out", s.Density.Round(asKnown).Shift(toCubicCentimetres).String()+density),
		atlas.Plain("Density measured", least+density),
	}
}

// whole is an angle without the noughts of one that its system sets, as 90.00000 is.
func whole(a figures.Decimal) figures.Decimal {
	if n := int64(a.Float()); float64(n) == a.Float() {
		return figures.Decimal{Digits: n}
	}
	return a
}

// listed is names or figures as a sentence has them.
func listed(of []string) string {
	last := len(of) - 1
	if last < 1 {
		return strings.Join(of, "")
	}
	return strings.Join(of[:last], ", ") + " and " + of[last]
}

// aboutStructure is what the page says of the drawing: that the balls are places, the
// rule by which two are joined and what is not drawn (FR-062, FR-064).
func aboutStructure(s *crystals.Structure) string {
	words := s.Note
	if words != "" {
		words += " "
	}
	words += "The balls show places, not sizes; a line joins " + joins(s.Pairs) + "."
	var hidden []string
	for _, e := range s.Hidden() {
		hidden = append(hidden, crystals.ElementName(e))
	}
	if len(hidden) > 0 {
		words += " Not drawn: " + listed(hidden) + ", which fill less than half of a place or less of it than another element."
	}
	if s.Record != "" {
		words += " The measured density is Wikipedia's, CC BY-SA 4.0."
	}
	return words
}

// joins says which atoms a line joins and up to how far apart, those of one element
// together.
func joins(pairs []solid.Pair) string {
	const oxygen = "O"
	var hubs []string
	to := map[string][]string{}
	for _, p := range pairs {
		hub, other := p.B, p.A
		if other == oxygen {
			hub, other = other, hub
		}
		if !slices.Contains(hubs, hub) {
			hubs = append(hubs, hub)
		}
		far := " " + strconv.FormatFloat(p.Within/picometres, 'f', -1, 64) + nanometres
		if len(to[hub]) == 0 {
			far = " up to" + far + " away"
		}
		to[hub] = append(to[hub], crystals.ElementName(other)+far)
	}
	var out []string
	for _, hub := range hubs {
		name := crystals.ElementName(hub)
		out = append(out, article(name)+name+" to "+listed(to[hub]))
	}
	return strings.Join(out, "; ")
}

func article(name string) string {
	if strings.ContainsAny(name[:1], "aeiou") {
		return "an "
	}
	return "a "
}

// publishedBy are the authors of a record by their initials and names; in brief no more
// than two are named.
func publishedBy(authors []string, brief bool) string {
	const named = 2
	var out []string
	for _, a := range authors {
		out = append(out, person(a))
	}
	if brief && len(out) > named {
		return out[0] + " and others"
	}
	return listed(out)
}

// person is a name with its initials in front, each with its point, however its record
// writes it: "Finger, L W" is L. W. Finger. One written in full stays as it is.
func person(name string) string {
	family, initials, ok := strings.Cut(name, ", ")
	if !ok {
		return name
	}
	each := strings.FieldsFunc(initials, func(r rune) bool { return r == ' ' || r == '.' })
	return strings.Join(each, ". ") + ". " + family
}
