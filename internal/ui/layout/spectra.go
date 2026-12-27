package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
)

// Spectra is where the parts of the subject's pages sit.
type Spectra struct {
	Opening   SpectraOpening
	Bands     BandList
	Row       OneRow
	Held      HeldTiles
	Among     HeldTiles // those under the buttons of the elements
	Why       WhyColour
	WhyAlone  WhyColour // of a stone whose bands are not held
	Raman     Charted
	Reflected Charted
	Turned    TurnedList
	Along     Colours // of a stone whose directions are known
	Unplaced  Colours // of one whose are not
}

// SpectraOpening is the page the subject opens on: a photograph, what is said beside it and two
// strips of light over the cards.
type SpectraOpening struct {
	Photo       image.Rectangle
	Says        atlas.Column
	White, Left image.Rectangle
	Cards       []image.Rectangle
}

// BandList is the strips one over another: the names of the stones in Name, their bands' figures
// in Figures, which end at the right.
type BandList struct {
	Legend, Name, Figures atlas.Column
	Rows                  []image.Rectangle // from edge to edge
	Strips                [2]int            // where each strip starts and ends across
}

// OneRow is a stone's strip with what is said of it over another's.
type OneRow struct {
	Says      atlas.Column
	Strip     image.Rectangle
	Sentences atlas.Passage
	Other     atlas.Column
	Under     image.Rectangle // the other's strip
	Scaled    bool            // which has a scale of its own
	Further   atlas.Passage   // the other's sentences, none where it has no room
	Seen      atlas.Passage
}

// HeldTiles is a grid of stones under a line, with buttons between where it is one element's.
type HeldTiles struct {
	Says     atlas.Column
	Elements []image.Rectangle
	Tiles    []image.Rectangle
}

// WhyColour is why a stone has its colour. The sentences go on from the passage beside its
// photograph to those under that.
type WhyColour struct {
	Photo   image.Rectangle
	First   atlas.Column // of the line over the rest
	Foot    int          // of what is beside the photograph, under that line
	Under   []atlas.Passage
	Title   atlas.Column // over the strip
	Strip   image.Rectangle
	Named   atlas.Column
	Others  []image.Rectangle
	Missing atlas.Column
	// MissingFrom is the end that what is not held of a stone with bands is written from.
	MissingFrom canvas.Anchor
}

// Charted is a chart under a line with its figures under it.
type Charted struct {
	Says      atlas.Column
	Chart     image.Rectangle
	Aside     int // what is left of the chart for its figures
	Rows      []Figured
	Sentences atlas.Passage
	Others    []image.Rectangle // small charts, their names over them
	Missing   atlas.Column
}

// saysY is the baseline of the line over a page's parts.
const saysY = 194

func (g *Geometry) spectra() {
	x, w := g.Across()
	at := func(y int) atlas.Column { return atlas.Column{X: x, Room: w, TitleY: y} }
	says := func(y, foot, px int) atlas.Passage { return atlas.Passage{Column: at(y), Foot: foot, Px: px} }
	s := Spectra{Opening: g.spectraOpening(), Bands: g.bandList(), Held: g.heldTiles(0, 0, 6, 3), Among: g.heldTiles(6, 2, 6, 2)}
	const sentencePx, seenPx, high = atlas.SmallPx, 34, 88
	if g.Wide() {
		s.Row = OneRow{Says: at(saysY), Strip: rect(x, 300, w, 240), Sentences: says(796, 890, sentencePx),
			Other: at(942), Under: rect(x, 964, w, 130), Seen: says(1186, g.End(), seenPx)}
		s.Why = WhyColour{Photo: rect(x, atlas.PageTop, 560, 400), First: atlas.Column{X: 640, Room: 1480, TitleY: 192}, Foot: 556,
			Under: []atlas.Passage{says(1012, 1092, sentencePx)}, Title: at(620), Strip: rect(x, 684, w, 130), Missing: atlas.Column{X: x + w, Room: w / 2, TitleY: 620}, MissingFrom: canvas.End,
			Named: at(1134), Others: atlas.Grid(rect(x, 1156, w, high), 6, 1, buttonGap)}
		s.WhyAlone = WhyColour{Photo: rect(x, atlas.PageTop, 900, 910), First: atlas.Column{X: 990, Room: 1130, TitleY: 206}, Foot: 990,
			Named: at(1134), Others: s.Why.Others, Missing: atlas.Column{X: 990, Room: 1130, TitleY: 1050}}
		half := (w - 60) / 2
		s.Raman = Charted{Says: at(190), Chart: rect(x+60, 286, w-60, 584), Aside: 60, Missing: at(1250),
			Rows: []Figured{{atlas.Column{X: x, Room: half, TitleY: 1040}, 56, 1226}, {atlas.Column{X: x + half + 60, Room: half, TitleY: 1040}, 56, 1226}}}
		s.Reflected = Charted{Says: at(192), Chart: rect(x+90, 238, w-90, 710), Aside: 90, Sentences: says(1062, 1110, atlas.LongPx),
			Rows: []Figured{{at(1152), 52, 1220}}, Missing: at(1258)}
	} else {
		s.Held, s.Among = g.heldTiles(0, 0, 4, 5), g.heldTiles(4, 3, 4, 4)
		s.Row = OneRow{Says: at(saysY), Strip: rect(x, 300, w, 300), Sentences: says(860, 1020, sentencePx),
			Other: at(1088), Under: rect(x, 1110, w, 220), Scaled: true, Further: says(1500, 1660, sentencePx), Seen: says(1706, g.End(), seenPx)}
		s.Why = WhyColour{Photo: rect(x, atlas.PageTop, 560, 420), First: atlas.Column{X: 660, Room: 900, TitleY: 192}, Foot: 570,
			Under: []atlas.Passage{says(630, 800, sentencePx), says(1266, 1496, sentencePx)}, Title: at(860), Strip: rect(x, 924, w, 160), Missing: at(1540),
			Named: at(1590), Others: atlas.Grid(rect(x, 1612, w, high+high+buttonGap), 3, 2, buttonGap)}
		s.WhyAlone = WhyColour{Photo: rect(x, atlas.PageTop, w, 760), First: at(980), Foot: 1470,
			Named: at(1590), Others: s.Why.Others, Missing: at(1520)}
		s.Raman = Charted{Says: at(190), Chart: rect(x+60, 286, w-60, 814), Aside: 60, Missing: at(1812), Sentences: says(1690, 1766, 38),
			Rows: []Figured{{at(1280), 58, 1660}}}
		s.Reflected = Charted{Says: at(192), Chart: rect(x+90, 298, w-90, 820), Aside: 90, Sentences: says(1236, 1330, atlas.LongPx),
			Rows: []Figured{{at(1370), 56, 1500}}, Others: atlas.Grid(rect(x, 1570, w, 200), 2, 1, 40), Missing: at(1812)}
	}
	g.Spectra = s
}

func (g *Geometry) spectraOpening() SpectraOpening {
	const (
		to, strip, saysDown       = 40, 56, 46
		betweenStrips, underPhoto = 66, 40
		gap                       = 28
	)
	x, w := g.Across()
	photo, foot := rect(x, atlas.PageTop, 440, 380), 1396
	if !g.Wide() {
		photo, foot = rect(x, atlas.PageTop, 420, 400), 1926
	}
	beside := image.Rect(photo.Max.X+to, photo.Min.Y, x+w, photo.Max.Y)
	left := beside
	left.Min.Y = left.Max.Y - strip
	return SpectraOpening{Photo: photo, Says: atlas.Column{X: beside.Min.X, Room: beside.Dx(), TitleY: photo.Min.Y + saysDown},
		White: left.Sub(image.Pt(0, strip+betweenStrips)), Left: left,
		Cards: atlas.Grid(image.Rect(x, photo.Max.Y+underPhoto, x+w, foot), 2, 2, gap)}
}

func (g *Geometry) bandList() BandList {
	x, w := g.Across()
	rows, top, high, name, figures := 8, 262, 116, 330, 400
	if !g.Wide() {
		rows, top, high, name, figures = 12, 296, 121, 320, 330
	}
	const (
		under = 22 // from a strip to the next
		apart = 10
	)
	b := BandList{Legend: atlas.Column{X: x, Room: w, TitleY: saysY}, Name: atlas.Column{X: x, Room: name - apart},
		Figures: atlas.Column{X: x + w, Room: figures - apart}, Strips: [2]int{x + name, x + w - figures}}
	for i := range rows {
		b.Rows = append(b.Rows, rect(x, top+i*high, w, high-under))
	}
	return b
}

// heldTiles is a grid of so many tiles under so many buttons, both given across and down.
func (g *Geometry) heldTiles(buttons, lines, across, down int) HeldTiles {
	const top, high, under = 216, 76, 20
	x, w := g.Across()
	h := HeldTiles{Says: atlas.Column{X: x, Room: w, TitleY: saysY}}
	from := top
	if buttons > 0 {
		strip := rect(x, top, w, lines*high+(lines-1)*buttonGap)
		h.Elements = atlas.Grid(strip, buttons, lines, buttonGap)
		from = strip.Max.Y + under
	}
	h.Tiles = atlas.Grid(image.Rect(x, from, x+w, g.End()), across, down, tileGap)
	return h
}
