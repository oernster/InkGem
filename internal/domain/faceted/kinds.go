package faceted

import (
	"cmp"
	"slices"

	"inkgem/internal/domain/optics"
)

// Kind is what cutters call a facet.
type Kind int

// The kinds of facet, those of a brilliant first and from the top to the foot.
const (
	Table Kind = iota
	Star
	Kite
	UpperGirdle
	Girdle
	LowerGirdle
	Main
	Culet
	Step
	Chevron
	OctahedronFace
	CrownTriangle
	CrossFacet
	Base
	Kinds
)

var kinds = [Kinds]string{
	Table: "Table", Star: "Star", Kite: "Kite", UpperGirdle: "Upper girdle", Girdle: "Girdle",
	LowerGirdle: "Lower girdle", Main: "Main", Culet: "Culet", Step: "Step", Chevron: "Chevron",
	OctahedronFace: "Octahedron face", CrownTriangle: "Triangle", CrossFacet: "Cross facet", Base: "Base",
}

func (k Kind) String() string { return kinds[k] }

// Group is the facets of one kind above the girdle or below it: how many there are and the
// least and the greatest angle they lean at.
type Group struct {
	Kind        Kind
	Crown       bool
	Many        int
	Least, Most optics.Degrees
}

// Holds says that a facet is of a group.
func (g Group) Holds(f Plane) bool { return f.Kind == g.Kind && f.Crown == g.Crown }

// height puts the groups in order from the top to the foot: the flattest of the crown come
// first and the flattest of the pavilion last.
func (g Group) height() float64 {
	switch {
	case g.Kind == Girdle:
		return 0
	case g.Crown:
		return float64(optics.Flat - g.Least)
	}
	return -float64(optics.Flat - g.Least)
}

// Groups are the kinds of facet of a stone from the top to the foot (FR-090).
func (s *Solid) Groups() (out []Group) {
	for _, f := range s.Facets {
		at, tilt := slices.IndexFunc(out, func(g Group) bool { return g.Holds(f.Plane) }), f.Tilt()
		if at < 0 {
			at = len(out)
			out = append(out, Group{Kind: f.Kind, Crown: f.Crown, Least: tilt, Most: tilt})
		}
		g := &out[at]
		g.Many, g.Least, g.Most = g.Many+1, min(g.Least, tilt), max(g.Most, tilt)
	}
	slices.SortStableFunc(out, func(a, b Group) int { return cmp.Compare(b.height(), a.height()) })
	return out
}
