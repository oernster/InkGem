package faceted

import (
	"cmp"
	"math"
	"slices"

	"inkgem/internal/domain/space"
)

// Drawn is a facet as the reader sees it: Of is its place among the stone's and Corners are
// to the right and up the page, in widths of the stone.
type Drawn struct {
	Of      int
	Corners [][2]float64
}

// Seen is a stone from somewhere: the facets that face the reader and the line round them.
type Seen struct {
	Facets  []Drawn
	Outline [][2]float64
}

// Seen is the stone from where the reader looks. It has no hollow, so that no facet that
// faces the reader stands before another.
func (s *Solid) Seen(from space.View) (seen Seen) {
	const edgeOn = 1e-6
	var all [][2]float64
	for i, f := range s.Facets {
		if _, _, near := from.Seen(f.Out); near < edgeOn {
			continue
		}
		d := Drawn{Of: i}
		for _, c := range f.Corners {
			right, up, _ := from.Seen(c)
			d.Corners = append(d.Corners, [2]float64{right, up})
		}
		all = append(all, d.Corners...)
		seen.Facets = append(seen.Facets, d)
	}
	seen.Outline = around(all)
	return seen
}

// around is the line round some places with no hollow in it, those on a straight part left out.
func around(places [][2]float64) (line [][2]float64) {
	for i, p := range places { // so that corners that are one stand in one place
		for along, at := range p {
			places[i][along] = math.Round(at/oneCorner) * oneCorner
		}
	}
	slices.SortFunc(places, func(a, b [2]float64) int { return cmp.Or(cmp.Compare(a[0], b[0]), cmp.Compare(a[1], b[1])) })
	for range 2 { // along the foot to the right, then back along the top
		first := len(line)
		for _, p := range places {
			for len(line) > first+1 && !turnsLeft(line[len(line)-2], line[len(line)-1], p) {
				line = line[:len(line)-1]
			}
			line = append(line, p)
		}
		line = line[:len(line)-1] // which starts the next
		slices.Reverse(places)
	}
	return line
}

func turnsLeft(a, b, c [2]float64) bool {
	return (b[0]-a[0])*(c[1]-a[1])-(b[1]-a[1])*(c[0]-a[0]) > oneCorner
}
