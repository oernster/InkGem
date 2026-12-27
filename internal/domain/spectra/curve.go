package spectra

import (
	"fmt"
	"slices"
	"sort"
)

// Curve is a measured line: how high it is, Up, at each place across, At. Both are whole
// numbers of the least step its kind is kept in.
type Curve struct{ At, Up []int }

// Point is one place of a curve.
type Point struct{ At, Up int }

// Check refuses a curve that does not go on from left to right.
func (c Curve) Check() error {
	const fewest = 2
	if len(c.At) != len(c.Up) || len(c.At) < fewest {
		return fmt.Errorf("%w: a curve of %d places and %d heights", ErrSpectra, len(c.At), len(c.Up))
	}
	for i, at := range c.At[1:] {
		if at <= c.At[i] {
			return fmt.Errorf("%w: a curve that goes from %d to %d", ErrSpectra, c.At[i], at)
		}
	}
	return nil
}

// Ends are the first and the last place it was measured at.
func (c Curve) Ends() (from, to int) { return c.At[0], c.At[len(c.At)-1] }

// Height is how high it is at a place, on the straight line between the two measured beside
// it; false for one before its first or after its last.
func (c Curve) Height(at int) (up int, held bool) {
	i := sort.SearchInts(c.At, at)
	switch {
	case i == len(c.At) || i == 0 && at < c.At[0]:
		return 0, false
	case c.At[i] == at:
		return c.Up[i], true
	}
	return between(Point{c.At[i-1], c.Up[i-1]}, Point{c.At[i], c.Up[i]}, at), true
}

// between is how high the line from one point to another is at a place, to the nearest step.
func between(a, b Point, at int) int {
	rise, wide := (b.Up-a.Up)*(at-a.At), b.At-a.At
	if rise < 0 {
		return a.Up - (-rise+wide/2)/wide
	}
	return a.Up + (rise+wide/2)/wide
}

// Between is the part of the curve from one place to another, with its height at both ends
// where it was measured there; none where none of it was.
func (c Curve) Between(from, to int) (out []Point) {
	if up, held := c.Height(from); held {
		out = append(out, Point{from, up})
	}
	for i, at := range c.At {
		if at > from && at < to {
			out = append(out, Point{at, c.Up[i]})
		}
	}
	if up, held := c.Height(to); held && to > from {
		out = append(out, Point{to, up})
	}
	return out
}

// Highest and Lowest are the ends of how high some points are, the first of two alike.
func Highest(of []Point) Point {
	return slices.MaxFunc(of, func(a, b Point) int { return a.Up - b.Up })
}

func Lowest(of []Point) Point {
	return slices.MinFunc(of, func(a, b Point) int { return a.Up - b.Up })
}

// Thinned is the curve without the places a straight line between two others stands for: none
// of those left out is further than within from the line that is kept. The places named in keep
// stay, so that no peak is lost.
func (c Curve) Thinned(within int, keep ...int) Curve {
	last := len(c.At) - 1
	stays := make([]bool, last+1)
	stays[0], stays[last] = true, true
	for _, at := range keep {
		if i, on := slices.BinarySearch(c.At, at); on {
			stays[i] = true
		}
	}
	from := 0
	for i := 1; i <= last; i++ {
		if stays[i] {
			c.thin(from, i, within, stays)
			from = i
		}
	}
	var out Curve
	for i, stay := range stays {
		if stay {
			out.At, out.Up = append(out.At, c.At[i]), append(out.Up, c.Up[i])
		}
	}
	return out
}

// thin keeps the place furthest from the line between two others where that is too far, then
// does the same on either side of it.
func (c Curve) thin(from, to, within int, stays []bool) {
	furthest, at := within, 0
	a, b := Point{c.At[from], c.Up[from]}, Point{c.At[to], c.Up[to]}
	for i := from + 1; i < to; i++ {
		off := c.Up[i] - between(a, b, c.At[i])
		if off = max(off, -off); off > furthest {
			furthest, at = off, i
		}
	}
	if at > 0 {
		stays[at] = true
		c.thin(from, at, within, stays)
		c.thin(at, to, within, stays)
	}
}
