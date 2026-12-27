package paint

import (
	"image"
	"image/color"
	"math"
	"strconv"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	shared "remarkablepro-common/ui/theme"

	"inkgem/internal/ui/theme"
)

// spot is a point of the drawing of how gemstones form, in parts of its width and its height.
type spot = [2]float64

// section is that drawing in its place.
type section struct {
	*sheet
	r image.Rectangle
}

func (c section) at(p spot) (x, y float64) {
	return float64(c.r.Min.X) + p[0]*float64(c.r.Dx()), float64(c.r.Min.Y) + p[1]*float64(c.r.Dy())
}

func (c section) all(of []spot) [][2]float64 {
	out := make([][2]float64, len(of))
	for i, p := range of {
		out[i][0], out[i][1] = c.at(p)
	}
	return out
}

const inkWide = 4

// shape is a filled one with a black line round it.
func (c section) shape(fill color.RGBA, of ...spot) {
	at := c.all(append(of, of[0]))
	c.Polygon(at, fill)
	screens.Strokes(c.Canvas, theme.Black, inkWide, at)
}

// curve is a smooth line through some points.
func (c section) curve(col color.RGBA, wide float64, of ...spot) {
	screens.Strokes(c.Canvas, col, wide, c.all(smooth(of)))
}

// smooth has as many points again between each two, on a curve through them all.
func smooth(of []spot) (out []spot) {
	const between = 10
	q := append(append([]spot{of[0]}, of...), of[len(of)-1])
	for i := 1; i < len(q)-2; i++ {
		a, b, c, d := q[i-1], q[i], q[i+1], q[i+2]
		for j := range between {
			t := float64(j) / between
			var p spot
			for k := range p {
				p[k] = (2*b[k] + (c[k]-a[k])*t + (2*a[k]-5*b[k]+4*c[k]-d[k])*t*t + (3*b[k]-a[k]-3*c[k]+d[k])*t*t*t) / 2
			}
			out = append(out, p)
		}
	}
	return append(out, of[len(of)-1])
}

// numbered is the number of a way on a disc of its colour.
func (s *sheet) numbered(x, y, r float64, i int, fill color.RGBA) {
	const edge, px, up = 4, 40, 14
	s.Disc(x, y, r+edge/2, theme.Black)
	s.Disc(x, y, r-edge/2, fill)
	s.StyledText(strconv.Itoa(i+1), int(x), int(y)+up, px, canvas.SansBold, shared.On(fill), canvas.Middle)
}

// The outline of the ground from the sea to the plain, the body of molten rock with its pipe to
// the top and the pipe from the mantle.
var (
	groundTop = []spot{{0, .47}, {.10, .45}, {.17, .36}, {.20, .33}, {.26, .31}, {.30, .30}, {.345, .13}, {.375, .13}, {.42, .30}, {.50, .31}, {.56, .30}, {.60, .22}, {.64, .27}, {.68, .19}, {.72, .30}, {.78, .32}, {.82, .32}, {.835, .355}, {.875, .355}, {.89, .32}, {1, .32}}
	molten    = []spot{{.31, .60}, {.33, .53}, {.352, .50}, {.356, .14}, {.364, .14}, {.368, .50}, {.40, .52}, {.425, .58}, {.43, .66}, {.40, .72}, {.34, .72}, {.315, .67}}
	mantled   = []spot{{.772, .325}, {.80, .325}, {.791, .50}, {.789, .90}, {.784, .90}, {.782, .50}}
	workshop  = []spot{{.925, .32}, {.925, .235}, {.945, .20}, {.945, .235}, {.965, .20}, {.965, .235}, {.985, .20}, {.985, .32}}
	// numbers are where the number of each way stands.
	numbers = []spot{{.60, .91}, {.372, .62}, {.52, .505}, {.262, .605}, {.645, .72}, {.215, .245}, {.105, .39}, {.855, .415}, {.955, .385}}
)

// ground draws a cut through the ground with the nine ways numbered in it. It is ours, not to
// scale and drawn to no place.
func (s *sheet) ground(r image.Rectangle) {
	c := section{s, r}
	c.shape(theme.Rock, append(append([]spot(nil), groundTop...), spot{1, .82}, spot{0, .82})...)
	c.shape(theme.Mantle, spot{0, .82}, spot{1, .82}, spot{1, 1}, spot{0, 1})
	c.sea()
	c.shape(theme.Molten, molten...)
	c.veins()
	c.folds()
	c.shape(theme.Pipe, mantled...)
	c.sky()
	c.shape(theme.White, workshop...)
	x, y := c.at(spot{.945, .262})
	c.Panel(image.Rect(int(x), int(y), int(x+.02*float64(r.Dx())), int(y+.058*float64(r.Dy()))), 0, tileEdge, theme.Molten, theme.Black)
	for i, n := range numbers {
		const disc = 28
		x, y := c.at(n)
		s.numbered(x, y, disc, i, theme.White)
	}
	c.words()
	s.Outline(r, inkWide, theme.Black)
}

// sea draws the water, what is laid down under it and a shell on its floor.
func (c section) sea() {
	const line = 3
	for _, d := range []float64{.05, .10, .15} {
		c.curve(theme.Black, line, spot{0, .47 + d}, spot{.10, .45 + d}, spot{.17, .40 + d}, spot{.23, .37 + d*.9})
	}
	c.shape(theme.Sea, spot{0, .33}, spot{.185, .33}, spot{.17, .36}, spot{.10, .45}, spot{0, .47})
	const wide, tall, twelfths = 34, 26, 12
	x, y := c.at(spot{.055, .435})
	rim := func(i int) [2]float64 {
		sin, cos := math.Sincos(math.Pi * float64(i) / twelfths)
		return [2]float64{x + wide*cos, y - tall*sin}
	}
	var shell [][2]float64
	for i := range twelfths + 1 {
		shell = append(shell, rim(i))
	}
	shell = append(shell, rim(0))
	c.Polygon(shell, theme.White)
	screens.Strokes(c.Canvas, theme.Black, inkWide, shell)
	for i := line; i < twelfths-1; i += 2 {
		screens.Strokes(c.Canvas, theme.Black, line, [][2]float64{{x, y}, rim(i)})
	}
}

// veins draws what leaves the molten rock: pegmatite and hot water.
func (c section) veins() {
	const wide, inner, thin, water = 25, 17, 15, 9
	for _, v := range [][]spot{{{.425, .60}, {.455, .56}, {.47, .50}, {.478, .44}}, {{.43, .65}, {.47, .63}, {.505, .58}}} {
		c.curve(theme.Black, wide, v...)
		c.curve(theme.Pegmatite, inner, v...)
	}
	for _, v := range [][]spot{{{.325, .54}, {.30, .47}, {.295, .40}, {.28, .33}}, {{.315, .60}, {.28, .55}, {.255, .47}, {.25, .41}}} {
		c.curve(theme.Black, thin, v...)
		c.curve(theme.HotWater, water, v...)
	}
}

// folds draws the layers of rock that heat and pressure made again.
func (c section) folds() {
	const layers, thick, first, step = 5, 9, .36, .075
	for i := range layers {
		v, col, wide := first+float64(i)*step, theme.Black, float64(inkWide)
		if i%2 > 0 {
			col, wide = theme.Folded, thick
		}
		c.curve(col, wide, spot{.555, v + .05}, spot{.585, v - .02}, spot{.615, v + .05}, spot{.645, v - .03}, spot{.675, v + .05}, spot{.705, v - .03}, spot{.735, v + .05})
	}
}

// sky draws what falls from it, a cloud with its rain and the smoke of the mountain.
func (c section) sky() {
	const trail, stone = 7, 18
	for i, d := range []float64{-.02, 0, .02} {
		screens.Strokes(c.Canvas, theme.Falling, trail, c.all([]spot{{.945 + float64(i)*.008, .02 + d}, {.882 + float64(i)*.004, .21 + d}}))
	}
	x, y := c.at(spot{.878, .235})
	c.Disc(x, y, stone, theme.Black)

	x, y = c.at(spot{.225, .075})
	puffs := [][3]float64{{-52, 6, 28}, {0, -8, 38}, {50, 6, 28}}
	for _, p := range puffs {
		c.puff(x+p[0], y+p[1], p[2], theme.White)
	}
	const half, over, under, rain, drops, apart, drop = 56, 2, 32, 5, 6, 20, 40
	c.Fill(image.Rect(int(x)-half, int(y)+over, int(x)+half, int(y)+under), theme.White)
	foot := y + under + over
	screens.Strokes(c.Canvas, theme.Black, inkWide, [][2]float64{{x - half, foot}, {x + half, foot}})
	for i := range drops {
		from := x - half + apart/2 + float64(apart*i)
		screens.Strokes(c.Canvas, theme.HotWater, rain, [][2]float64{{from, foot + apart*2/3}, {from - apart/2, foot + apart*2/3 + drop}})
	}
	for i, u := range []float64{.35, .36, .372} {
		x, y := c.at(spot{u, .095})
		c.puff(x+34*float64(i), y-17*float64(i), 13+6*float64(i), theme.Smoke)
	}
}

func (c section) puff(x, y, r float64, fill color.RGBA) {
	c.Disc(x, y, r+inkWide/2, theme.Black)
	c.Disc(x, y, r-inkWide/2, fill)
}

// words names the parts of the drawing, fewer where it is narrow.
func (c section) words() {
	px, igneous, metamorphic := 32, spot{.37, .775}, spot{.645, .797}
	if !c.g.Wide() {
		px, igneous, metamorphic = 30, spot{.30, .775}, spot{.61, .797}
	}
	c.tag("the crust", spot{.075, .775}, 32)
	c.tag("the mantle", spot{.085, .925}, 32)
	c.tag("sea", spot{.05, .29}, 32)
	c.tag("igneous: once molten", igneous, px)
	c.tag("metamorphic: remade by heat", metamorphic, px)
	if c.g.Wide() {
		c.tag("pegmatite", spot{.507, .685}, px)
		c.tag("hot water in cracks", spot{.185, .705}, px)
		c.tag("a pipe that carried", spot{.89, .60}, px)
		c.tag("diamonds up", spot{.89, .655}, px)
	}
}

// tag is a few words on white.
func (c section) tag(words string, at spot, px int) {
	const side, over, tall, down = 10, 27, 40, 3
	fx, fy := c.at(at)
	x, y, half := int(fx), int(fy), c.WidthOf(words, px, canvas.Sans)/2+side
	c.Fill(image.Rect(x-half, y-over, x+half, y-over+tall), theme.White)
	c.Label(words, image.Pt(x, y+down), half+half, px, canvas.Sans, canvas.Middle)
}
