package faceted

import (
	"math"

	"inkgem/internal/domain/optics"
	"inkgem/internal/domain/space"
)

// eighths is how many mains a brilliant has above and below.
const eighths = 8

// ends are the levels a stone of two slopes lies between: the edges of the girdle, the
// table and the culet.
func (s Shape) ends() (upper, table, lower, culet level) {
	g := s.Girdle * half
	return level{1, g}, level{s.Table, g + half*(1-s.Table)*tan(s.Crown)},
		level{1, -g}, level{s.Culet, -g - half*(1-s.Culet)*tan(s.Pavilion)}
}

// brilliant is a stone with eight mains above and below, each cut again near the girdle and
// the table: the round brilliant and its kin. up and down are how far from the girdle to the
// table and to the culet the points of the halves reach.
func brilliant(of outline, s Shape, up, down float64) []Plane {
	upper, table, lower, culet := s.ends()
	planes := []Plane{flat(Table, true, table.z), flat(Culet, false, culet.z)}
	for i := range eighths {
		a, mid, b := of(float64(i)/eighths), of((float64(i)+half)/eighths), of(float64((i+1)%eighths)/eighths)
		planes = append(planes, a.side(Kite, true, upper, table), a.side(Main, false, lower, culet))
		x := meet(a, b)
		p := x.at(1-(1-s.Table)*up, upper.z+(table.z-upper.z)*up)
		q := x.at(1-(1-s.Culet)*down, lower.z+(culet.z-lower.z)*down)
		planes = append(planes, through(Star, true, a.at(s.Table, table.z), b.at(s.Table, table.z), p, space.Vec{}))
		for _, e := range []edge{a, b} {
			planes = append(planes,
				through(UpperGirdle, true, e.at(1, upper.z), mid.at(1, upper.z), p, space.Vec{}),
				through(LowerGirdle, false, e.at(1, lower.z), mid.at(1, lower.z), q, space.Vec{}))
		}
	}
	return append(planes, of.girdle()...)
}

// single is eight mains above and below an eight-sided girdle.
func single(s Shape) []Plane {
	of := regular(eighths)
	upper, table, lower, culet := s.ends()
	planes := append([]Plane{flat(Table, true, table.z), flat(Culet, false, culet.z)}, of.steps(Kite, true, upper, table)...)
	return append(append(planes, of.steps(Main, false, lower, culet)...), of.girdle()...)
}

// octahedron is the diamond crystal's own shape, its points ground down to a table and a
// culet where those have a width.
func octahedron(s Shape) (planes []Plane) {
	of := regular(quarters)
	point := half * tan(s.Crown)
	planes = append(of.steps(OctahedronFace, true, level{1, 0}, level{0, point}), of.steps(OctahedronFace, false, level{1, 0}, level{0, -point})...)
	if s.Table > 0 {
		planes = append(planes, flat(Table, true, (1-s.Table)*point), flat(Culet, false, -(1-s.Culet)*point))
	}
	return planes
}

// The step cut's own proportions, chosen here: the angles of the step by the table and of
// the one below the girdle, the part of the pavilion's depth that is the latter and how far
// off the cut corners stand against where the sides would cross.
const (
	tableStep  optics.Degrees = 27
	girdleStep optics.Degrees = 54
	firstShare                = 0.35
	cornerOff                 = 0.86
)

// stepped is an oblong with its corners cut off and two steps above and below. Its crown's
// angle is that of the step by the girdle and its pavilion's that of the step by the culet.
func stepped(s Shape) []Plane {
	const right = optics.Degrees(90)
	long := half * s.Long
	of := polygon{facing(0, long), facing(right, half), facing(2*right, long), facing(3*right, half)}
	of = append(of, corners(cornerOff*(half+long)*math.Sqrt2*half)...)
	upper, _, lower, _ := s.ends()
	cosine := func(a optics.Degrees) float64 { return math.Cos(a.Radians()) }
	slant := half * (1 - s.Table) / (cosine(s.Crown) + cosine(tableStep)) // both steps of one length
	between := level{1 - 2*slant*cosine(s.Crown), upper.z + slant*cosine(s.Crown)*tan(s.Crown)}
	table := level{s.Table, between.z + slant*cosine(tableStep)*tan(tableStep)}
	depth := half * (1 - s.Culet) / (firstShare/tan(girdleStep) + (1-firstShare)/tan(s.Pavilion))
	below := level{1 - 2*firstShare*depth/tan(girdleStep), lower.z - firstShare*depth}
	culet := level{s.Culet, lower.z - depth}
	planes := append([]Plane{flat(Table, true, table.z), flat(Culet, false, culet.z)}, of.steps(Step, true, upper, between, table)...)
	return append(append(planes, of.steps(Step, false, lower, below, culet)...), of.girdle()...)
}

// mixedSteps are the steps of a mixed cut's pavilion, chosen here: the part of the outline
// each goes down to and how much steeper it is than the middle one.
var mixedSteps = []struct {
	to      float64
	steeper optics.Degrees
}{{0.78, 10}, {0.45, 0}, {0, -8}}

// mixed is the crown of a brilliant on a pavilion of three steps, shaped to the round
// girdle by a small facet at each corner.
func mixed(s Shape) (planes []Plane) {
	for _, p := range brilliant(round, s, upperReach, lowerReach) {
		if p.Crown || p.Kind == Girdle {
			planes = append(planes, p)
		}
	}
	of := regular(eighths)
	_, _, lower, _ := s.ends()
	levels := []level{lower}
	for _, step := range mixedSteps {
		was, to := levels[len(levels)-1], max(step.to, s.Culet)
		levels = append(levels, level{to, was.z - half*(was.part-to)*tan(s.Pavilion+step.steeper)})
	}
	planes = append(planes, of.steps(Step, false, levels...)...)
	planes = append(planes, flat(Culet, false, levels[len(levels)-1].z))
	const a, b = 0.25, 0.75 // where a shaping facet meets the girdle, between two corners
	for i := range eighths {
		from, corner := float64(i), meet(round(float64(i)/eighths), round(float64(i+1)/eighths))
		planes = append(planes, through(LowerGirdle, false, round((from+a)/eighths).at(1, lower.z),
			round((from+b)/eighths).at(1, lower.z), corner.at(levels[1].part, levels[1].z), space.Vec{}))
	}
	return planes
}

// hollandRose is the crown of a rose on a flat base.
func hollandRose(Shape) []Plane {
	return append(rose(1, true), Plane{Out: space.Up.Times(-1), Kind: Base})
}

// briolette is two roses base to base, the upper drawn out long.
func briolette(Shape) []Plane {
	const above, below = 2.6, 1.2
	return append(rose(above, true), rose(below, false)...)
}

// rose is the crown of a Holland rose: six facets to the point, six that hang from them and
// twelve that stand on the base. tall draws the whole of it out. How far out the six reach
// and the angles of the hanging facets and of the six are chosen here.
func rose(tall float64, up bool) (planes []Plane) {
	const (
		sixths           = 6
		sixth            = optics.Degrees(fullTurn) / sixths
		ring             = 0.3
		hanging, topmost = optics.Degrees(49), optics.Degrees(30)
		justInside       = 0.001
	)
	place := func(a optics.Degrees, r, z float64) space.Vec {
		if !up {
			z = -z
		}
		sin, cos := math.Sincos(a.Radians())
		return space.Vec{X: r * cos, Y: r * sin, Z: z * tall}
	}
	in := ring * math.Cos((sixth / 2).Radians())
	h := (half - in) * tan(hanging)
	top := place(0, 0, h+in*tan(topmost))
	for i := range sixths {
		a := sixth * optics.Degrees(i)
		p, q := place(a, ring, h), place(a+sixth, ring, h)
		low, foot, next := place(a-sixth/2, half, 0), place(a, half, 0), place(a+sixth/2, half, 0)
		planes = append(planes, through(CrownTriangle, up, top, p, q, place(0, 0, justInside)), through(CrossFacet, up, p, q, next, space.Vec{}),
			through(CrossFacet, up, p, low, foot, space.Vec{}), through(CrossFacet, up, p, foot, next, space.Vec{}))
	}
	return planes
}
