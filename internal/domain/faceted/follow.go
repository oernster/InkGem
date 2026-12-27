package faceted

import (
	"math"

	"inkgem/internal/domain/cut"
	"inkgem/internal/domain/optics"
	"inkgem/internal/domain/space"
)

// lit is a solid made ready to follow light through: its planes in a row.
type lit struct {
	nx, ny, nz, at []float64
	up             []bool // light leaving by it leaves by the top
}

func (s *Solid) lit() *lit {
	l := &lit{}
	for _, f := range s.Facets {
		l.nx, l.ny, l.nz, l.at = append(l.nx, f.Out.X), append(l.ny, f.Out.Y), append(l.nz, f.Out.Z), append(l.at, f.At)
		l.up = append(l.up, f.Crown)
	}
	return l
}

func (l *lit) out(by int) space.Vec { return space.Vec{X: l.nx[by], Y: l.ny[by], Z: l.nz[by]} }

// next is the facet light inside comes to first and how far off it is.
func (l *lit) next(p, d space.Vec) (far float64, by int) {
	far = math.Inf(1)
	nx, ny, nz, at := l.nx, l.ny[:len(l.nx)], l.nz[:len(l.nx)], l.at[:len(l.nx)]
	for i := range nx {
		if to := d.X*nx[i] + d.Y*ny[i] + d.Z*nz[i]; to > hair {
			if room := at[i] - p.X*nx[i] - p.Y*ny[i] - p.Z*nz[i]; room < far*to {
				far, by = room/to, i
			}
		}
	}
	return max(0, far), by
}

// arrives is where light from outside meets the stone; false where it goes by.
func (l *lit) arrives(p, d space.Vec) (near float64, by int, ok bool) {
	near, far := math.Inf(-1), math.Inf(1)
	for i := range l.nx {
		out := l.out(i)
		to, room := d.Dot(out), l.at[i]-p.Dot(out)
		switch {
		case to < -hair:
			if t := room / to; t > near {
				near, by = t, i
			}
		case to > hair:
			far = min(far, room/to)
		case room < 0:
			return 0, 0, false
		}
	}
	return near, by, near < far
}

// leaves is told of each part of the light that goes away: by which facet, which way and
// how much. thrown says that it never went in.
type leaves func(by int, way space.Vec, power float64, thrown bool)

// follow sends one ray down on the stone until a floor of its power is left and gives what
// was not followed, by the rules of the flat slice: each facet throws back the mean of the
// two polarisations. met is false where the ray goes by the stone.
func (l *lit) follow(p space.Vec, index, floor float64, tell leaves) (left float64, met bool) {
	d := space.Up.Times(-1)
	t, by, ok := l.arrives(p, d)
	if !ok {
		return 0, false
	}
	p = p.Plus(d, t)
	out := l.out(by)
	cos := -d.Dot(out)
	c := optics.Cross(optics.Air, index, cos)
	tell(by, d.Plus(out, 2*cos), c.Thrown.Unpolarised, true)
	power := c.On.Unpolarised
	d = d.Times(1/index).Plus(out, cos/index-c.Cosine)
	for meeting := 0; power > floor && meeting < cut.Most; meeting++ {
		t, by = l.next(p, d)
		p = p.Plus(d, t)
		out = l.out(by)
		cos = d.Dot(out)
		if index*index*(1-cos*cos) < 1 { // else all of it is thrown back
			c = optics.Cross(index, optics.Air, cos)
			tell(by, d.Times(index).Plus(out, c.Cosine-index*cos), power*c.On.Unpolarised, false)
			power *= c.Thrown.Unpolarised
		}
		d = d.Plus(out, -2*cos)
	}
	return power, true
}

// grid is the squares a stone is looked at through from above, even about its box, with the
// part of them that is followed: where one half of a stone is the other turned over, the
// light in it is the same (FR-090).
type grid struct {
	s                    *Solid
	cell                 float64
	columns, rows        int
	wide, high           int  // how many are followed
	overAcross, overAway bool // the right half is the left; the far half the near
}

func (s *Solid) grid(across int) (g grid) {
	w, h := s.High.X-s.Low.X, s.High.Y-s.Low.Y
	g = grid{s: s, cell: max(w, h) / float64(across)}
	upwards := func(long float64) int { return int(math.Ceil(long/g.cell - straight)) }
	g.columns, g.rows = upwards(w), upwards(h)
	g.wide, g.high = g.columns, g.rows
	g.overAcross, g.overAway = s.mirrored()
	if g.overAcross {
		g.wide = (g.columns + 1) / 2
	}
	if g.overAway {
		g.high = (g.rows + 1) / 2
	}
	return g
}

// over is the place above the middle of a square.
func (g *grid) over(column, row int) space.Vec {
	from := func(low, high float64, i, n int) float64 {
		return (low+high)*half + (float64(i)+half-float64(n)*half)*g.cell
	}
	return space.Vec{
		X: from(g.s.Low.X, g.s.High.X, column, g.columns),
		Y: from(g.s.Low.Y, g.s.High.Y, g.rows-1-row, g.rows),
		Z: g.s.High.Z + 1,
	}
}

// mirrored tells whether the right half of a stone is the left half turned over and the far
// half the near one.
func (s *Solid) mirrored() (across, away bool) {
	like := func(turn space.Vec) bool {
		for _, f := range s.Facets {
			want, found := space.Vec{X: f.Out.X * turn.X, Y: f.Out.Y * turn.Y, Z: f.Out.Z}, false
			for _, g := range s.Facets {
				if g.Out.Plus(want, -1).Long() < oneCorner && math.Abs(g.At-f.At) < oneCorner {
					found = true
					break
				}
			}
			if !found {
				return false
			}
		}
		return true
	}
	return like(space.Vec{X: -1, Y: 1}), like(space.Vec{X: 1, Y: -1})
}

// likes calls do for a square and each one that is it turned over, with what turns a way of
// light in the first into the way in the other.
func (g *grid) likes(column, row int, do func(column, row int, x, y float64)) {
	across, away := g.columns-1-column, g.rows-1-row
	do(column, row, 1, 1)
	if g.overAcross && across != column {
		do(across, row, -1, 1)
	}
	if g.overAway && away != row {
		do(column, away, 1, -1)
		if g.overAcross && across != column {
			do(across, away, -1, -1)
		}
	}
}

// Account follows rays that come straight down on a square grid of so many across the
// longer side of the stone, as the flat slice's account does along its line (FR-051 and
// FR-090); it says how many met it.
func (s *Solid) Account(index float64, across int) (all cut.Account, rays int) {
	l, g, near := s.lit(), s.grid(across), math.Cos(cut.Near.Radians())
	for row := range g.high {
		for column := range g.wide {
			one := cut.Account{}
			left, met := l.follow(g.over(column, row), index, cut.Floor, func(by int, way space.Vec, power float64, thrown bool) {
				switch {
				case thrown:
					one.Thrown += power
				case !l.up[by]:
					one.Below += power
				default:
					one.Top += power
					if way.Z > near {
						one.Near += power
					}
				}
			})
			if !met {
				continue
			}
			many := 0.0
			g.likes(column, row, func(int, int, float64, float64) { many++ })
			rays += int(many)
			all.Top, all.Near, all.Below = all.Top+many*one.Top, all.Near+many*one.Near, all.Below+many*one.Below
			all.Thrown, all.Left = all.Thrown+many*one.Thrown, all.Left+many*left
		}
	}
	n := float64(max(1, rays))
	return cut.Account{Top: all.Top / n, Near: all.Near / n, Below: all.Below / n, Thrown: all.Thrown / n, Left: all.Left / n}, rays
}
