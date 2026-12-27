package application

import (
	"fmt"
	"strings"

	"inkgem/internal/domain/faceted"
	"inkgem/internal/domain/photo"
	"inkgem/internal/domain/space"
)

// DoubledPage is what is seen twice through a stone (FR-111). Shift is how far apart the two
// images of the letter stand, in mm.
type DoubledPage struct {
	Title    string
	Photo    Likeness
	Caption  string
	Worked   string
	Shift    float64
	Says     string
	Table    SeenTwice
	Told     []string // of the table: its heading, what it shows, a sentence quoted, whose it is
	Steppers []CutStepper
	Heading  string
	Ranked   []ApartRow
}

// SeenTwice is the back of a round stone through its table: the outline and the edges in each
// of their two places, in halves of the table's width.
type SeenTwice struct {
	Outline [][2]float64
	Images  [2][][2][2]float64
}

// ApartRow is how far one stone sets the two apart; Share is of the furthest.
type ApartRow struct {
	Name, Apart string
	Share       float64
	On          bool
}

const (
	rankedAt  = 10       // mm of stone that the stones are ranked by
	zirconAt  = 6.0      // mm across the round stone
	doubledIn = "zircon" // the gemstone known for it

	// The way the second image stands from the first, as the photograph has it.
	asideRight, asideUp = 0.8, 0.6
)

// TheDoubled is that page.
func (d *Desk) TheDoubled() DoubledPage {
	at := d.page.Light.Two
	apart := func(key string) float64 { return d.doubled(key).Apart(halfway) }
	picture := d.Photos.Of(CalcitePicture)
	table, deep := roundTable(apart(doubledIn))
	page := DoubledPage{Title: seenDouble, Photo: Likeness{Key: LightPictures + CalcitePicture, Photographed: true},
		Caption: "A photograph of real calcite", Worked: "Worked out", Shift: float64(at.Seen) * apart(at.Stone), Table: table,
		Told: []string{"Zircon through its table",
			fmt.Sprintf("The back edges of a round zircon %s mm across, %s apart at the point. A diamond shows each edge once.", bare(zirconAt), apartBy(deep*zirconAt)),
			"\u201c" + d.Optics.Quoted.Edges + "\u201d", smithSaid},
		Steppers: []CutStepper{d.twoStepper(TwoStone), d.twoStepper(TwoSeen)},
		Heading:  fmt.Sprintf("How far apart after %d mm, axis at %s", rankedAt, shortDegrees(halfway)),
	}
	page.Says = fmt.Sprintf("%s of %s: %s apart", inMillimetres(at.Seen), strings.ToLower(d.twoName()), apartBy(page.Shift))
	if picture == (photo.Picture{}) {
		page.Photo.Photographed = false
	}
	keys := d.oneAxisStones()
	for _, key := range keys {
		page.Ranked = append(page.Ranked, ApartRow{d.Stones.Stone(key).Name, apartBy(rankedAt * apart(key)), apart(key) / apart(keys[0]), key == at.Stone})
	}
	return page
}

// roundTable is the back of a round stone as its table shows it, with how far apart the two
// images of its point stand, in widths of the stone. Each edge stands aside by its depth.
func roundTable(apart float64) (out SeenTwice, deep float64) {
	c, _ := faceted.Named(faceted.Usually)
	stone, _ := c.Stone(faceted.Moves{}) // a cut's own angles always make a stone
	level, half := stone.High.Z, 0.0
	for _, f := range stone.Facets {
		if f.Kind == faceted.Table {
			for _, p := range f.Corners {
				out.Outline, half = append(out.Outline, [2]float64{p.X, p.Y}), max(half, p.X)
			}
		}
	}
	for i := range out.Outline {
		out.Outline[i][0], out.Outline[i][1] = out.Outline[i][0]/half, out.Outline[i][1]/half
	}
	for _, f := range stone.Facets {
		if f.Crown || f.Kind == faceted.Girdle {
			continue
		}
		for i, a := range f.Corners {
			b := f.Corners[(i+1)%len(f.Corners)]
			for image := range out.Images {
				put := func(p space.Vec) [2]float64 {
					by := float64(image) * (level - p.Z) * apart
					return [2]float64{(p.X + by*asideRight) / half, (p.Y + by*asideUp) / half}
				}
				out.Images[image] = append(out.Images[image], [2][2]float64{put(a), put(b)})
			}
		}
	}
	return out, (level - stone.Low.Z) * apart
}

// smithSaid is whose a sentence of the book is.
const smithSaid = "G. F. Herbert Smith, 1919"

// creditTwo is the line of credit of each of these pages.
func (d *Desk) creditTwo() string {
	const checked = " Method checked against C. Huygens, 1690."
	at := d.page.Light
	switch at.View {
	case SeenDouble:
		p := d.Photos.Of(CalcitePicture)
		return "Photograph: " + p.Credit() + ". Indices: refractiveindex.info, CC0; H. Smith; Wikipedia, CC BY-SA."
	case Polarisers:
		return "Statement: G. F. Herbert Smith, Gem-Stones, 1919, public domain. Shares by the formula sin\u00b2 2a."
	case TwoStones:
		return "Indices: refractiveindex.info, CC0; G. F. Herbert Smith, 1919; Wikipedia, CC BY-SA 4.0."
	}
	of, one := d.Optics.Double(at.Two.Stone)
	switch {
	case !one:
		return "Indices: Wikipedia, " + d.Stones.Stone(at.Two.Stone).Article + ", CC BY-SA 4.0."
	case len(of.Records) > 0:
		return credited("Indices: ", checked, lit{record: d.Optics.Record(of.Records[0])})
	}
	return "Indices: " + of.From + "." + checked
}

// TheTwoStones is the list of the stones that split a ray.
func (d *Desk) TheTwoStones() HeldPage {
	from := d.page.Light.Two.From
	says := "One optic axis first, the furthest apart at the start; then those with three indices."
	if from == SeenDouble {
		says = "Those with one optic axis, the furthest apart first."
	}
	return d.held(says, d.twoStones(from), d.page.Light.Two.Stone)
}
