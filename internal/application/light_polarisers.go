package application

import (
	"fmt"

	"remarkablepro-common/application/atlas"

	"inkgem/internal/domain/optics"
	"inkgem/internal/domain/tworays"
)

// PolarisersPage is a stone turned between two polarisers (FR-112).
type PolarisersPage struct {
	Title, First, Second, Under string
	Ring                        []RingStone
	Turn                        int
	Share                       float64
	Splits                      bool
	Tabs                        [2]string
	Stepper                     CutStepper
	Curve                       []float64 // the share at even steps of a whole turn
	Bright, Dark                string
	Rows                        []atlas.Row
	Quoted, Nicols              string
}

// RingStone is the stone as it looks at one turn.
type RingStone struct {
	Turn   int
	Says   string
	Bright bool
}

// ThePolarisers is that page. The light is shown as a share of the brightest, for one ray half
// a wave behind the other.
func (d *Desk) ThePolarisers() PolarisersPage {
	const inRing, curved, bright = 8, 120, 0.5
	at := d.page.Light.Two
	share := func(turn int) float64 {
		if at.Plain {
			return 0
		}
		return tworays.Crossed(optics.Degrees(turn), tworays.Brightest)
	}
	page := PolarisersPage{Title: betweenTwo, First: "First polariser", Second: "Second polariser",
		Under: d.twoName() + ", with the ways its two rays swing", Turn: at.Turn, Share: share(at.Turn), Splits: !at.Plain,
		Tabs: [2]string{"It splits light", "It does not"}, Stepper: d.twoStepper(TwoTurn), Bright: "light", Dark: "dark",
		Quoted: "\u201c" + d.Optics.Quoted.Turned + "\u201d", Nicols: "Nicols are polarisers made of calcite.",
	}
	turns := "4 and 4"
	if at.Plain {
		page.Under, turns = "A stone of one index: dark however it is turned", "dark throughout"
	}
	for i := range inRing {
		turn := i * wholeTurn / inRing
		page.Ring = append(page.Ring, RingStone{turn, shortDegrees(optics.Degrees(turn)), share(turn) > bright})
	}
	for i := range curved + 1 {
		page.Curve = append(page.Curve, share(i*wholeTurn/curved))
	}
	page.Rows = []atlas.Row{
		{Label: "Light that comes through", Note: "of the brightest", Value: wholly(page.Share)},
		atlas.Plain("Light and dark in one turn", turns),
		atlas.Plain("Glass, spinel, garnet or diamond", "dark throughout"),
	}
	return page
}

// behindTwo is what About these figures says of the two rays (FR-004).
func (d *Desk) behindTwo() []string {
	words := []string{
		"In a stone with one optic axis a ray becomes two. The ordinary one keeps Snell's law with one index. The index of the extraordinary one depends on its way to the axis and its light goes aside of the way its waves face. The equations are those of Wikipedia's articles Index ellipsoid and Birefringence. Air counts as 1.",
		"Christiaan Huygens measured Iceland spar in 1690: with the axis " + inMinutes(tworays.Huygens.Lean) + " from upright a ray that comes straight down goes 6\u00b0 40\u2032 aside. His own lengths put into this page's rule give the same to the minute.",
		"The two images are told apart by the thickness times how far aside the light goes. The letter, the round zircon and the way they shift are drawings; the distances are worked out for an axis at 45\u00b0 to the face.",
		"Between two polarisers at right angles the share let through is sin\u00b2 2a times sin\u00b2 of half of how far one ray falls behind the other. The page shows it where that is at its most, so it is a share of the brightest. A real stone also shows colours there.",
		release,
	}
	for _, s := range d.Optics.Doubles {
		name := d.Stones.Stone(s.Key).Name
		if len(s.Told) > 0 {
			o, e := d.twoFigures(s.Key)
			words = append(words, fmt.Sprintf("%s: %s and %s, %s.", name, o, e, s.From))
			continue
		}
		r := d.Optics.Record(s.Records[0])
		words = append(words, fmt.Sprintf("%s: %s, %d, at %s.", name, r.Paper.By, r.Paper.Year, inNanometres(optics.Sodium)))
	}
	return append(words, "Herbert Smith gives the least and the greatest index of a stone; his Table V says which is the ordinary one. Moissanite's figures are those of its measured record, since the 2.967 in its article is not what was measured. Stones whose article gives a range, not a figure, for either ray are left out.")
}
