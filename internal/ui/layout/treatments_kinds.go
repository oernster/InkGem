package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// The left half of a wide page and where the words beside it start.
const (
	leftHalf = 900
	wordsX   = 970
	// smallGap is between buttons as low as those of a page's ways to others.
	smallGap = 10
)

// treatmentWide is Treatment with the words beside the photographs and the stones.
func (g Geometry) treatmentWide(page image.Rectangle, shots, stones int) (p KindParts) {
	const tall, whole = 300, 482
	left := page
	left.Max.X = left.Min.X + leftHalf
	for _, r := range atlas.Grid(rect(left.Min.X, left.Min.Y, leftHalf, tall), max(shots, 1), 1, partGap)[:shots] {
		p.Shots, p.Captions = append(p.Shots, r), append(p.Captions, under(r, left.Min.Y+whole))
	}
	if shots > 0 {
		left.Min.Y += whole
		p.Stones.Boxes = buttoned(left, 2, atlas.LeadTall, smallGap, stones)
	} else {
		const few, some = 4, 9 // under so many stand in one column; in two
		across := 3
		switch {
		case stones < few:
			across = 1
		case stones < some:
			across = 2
		}
		p.Stones.Boxes, p.Stones.Tiles = tiled(left, across, stones), true
	}
	p.Stones.Bar = rect(left.Min.X, left.Min.Y, leftHalf, atlas.HeadBar)
	p.Words = image.Rect(wordsX, page.Min.Y, page.Max.X, page.Max.Y)
	return p
}

// WayInside is from the edge of the box of a way of growing to its drawing.
const WayInside = 12

// Way places a way of growing: its drawing with the names of its parts, the stones grown so,
// some of its photographs and what is said of it.
func (g Geometry) Way(shots, stones int) (p KindParts) {
	page := g.Under(atlas.PageTop)
	if g.Wide() {
		const drawn, deep, across, share, over = 504, 3, 2, 55, 12
		p.Drawing = rect(page.Min.X, page.Min.Y, leftHalf, drawn)
		left := rect(page.Min.X, p.Drawing.Max.Y+partGap, leftHalf, 64+deep*(atlas.LeadTall+smallGap))
		p.Stones = Stones{Bar: rect(left.Min.X, left.Min.Y, leftHalf, atlas.HeadBar), Boxes: buttoned(left, across, atlas.LeadTall, smallGap, stones)}
		last := p.Stones.Boxes[len(p.Stones.Boxes)-1]
		shot, caption := halved(image.Rect(left.Min.X, last.Max.Y+smallGap+over, left.Max.X, page.Max.Y), share)
		p.Shots, p.Captions = []image.Rectangle{shot}, []atlas.Passage{caption}
		p.Words = image.Rect(wordsX, page.Min.Y, page.Max.X, page.Max.Y)
		return p
	}
	const (
		drawn, aside, gap, below = 568, 30, 8, 8
		most, down, tall, words  = 2, 22, 230, 276
		half                     = 50
	)
	p.Drawing = rect(page.Min.X, page.Min.Y, leftHalf, drawn)
	side := image.Rect(p.Drawing.Max.X+aside, page.Min.Y, page.Max.X, p.Drawing.Max.Y+below)
	p.Stones = Stones{Bar: rect(side.Min.X, side.Min.Y, side.Dx(), atlas.HeadBar), Boxes: buttoned(side, 1, atlas.LeadTall, gap, stones)}
	for _, r := range atlas.Grid(rect(page.Min.X, p.Drawing.Max.Y+down, page.Dx(), tall), min(shots, most), 1, partGap) {
		shot, caption := halved(r, half)
		p.Shots, p.Captions = append(p.Shots, shot), append(p.Captions, caption)
	}
	p.Words = image.Rect(page.Min.X, p.Drawing.Max.Y+words, page.Max.X, page.Max.Y)
	return p
}

// Inclusion places a kind of inclusion: a large photograph, two small ones where there are,
// what is said of it and the stones it is said of. The captions follow the photographs.
func (g Geometry) Inclusion(shots, stones int) (p KindParts) {
	const small, smallUnder = 2, 48 // photographs beside the large one; from its credit to them
	page := g.Under(atlas.PageTop)
	few := min(shots-1, small)
	if g.Wide() {
		const w, tall, share, x, high, gap, over = 1240, 700, 46, 1320, 92, 14, 158
		large := rect(page.Min.X, page.Min.Y, w, tall)
		p.Shots, p.Captions = []image.Rectangle{large}, []atlas.Passage{under(large, page.Max.Y)}
		const lines = 122 // what the caption takes
		for i := range max(few, 0) {
			each := (w - partGap) / small
			shot, caption := halved(image.Rect(page.Min.X+i*(each+partGap), large.Max.Y+lines, page.Min.X+i*(each+partGap)+each, page.Max.Y), share)
			p.Shots, p.Captions = append(p.Shots, shot), append(p.Captions, caption)
		}
		side := image.Rect(x, page.Max.Y-over-max(0, (stones+1)/small-1)*(high+gap), page.Max.X, page.Max.Y)
		if limit := page.Min.Y + page.Dy()/small; side.Min.Y < limit {
			side.Min.Y = limit
		}
		p.Stones = Stones{Bar: rect(x, side.Min.Y, side.Dx(), atlas.HeadBar), Boxes: buttoned(side, small, high, gap, stones)}
		p.Words = image.Rect(x, page.Min.Y, page.Max.X, side.Min.Y-smallUnder/small)
		return p
	}
	const tall, foot, from, each, share, high, gap = 860, 1490, 1500, 500, 40, 84, 12
	const words = 122 // from the photograph to what is said of it
	large := rect(page.Min.X, page.Min.Y, page.Dx(), tall)
	p.Shots, p.Captions = []image.Rectangle{large}, []atlas.Passage{under(large, large.Max.Y+words)}
	low := image.Rect(page.Min.X, from, page.Max.X, page.Max.Y)
	for range max(few, 0) {
		r := low
		r.Max.X = r.Min.X + each
		shot, caption := halved(r, share)
		p.Shots, p.Captions, low.Min.X = append(p.Shots, shot), append(p.Captions, caption), r.Max.X+partGap
	}
	across := max(1, low.Dx()/each)
	p.Stones = Stones{Bar: rect(low.Min.X, low.Min.Y, low.Dx(), atlas.HeadBar), Boxes: buttoned(low, across, high, gap, stones)}
	p.Words = image.Rect(page.Min.X, large.Max.Y+words, page.Max.X, foot)
	return p
}

// StoneList are the places of the stones on a page of a list of them.
func (g Geometry) StoneList() []image.Rectangle {
	const wideAcross, wideDown, tallAcross, tallDown, gap = 4, 8, 3, 12, 14
	if g.Wide() {
		return atlas.Grid(g.Under(atlas.PageTop), wideAcross, wideDown, gap)
	}
	return atlas.Grid(g.Under(atlas.PageTop), tallAcross, tallDown, gap)
}
