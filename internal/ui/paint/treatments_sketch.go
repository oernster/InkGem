package paint

import (
	"image/color"
	"math"

	"remarkablepro-common/ui/screens"

	"inkgem/internal/ui/theme"
)

// xy is a place in a drawing, whose units are hundredths of its side.
type xy = [2]float64

// sketch is a schematic drawn in a square.
type sketch struct {
	s          *sheet
	x, y, unit float64
	line       float64
}

// sketched starts one with its corner at x and y.
func (s *sheet) sketched(x, y, side int) sketch {
	const units, lines, least = 100, 150, 3
	return sketch{s, float64(x), float64(y), float64(side) / units, max(least, float64(side)/lines)}
}

func (k sketch) at(p xy) xy { return xy{k.x + p[0]*k.unit, k.y + p[1]*k.unit} }

func (k sketch) all(of []xy) (out []xy) {
	for _, p := range of {
		out = append(out, k.at(p))
	}
	return out
}

// trace draws a line along some points, closed a shape with an edge.
func (k sketch) trace(of ...xy) {
	screens.Strokes(k.s.Canvas, theme.Black, k.line, k.all(of))
}

func (k sketch) closed(fill color.RGBA, of ...xy) { k.edged(fill, k.line, of...) }

func (k sketch) edged(fill color.RGBA, edge float64, of ...xy) {
	ring := k.all(of)
	k.s.Polygon(ring, fill)
	screens.Strokes(k.s.Canvas, theme.Black, edge, append(ring, ring[0]))
}

func (k sketch) box(a, b, w, h float64, fill color.RGBA) {
	k.closed(fill, xy{a, b}, xy{a + w, b}, xy{a + w, b + h}, xy{a, b + h})
}

func (k sketch) dot(a, b, r float64, fill color.RGBA) {
	at := k.at(xy{a, b})
	k.s.Disc(at[0], at[1], r*k.unit+k.line/2, theme.Black)
	k.s.Disc(at[0], at[1], r*k.unit, fill)
}

func (k sketch) dots(r float64, fill color.RGBA, of ...xy) {
	for _, p := range of {
		k.dot(p[0], p[1], r, fill)
	}
}

// arrow draws one from a point to another with its head at the second.
func (k sketch) arrow(from, to xy, fill color.RGBA) {
	const thick, longest, share, wing, least = 1, 6, .5, 3.2, 2
	long := math.Hypot(to[0]-from[0], to[1]-from[1])
	x, y := (to[0]-from[0])/long, (to[1]-from[1])/long
	head := min(longest, long*share)
	neck := xy{to[0] - x*head, to[1] - y*head}
	aside := func(p xy, by float64) xy { return xy{p[0] - y*by, p[1] + x*by} }
	k.edged(fill, max(least, k.line/2), aside(from, thick), aside(neck, thick), aside(neck, wing), to, aside(neck, -wing), aside(neck, -thick), aside(from, -thick))
}

// crystal draws a hexagon about a point.
func (k sketch) crystal(a, b, r float64, fill color.RGBA) {
	k.closed(fill, around(a, b, r, r, 6, math.Pi/6)...)
}

// around are n points round an oval, the first turned by so much.
func around(a, b, wide, tall float64, n int, turned float64) (out []xy) {
	for i := range n {
		sin, cos := math.Sincos(turned + 2*math.Pi*float64(i)/float64(n))
		out = append(out, xy{a + wide*cos, b + tall*sin})
	}
	return out
}

// part names a part of a drawing at a point of it.
type part struct {
	at    point
	words string
}

// waysDrawn draw the principle of each way of growing a stone and name its parts, from the top
// down. No temperature, pressure or recipe is in them (FR-104, FR-105).
var waysDrawn = map[string]func(sketch) []part{
	"flame": flameFusion, "pulled": pulledFromMelt, "flux": fromFlux, "water": fromWater, "pressed": underPressure, "vapour": fromVapour, "skull": skullMelting,
}

// flameFusion is powder that falls through a flame and builds a crystal shaped like a drop.
func flameFusion(k sketch) []part {
	k.closed(theme.White, xy{38, 2}, xy{62, 2}, xy{62, 14}, xy{53, 24}, xy{47, 24}, xy{38, 14})
	k.closed(theme.Metal, xy{38, 7}, xy{62, 7}, xy{62, 14}, xy{53, 24}, xy{47, 24}, xy{38, 14})
	k.box(47, 24, 6, 22, theme.White)
	k.trace(xy{36, 28}, xy{36, 44}, xy{45, 50})
	k.trace(xy{64, 28}, xy{64, 44}, xy{55, 50})
	k.arrow(xy{22, 34}, xy{35, 34}, theme.Seed)
	k.arrow(xy{78, 34}, xy{65, 34}, theme.Heat)
	k.closed(theme.Melt, xy{45, 49}, xy{55, 49}, xy{60, 58}, xy{58, 66}, xy{42, 66}, xy{40, 58})
	k.dots(.9, theme.Black, xy{50, 28}, xy{49, 34}, xy{51, 40}, xy{50, 46}, xy{49, 53}, xy{51, 58})
	k.closed(theme.Boule, xy{46, 90}, xy{43, 80}, xy{41.5, 70}, xy{44, 65.5}, xy{50, 64}, xy{56, 65.5}, xy{58.5, 70}, xy{57, 80}, xy{54, 90})
	k.box(46, 90, 8, 9, theme.Metal)
	k.arrow(xy{70, 78}, xy{70, 95}, theme.Black)
	return []part{{xy{61, 9}, "powder"}, {xy{78, 34}, "two gases that burn"}, {xy{59, 58}, "the flame"}, {xy{57.5, 75}, "the crystal: a boule"}, {xy{71, 88}, "slowly lowered"}}
}

// pulledFromMelt is a seed that touches a melt and is drawn up as it turns.
func pulledFromMelt(k sketch) []part {
	k.box(48.5, 2, 3, 26, theme.Metal)
	k.box(48, 28, 4, 5, theme.Seed)
	k.closed(theme.Boule, xy{48, 33}, xy{52, 33}, xy{61, 42}, xy{61, 66}, xy{39, 66}, xy{39, 42})
	k.closed(theme.Melt, xy{22, 64}, xy{39, 64}, xy{40, 67}, xy{60, 67}, xy{61, 64}, xy{78, 64}, xy{78, 90}, xy{22, 90})
	k.closed(theme.Metal, xy{17, 56}, xy{22, 56}, xy{22, 90}, xy{78, 90}, xy{78, 56}, xy{83, 56}, xy{83, 96}, xy{17, 96})
	k.arrow(xy{33, 24}, xy{33, 6}, theme.Black)
	k.trace(xy{43, 15}, xy{45, 18.5}, xy{50, 20}, xy{55, 18.5}, xy{57, 15})
	k.closed(theme.Black, xy{57, 11.5}, xy{59.5, 16.5}, xy{54.5, 16.5})
	for _, b := range []float64{62, 72, 82, 92} {
		k.dots(2.6, theme.Boule, xy{12, b}, xy{88, b})
	}
	return []part{{xy{51, 6}, "drawn up while it turns"}, {xy{52, 30}, "a seed crystal"}, {xy{61, 50}, "the growing crystal"}, {xy{74, 72}, "the melt"}, {xy{90.5, 82}, "heat"}}
}

// fromFlux is a stone dissolved in a molten salt, out of which crystals come as it cools.
func fromFlux(k sketch) []part {
	k.box(12, 10, 76, 86, theme.White)
	k.box(17, 15, 66, 76, theme.Heat)
	k.closed(theme.Metal, xy{26, 28}, xy{31, 28}, xy{31, 80}, xy{69, 80}, xy{69, 28}, xy{74, 28}, xy{74, 85}, xy{26, 85})
	k.box(24, 23, 52, 5, theme.Metal)
	k.box(31, 36, 38, 44, theme.Seed)
	for _, c := range [][3]float64{{39, 72, 6}, {52, 74, 5}, {62, 71, 7}, {47, 63, 4}} {
		k.crystal(c[0], c[1], c[2], theme.Crystal)
	}
	k.dots(1, theme.Black, xy{36, 44}, xy{43, 50}, xy{57, 46}, xy{64, 54}, xy{50, 42}, xy{38, 56}, xy{57, 59})
	return []part{{xy{76, 25}, "a closed crucible"}, {xy{66, 44}, "a molten salt: the flux"}, {xy{64, 54}, "what the stone is made of"}, {xy{68.5, 71}, "crystals, as it cools"}, {xy{80, 88}, "a furnace"}}
}

// fromWater is hot water in a closed vessel that carries the material from the feed to seeds.
func fromWater(k sketch) []part {
	const split = 2 // the line down a plate
	k.box(28, 4, 44, 92, theme.Metal)
	k.box(35, 14, 30, 75, theme.Seed)
	k.box(24, 4, 52, 9, theme.Black)
	for _, a := range []float64{41, 50, 59} {
		k.trace(xy{a, 14}, xy{a, 20})
		k.box(a-2.6, 20, 5.2, 22, theme.Crystal)
		k.edged(theme.White, split, xy{a - .7, 20}, xy{a + .7, 20}, xy{a + .7, 42}, xy{a - .7, 42})
	}
	k.box(35, 56, 12, 2.5, theme.Black)
	k.box(53, 56, 12, 2.5, theme.Black)
	k.arrow(xy{50, 71}, xy{50, 47}, theme.White)
	for _, c := range [][3]float64{{39, 85, 4}, {47, 84, 5}, {56, 85, 4.4}, {62, 85.5, 3}, {43, 78, 3.4}, {52, 77.5, 3.4}, {59, 78.5, 3.4}} {
		k.crystal(c[0], c[1], c[2], theme.Melt)
	}
	return []part{{xy{74, 8}, "a sealed steel vessel"}, {xy{61.6, 32}, "crystals on seeds"}, {xy{64, 50}, "hot water under pressure"}, {xy{52, 64}, "it carries the material up"}, {xy{62, 79}, "the feed"}}
}

// underPressure is carbon that dissolves in a molten metal and settles on a seed.
func underPressure(k sketch) []part {
	const sides, split = 4, 2
	anvil := []xy{{-14, -49}, {14, -49}, {14, -39}, {19, -24.5}, {-19, -24.5}, {-14, -39}}
	for turn := range sides {
		sin, cos := math.Sincos(math.Pi / 2 * float64(turn))
		put := func(p xy) xy { return xy{50 + p[0]*cos - p[1]*sin, 50 + p[0]*sin + p[1]*cos} }
		var ring []xy
		for _, p := range anvil {
			ring = append(ring, put(p))
		}
		k.closed(theme.Metal, ring...)
		k.arrow(put(xy{0, -47}), put(xy{0, -29}), theme.Boule)
	}
	k.box(26.5, 26.5, 47, 47, theme.White)
	k.box(33, 32, 34, 10, theme.Black)
	k.box(33, 42, 34, 26, theme.Melt)
	k.dots(1.1, theme.Black, xy{41, 46}, xy{50, 48}, xy{59, 46}, xy{46, 53}, xy{55, 54})
	k.closed(theme.Seed, xy{50, 56}, xy{57, 62}, xy{54, 68}, xy{46, 68}, xy{43, 62})
	k.edged(theme.White, split, xy{50, 65}, xy{51.6, 66.5}, xy{51, 68}, xy{49, 68}, xy{48.4, 66.5})
	return []part{{xy{64, 20}, "a press on every side"}, {xy{67, 36}, "carbon"}, {xy{66, 50}, "molten metal"}, {xy{56, 62}, "the growing diamond"}, {xy{51, 67}, "a diamond seed"}}
}

// fromVapour is a gas that is broken up so that its carbon settles on plates of diamond.
func fromVapour(k sketch) []part {
	const round = 30 // points of the glow
	k.box(14, 12, 72, 80, theme.White)
	k.arrow(xy{50, 0}, xy{50, 17}, theme.Heat)
	k.closed(theme.Plasma, around(50, 42, 25, 17, round, 0)...)
	k.dots(1.6, theme.White, xy{38, 38}, xy{48, 34}, xy{58, 39}, xy{43, 46}, xy{54, 48}, xy{64, 44})
	k.dots(1.5, theme.Black, xy{36, 60}, xy{44, 63}, xy{52, 61}, xy{60, 64}, xy{67, 60})
	for _, a := range []float64{28, 44, 60} {
		k.box(a, 67, 12, 6, theme.Seed)
		k.box(a, 73, 12, 3, theme.White)
	}
	k.box(22, 76, 56, 6, theme.Metal)
	k.box(44, 82, 12, 10, theme.Metal)
	k.arrow(xy{80, 86}, xy{95, 86}, theme.Heat)
	return []part{{xy{51, 5}, "a gas that holds carbon"}, {xy{74, 40}, "a glowing plasma breaks it up"}, {xy{67, 60}, "atoms of carbon"}, {xy{71, 70}, "new diamond"}, {xy{71, 74.6}, "a thin plate of diamond"}}
}

// skullMelting is a melt that only its own cold crust can hold.
func skullMelting(k sketch) []part {
	k.box(24, 20, 52, 66, theme.Metal)
	k.box(30, 26, 40, 54, theme.Heat)
	for i, low := range []float64{0, 6, 0} {
		a := 34 + 12*float64(i)
		k.closed(theme.White, xy{a, 79}, xy{a, 52 + low}, xy{a + 5, 44 + low}, xy{a + 10, 52 + low}, xy{a + 10, 79})
	}
	k.box(16, 20, 7, 66, theme.Chilled)
	k.box(77, 20, 7, 66, theme.Chilled)
	k.box(16, 86, 68, 7, theme.Chilled)
	for _, b := range []float64{26, 38, 50, 62, 74} {
		k.dots(3.4, theme.Melt, xy{9, b}, xy{91, b})
	}
	return []part{{xy{94, 26}, "a coil heats it from outside"}, {xy{83, 42}, "pipes cooled by water"}, {xy{73, 54}, "a crust that stays solid"}, {xy{66, 40}, "the melt"}, {xy{67, 70}, "crystals, as it cools"}}
}
