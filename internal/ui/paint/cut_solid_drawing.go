package paint

import (
	"cmp"
	"image"
	"image/color"
	"math"
	"slices"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkgem/internal/domain/faceted"
	"inkgem/internal/ui/theme"
)

// drawnFacet is a facet where it stands on the page.
type drawnFacet struct {
	faceted.Plane
	corners []point
}

// middle is the middle of its corners; inner how far that is from its nearest edge.
func (f drawnFacet) middle() (m point) {
	for _, c := range f.corners {
		m[0], m[1] = m[0]+c[0]/float64(len(f.corners)), m[1]+c[1]/float64(len(f.corners))
	}
	return m
}

func (f drawnFacet) inner() float64 {
	const none = 1e-6
	m, least := f.middle(), math.Inf(1)
	for i, a := range f.corners {
		b := f.corners[(i+1)%len(f.corners)]
		if long := math.Hypot(b[0]-a[0], b[1]-a[1]); long > none {
			least = min(least, math.Abs((b[0]-a[0])*(a[1]-m[1])-(a[0]-m[0])*(b[1]-a[1]))/long)
		}
	}
	return least
}

// solid draws a stone as large as r has room for, with lines so wide between its facets.
func (s *sheet) solid(r image.Rectangle, of *faceted.Solid, seen faceted.Seen, line float64) (all []drawnFacet) {
	const rim, soft, counted = 3, 2, 8 // a girdle of more pieces than are counted is a smooth band
	low, high := point{math.Inf(1), math.Inf(1)}, point{math.Inf(-1), math.Inf(-1)}
	for _, p := range seen.Outline {
		low, high = point{min(low[0], p[0]), min(low[1], p[1])}, point{max(high[0], p[0]), max(high[1], p[1])}
	}
	scale := min(float64(r.Dx())/(high[0]-low[0]), float64(r.Dy())/(high[1]-low[1]))
	x, y := float64(r.Min.X+r.Max.X)/2-scale*(low[0]+high[0])/2, float64(r.Min.Y+r.Max.Y)/2+scale*(low[1]+high[1])/2
	put := func(corners [][2]float64) (out []point) {
		for _, c := range corners {
			out = append(out, point{x + scale*c[0], y - scale*c[1]})
		}
		return out
	}
	pieces := 0
	for _, f := range of.Facets {
		if f.Kind == faceted.Girdle {
			pieces++
		}
	}
	for _, f := range seen.Facets {
		all = append(all, drawnFacet{of.Facets[f.Of].Plane, put(f.Corners)})
	}
	outline := closed(put(seen.Outline))
	s.Shared(r.Inset(-rim-rim), func(c canvas.Canvas) {
		for _, f := range all {
			edge, wide := color.RGBA(theme.Black), line
			if f.Kind == faceted.Girdle && pieces > counted {
				edge, wide = theme.Girdle, soft
			}
			c.Polygon(f.corners, theme.Facet(f.Plane))
			screens.Strokes(c, edge, wide, closed(f.corners))
		}
		screens.Strokes(c, theme.Black, line+rim, outline)
	})
	return all
}

func closed(line []point) []point { return append(slices.Clip(line), line[0]) }

// where is a number in a view: on its facet; for a small one it is beside the stone with a
// line to it.
type where struct {
	number  int
	at, end point
	beside  bool
}

// numbered finds a place for the number of each kind of facet seen in the views, which stand
// in boxes: on the largest of them; where that is too small in every view, at a corner of the
// first box that has a corner for it.
func numbered(boxes []image.Rectangle, views [][]drawnFacet, groups []faceted.Group) [][]where {
	const roomy, tenths = 25, 10
	out, held := make([][]where, len(views)), make([]bool, len(groups))
	small := make([][]int, len(views))
	for v, facets := range views {
		for g, group := range groups {
			var best drawnFacet
			most, found := 0.0, false
			for _, f := range facets {
				if !group.Holds(f.Plane) {
					continue
				}
				inner := math.Round(f.inner()*tenths) / tenths
				if !found || cmp.Or(cmp.Compare(inner, most), cmp.Compare(better(f), better(best))) > 0 {
					best, most, found = f, inner, true
				}
			}
			switch {
			case !found:
			case most >= roomy:
				held[g] = true
				out[v] = append(out[v], where{number: g + 1, at: best.middle()})
			default:
				small[v] = append(small[v], g)
			}
		}
	}
	for v, of := range small {
		of = slices.DeleteFunc(of, func(g int) bool { return held[g] })
		for _, w := range cornered(boxes[v], views[v], of, groups, out[v]) {
			out[v], held[w.number-1] = append(out[v], w), true
		}
	}
	return out
}

// better puts a facet higher up and to the right before one alike.
func better(f drawnFacet) float64 {
	m := f.middle()
	return m[0]/2 - m[1]
}

// cornered puts as many numbers as there is room for in the corners at the right of a box,
// each with the end of its line in the nearest facet of its kind that a line clear of the
// numbers there leads to.
func cornered(box image.Rectangle, facets []drawnFacet, of []int, groups []faceted.Group, there []where) (out []where) {
	const in, down, crossing = 42, 90, 1000 // a line over a number counts as so much longer
	free := []point{{float64(box.Max.X - in), float64(box.Max.Y - in)}, {float64(box.Max.X - in), float64(box.Min.Y + down)}}
	for _, g := range of[:min(len(of), len(free))] {
		best, corner, end := math.Inf(1), 0, point{}
		for i, c := range free {
			for _, f := range facets {
				m := f.middle()
				far := math.Hypot(m[0]-c[0], m[1]-c[1])
				for _, w := range there {
					if off(w.at, c, m) < atlas.NumberReach {
						far += crossing
					}
				}
				if groups[g].Holds(f.Plane) && far < best {
					best, corner, end = far, i, m
				}
			}
		}
		out = append(out, where{number: g + 1, at: free[corner], end: end, beside: true})
		free = slices.Delete(free, corner, corner+1)
	}
	return out
}

// off is how far a place is from the line between two others.
func off(p, a, b point) float64 {
	along := ((p[0]-a[0])*(b[0]-a[0]) + (p[1]-a[1])*(b[1]-a[1])) / max(1, (b[0]-a[0])*(b[0]-a[0])+(b[1]-a[1])*(b[1]-a[1]))
	along = max(0, min(1, along))
	return math.Hypot(a[0]+along*(b[0]-a[0])-p[0], a[1]+along*(b[1]-a[1])-p[1])
}

// number draws one where it was put.
func (s *sheet) number(w where) {
	const line, dot = 4, 7
	if w.beside {
		s.Line(w.at[0], w.at[1], w.end[0], w.end[1], line, theme.Black)
		s.Disc(w.end[0], w.end[1], dot, theme.Black)
	}
	s.Numbered(image.Pt(int(w.at[0]), int(w.at[1])), w.number)
}

// face draws a worked-out face in the middle of r, each of its squares a whole number of
// pixels wide. Squares alike that stand in a row are filled at once.
func (s *sheet) face(r image.Rectangle, of *faceted.Face, col func(faceted.Pixel) color.RGBA) {
	each := min(r.Dx()/of.Columns, r.Dy()/of.Rows)
	left, top := r.Min.X+(r.Dx()-each*of.Columns)/2, r.Min.Y+(r.Dy()-each*of.Rows)/2
	for row := range of.Rows {
		squares := of.Pixels[row*of.Columns : (row+1)*of.Columns]
		for start := 0; start < len(squares); {
			met, now, end := squares[start].Met, col(squares[start]), start+1
			for end < len(squares) && squares[end].Met == met && col(squares[end]) == now {
				end++
			}
			if met {
				s.Fill(image.Rect(left+start*each, top+row*each, left+end*each, top+(row+1)*each), now)
			}
			start = end
		}
	}
}
