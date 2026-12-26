package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Crystals is where the parts of the pages of the crystals sit.
type Crystals struct {
	Title atlas.Column
	// Systems, Lattices and Structures are the cards of those pages. Beside is how wide the
	// drawing of a system is at the left of its words; nothing where it is over them.
	Systems, Lattices, Structures []image.Rectangle
	Beside                        int
	// Words is under the lattices; no Room where they stand beside the title instead.
	Words atlas.Column
	// Halves and Quarters are the buttons along the foot.
	Halves, Quarters []image.Rectangle

	// Drawing is one crystal's; Of its name with the figures and the words under that down
	// to Foot. Its buttons stand between the arrows.
	Drawing        image.Rectangle
	Of             atlas.Column
	Foot           int
	Earlier, Later image.Rectangle
	Strip          []image.Rectangle
}

func (g *Geometry) crystals() {
	const (
		title, top, foot   = 200, 232, 20 // the last from the cards to the buttons
		near, nearer, wide = 18, 14, 60
		tall, arrow, apart = 96, 110, 16
		wideRow, tallRow   = 1284, 1842
	)
	x, w, row := atlas.Margin, g.Room(), wideRow
	if !g.Wide() {
		x, w, row = atlas.Side, atlas.SideRoom, tallRow
	}
	cards, strip := image.Rect(x, top, x+w, row-foot), rect(x, row, w, tall)
	c := Crystals{
		Title:  atlas.Column{X: x, Room: w, TitleY: title},
		Halves: atlas.Grid(strip, 2, 1, apart), Quarters: atlas.Grid(strip, 4, 1, apart),
		Foot: cards.Max.Y,
	}
	c.Earlier, c.Later = atlas.Ends(strip, arrow)
	between := image.Rect(c.Earlier.Max.X+apart, row, c.Later.Min.X-apart, row+tall)
	if g.Wide() {
		c.Systems, c.Lattices = carded(cards, near, 4, 3), carded(cards, nearer, 5, 5, 4)
		c.Structures = atlas.Grid(cards, 4, 2, near)
		c.Strip = atlas.Grid(between, 4, 1, apart)
		c.Drawing = rect(x, atlas.PageTop, 1180, 1112)
		c.Of = atlas.Column{X: 1260, Room: 860, TitleY: 212}
	} else {
		const words, wordsUp = 100, 64 // left under the lattices; from the foot to their first line
		c.Beside = 300
		c.Systems = carded(cards, near, 2, 2, 2, 1)
		c.Words = atlas.Column{X: x, Room: w, TitleY: cards.Max.Y - wordsUp}
		cards.Max.Y -= words
		c.Lattices = carded(cards, nearer, 3, 4, 4, 3)
		cards.Max.Y += words
		c.Structures = atlas.Grid(cards, 3, 3, near)
		// The last is wide enough for what comes of asking for an article.
		const last = 350
		says := between
		says.Min.X = says.Max.X - last
		between.Max.X = says.Min.X - apart
		c.Strip = append(atlas.Grid(between, 3, 1, apart), says)
		c.Drawing = rect(x, atlas.PageTop, w, 980)
		c.Of = atlas.Column{X: x, Room: w, TitleY: 1200}
	}
	g.Crystals = c
}

// carded are boxes that fill r, so many in each row, apart from each other.
func carded(r image.Rectangle, apart int, across ...int) (out []image.Rectangle) {
	h := (r.Dy() - (len(across)-1)*apart) / len(across)
	for i, n := range across {
		out = append(out, atlas.Grid(rect(r.Min.X, r.Min.Y+i*(h+apart), r.Dx(), h), n, 1, apart)...)
	}
	return out
}
