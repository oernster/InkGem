package origins

import "math"

// Group is some spots of a drawing that stand too near each other to be tapped apart, by their
// numbers, with the middle of them all.
type Group struct {
	X, Y float64
	Of   []int
}

// Together puts spots that are nearer than near along both sides into one group, until no two
// groups are (FR-102). Every spot is in one of them.
func Together(at [][2]float64, near float64) []Group {
	all := make([]Group, len(at))
	for i, p := range at {
		all[i] = Group{p[0], p[1], []int{i}}
	}
	for {
		joined := join(all, near)
		if len(joined) == len(all) {
			return joined
		}
		all = joined
	}
}

func join(all []Group, near float64) (out []Group) {
next:
	for _, g := range all {
		for i := range out {
			o := &out[i]
			if math.Abs(o.X-g.X) < near && math.Abs(o.Y-g.Y) < near {
				own, more := float64(len(o.Of)), float64(len(g.Of))
				o.X, o.Y = (o.X*own+g.X*more)/(own+more), (o.Y*own+g.Y*more)/(own+more)
				o.Of = append(o.Of, g.Of...)
				continue next
			}
		}
		out = append(out, g)
	}
	return out
}
