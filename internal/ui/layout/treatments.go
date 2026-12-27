package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Treatments is where the parts of the subject's pages sit. Where a page's parts depend on
// how many photographs and stones it has, a function here places them.
type Treatments struct {
	Opening Told // what the subject is, over its four parts
	Cards   []image.Rectangle
	Ways    []image.Rectangle // the last is for the stones never grown
	Kinds   []image.Rectangle // those of inclusions with photographs
	Copies  Copies
	Said    []atlas.Column // what the articles say, a name beside its sentence
	Apart   Apart
}

// Known is one stone's page: its photograph and the columns that its groups stand in.
type Known struct {
	Photo   image.Rectangle
	Columns []KnownColumn
}

// KnownColumn holds some of the groups by their places: Names is how wide their buttons are.
type KnownColumn struct {
	Box             image.Rectangle
	Groups          []int
	Names, Px, Step int
}

// Copies is a stone beside what stands in for it. Named is how wide the names are, Scales
// where the scales are; Figures says that the digits have a column beside each scale.
type Copies struct {
	Photo   image.Rectangle
	Named   int
	Scales  [2]image.Rectangle
	Room    int // of the scale itself
	Figures bool
	Rows    image.Rectangle
	Tallest int // a row
}

// Apart is what is grown beside what is copied. Shots are the photographs of a side, Words
// its sentence, Twice the bar over the name that is said of both.
type Apart struct {
	Sides  [2]ApartSide
	Twice  int // from what is over it to its bar
	Photo  image.Point
	Px     int
	Step   int
	Behind int // from the one sentence to the next
}

// ApartSide is one of the two.
type ApartSide struct {
	Bar   image.Rectangle
	Shots []image.Rectangle
	Words image.Point
	Room  int
}

// cardGap is between the cards of a list, partGap between the parts of a page.
const (
	cardGap = 18
	partGap = 20
)

// Under is what a page has from y down to its buttons.
func (g Geometry) Under(y int) image.Rectangle {
	x, w := g.Across()
	return image.Rect(x, y, x+w, g.End())
}

func (g *Geometry) treatments() {
	x, w := g.Across()
	page := g.Under(atlas.PageTop)
	t := Treatments{Opening: Told{Column: atlas.Column{X: x, Room: w, TitleY: 204}, Lines: 3, Px: atlas.LabelPx, Step: 54}}
	t.Said = atlas.Columned(rect(x, atlas.PageTop, w, 0), 1)
	if g.Wide() {
		t.Cards, t.Ways, t.Kinds = atlas.Grid(page, 3, 4, cardGap), atlas.Grid(page, 4, 2, cardGap), atlas.Grid(page, 4, 3, cardGap)
	} else {
		t.Cards, t.Ways, t.Kinds = atlas.Grid(page, 2, 6, cardGap), atlas.Grid(page, 2, 4, cardGap), atlas.Grid(page, 3, 4, cardGap)
	}
	t.Copies, t.Apart = g.copies(), g.apart()
	g.Treatments = t
}

// Known is the page of a stone that some treatments are told of, each a button: they stand
// beside its photograph, held upright as far down as they need.
func (g Geometry) Known(treatments int) Known {
	const half, photo, over = 1020, 290, 20
	page := g.Under(atlas.PageTop)
	if g.Wide() {
		left, right := page, page
		left.Max.X, right.Min.X = left.Min.X+half, right.Max.X-half
		shot := right
		shot.Max.Y = shot.Min.Y + photo
		right.Min.Y = shot.Max.Y + over
		return Known{shot, []KnownColumn{{left, []int{0, 1}, 340, 36, 45}, {right, []int{2, 3}, 400, 36, 45}}}
	}
	const shotW, shotH, aside, foot, bar, row = 520, 400, 30, 590, 68, 136
	first, rest := page, page
	first.Min.X, first.Max.Y = page.Min.X+shotW+aside, max(foot, page.Min.Y+bar+treatments*row)
	rest.Min.Y = first.Max.Y + over
	return Known{rect(page.Min.X, page.Min.Y, shotW, shotH), []KnownColumn{{first, []int{0}, 290, 36, 44}, {rest, []int{1, 2, 3}, 520, 38, 48}}}
}

func (g *Geometry) copies() Copies {
	const photoW, photoH, side, over, apart, last, tallest = 210, 152, 160, 50, 50, 20, 170
	page := g.Under(atlas.PageTop)
	c := Copies{Photo: rect(page.Min.X, page.Min.Y+4, photoW, photoH), Named: 660, Figures: true, Tallest: tallest}
	digits := 250
	if !g.Wide() {
		c.Named, digits, c.Figures = 500, 0, false
	}
	block := (page.Dx() - c.Named - 2*apart) / 2
	c.Room = block - digits - last
	for i := range c.Scales {
		c.Scales[i] = rect(page.Min.X+c.Named+apart+i*(block+apart), page.Min.Y, block, side+36)
	}
	c.Rows = page
	c.Rows.Min.Y += side + over
	return c
}

func (g *Geometry) apart() Apart {
	const gap, bar, down, between = 40, atlas.HeadBar, 72, 20
	photo, words := 220, 222
	a := Apart{Twice: -10, Photo: image.Pt(260, 420), Px: 38, Step: 48, Behind: 4}
	if !g.Wide() {
		photo, words = 330, 316
		a.Twice, a.Photo.X, a.Px, a.Step, a.Behind = 30, 400, atlas.LabelPx, 56, 20
	}
	for i, r := range atlas.Grid(g.Under(atlas.PageTop), 2, 1, gap) {
		one := ApartSide{Bar: rect(r.Min.X, r.Min.Y, r.Dx(), bar), Words: image.Pt(r.Min.X, r.Min.Y+down+photo+words), Room: r.Dx()}
		one.Shots = atlas.Grid(rect(r.Min.X, r.Min.Y+down, r.Dx(), photo), 2, 1, between)
		a.Sides[i] = one
	}
	return a
}

// Quarters are the four parts of the subject under a line at y.
func (g Geometry) Quarters(y int) []image.Rectangle {
	if g.Wide() {
		return atlas.Grid(g.Under(y), 2, 2, partGap)
	}
	return atlas.Grid(g.Under(y), 1, 4, partGap)
}

// Without are n kinds of which no photograph is held, two side by side; the last of an odd
// number is as wide as both.
func (g Geometry) Without(n int) []image.Rectangle {
	const across = 2
	all := atlas.Grid(g.Under(atlas.PageTop), across, (n+1)/across, cardGap)
	if n%across == 1 {
		all[n-1].Max.X = all[n].Max.X
	}
	return all[:n]
}

// Stones are where the stones of a page stand: a heading over buttons; where Tiles says
// so, over photographs with a name.
type Stones struct {
	Bar   image.Rectangle
	Boxes []image.Rectangle
	Tiles bool
}

// buttoned are as many buttons of a height as r has room for, no more than n.
func buttoned(r image.Rectangle, across, high, apart, n int) []image.Rectangle {
	const over = 64 // from a bar's top to what is under it
	bar := rect(r.Min.X, r.Min.Y, r.Dx(), atlas.HeadBar)
	in := r
	in.Min.Y = bar.Min.Y + over
	down := min((in.Dy()+apart)/(high+apart), (n+across-1)/across)
	in.Max.Y = in.Min.Y + down*(high+apart) - apart
	all := atlas.Grid(in, across, down, apart)
	return all[:min(n, len(all))]
}

// KindParts are where the parts of the page of one treatment, way or inclusion sit. A caption
// stands under or beside each photograph.
type KindParts struct {
	Shots    []image.Rectangle
	Captions []atlas.Passage
	Drawing  image.Rectangle
	Words    image.Rectangle
	Stones   Stones
}

func under(shot image.Rectangle, foot int) atlas.Passage {
	const down = 42
	return atlas.Passage{Column: atlas.Column{X: shot.Min.X, Room: shot.Dx(), TitleY: shot.Max.Y + down}, Foot: foot}
}

// halved parts r into a photograph of a share in hundredths and its caption beside that.
func halved(r image.Rectangle, share int) (image.Rectangle, atlas.Passage) {
	const gap, down, whole = 16, 34, 100
	shot := r
	shot.Max.X = r.Min.X + r.Dx()*share/whole
	return shot, atlas.Passage{Column: atlas.Column{X: shot.Max.X + gap, Room: r.Max.X - shot.Max.X - gap, TitleY: r.Min.Y + down}, Foot: r.Max.Y}
}

// Treatment places a treatment with so many photographs and stones.
func (g Geometry) Treatment(shots, stones int) (p KindParts) {
	page := g.Under(atlas.PageTop)
	if g.Wide() {
		return g.treatmentWide(page, shots, stones)
	}
	const (
		w, tall, caption          = 720, 700, 126
		aside, row, most, tilesIn = 30, 106, 6, 5
		buttons, many, under1     = 4, 10, 14
		high, gap                 = 92, 14
	)
	said, end := page, page.Min.Y
	across, deep := buttons, min((stones+buttons-1)/buttons, most)
	if shots > 0 {
		each := tall/shots - caption
		for i := range shots {
			r := rect(page.Min.X, page.Min.Y+i*(each+caption), w, each)
			p.Shots, p.Captions = append(p.Shots, r), append(p.Captions, under(r, r.Max.Y+caption))
		}
		end += tall
		said.Min.X, across = page.Min.X+w+aside, 2
		deep = min((stones+1)/across, most)
	}
	const over = 66
	if shots > 0 || stones > many {
		said.Max.Y = said.Min.Y + over + deep*row
		p.Stones.Boxes = buttoned(said, across, high, gap, stones)
	} else {
		if across = stones; stones > buttons {
			across = (stones + 1) / 2
		}
		said.Max.Y = said.Min.Y + over + tilesIn*row
		p.Stones.Boxes, p.Stones.Tiles = tiled(said, across, stones), true
	}
	p.Stones.Bar = rect(said.Min.X, said.Min.Y, said.Dx(), atlas.HeadBar)
	p.Words = image.Rect(page.Min.X, max(end, said.Max.Y)+under1, page.Max.X, page.Max.Y)
	return p
}

// tiled are n photographs with names that fill r under its bar.
func tiled(r image.Rectangle, across, n int) []image.Rectangle {
	const over, gap = 66, 16
	r.Min.Y += over
	return atlas.Grid(r, across, (n+across-1)/across, gap)[:n]
}
