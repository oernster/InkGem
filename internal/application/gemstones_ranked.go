package application

import (
	"math"
	"slices"
	"strings"

	"remarkablepro-common/domain/figures"

	"inkgem/internal/domain/gems"
)

// rankings are the figures to rank by: each button's label, where the scale of its bars
// starts and what the page says of it (FR-027, FR-028).
var rankings = [gems.Fields]struct {
	label string
	from  float64
	words string
}{
	gems.Hardness:      {"Hardness", 1, "The steps are an order and not equal: diamond is far more than a little harder than corundum. Hard means slow to scratch, not slow to break: a blow can split a diamond."},
	gems.Gravity:       {"Weight", 0, "How many times as heavy a stone is as the same room of water."},
	gems.Index:         {"Index", 1, "How many times slower light is in the stone than in empty space, whose index is 1. A stone with two or three indices has a bar that reaches from the least to the greatest."},
	gems.Birefringence: {"Two rays", 0, "Birefringence: the gap between a stone's greatest index and its least. The wider it is the more its two rays part."},
	gems.Dispersion:    {"Dispersion", 0, "The index for violet light, the Sun's line G, less that for red light, its line B. Jewellers call it fire."},
}

// hardest is where the scale of hardness ends, whatever stones there are.
const hardest = 10

// RankedRow is a gemstone with its bar: where along the scale it starts to be a range and
// where it ends, from 0 to 1. Of is whose figure it is where that is not the stone's.
type RankedRow struct {
	Name, Of, Value string
	Low, High       float64
	At              int
}

// Tick is a mark of a scale, from 0 to 1 along it.
type Tick struct {
	Label string
	At    float64
}

// RankedPage is the gemstones by one figure.
type RankedPage struct {
	Choices []StoneChoice
	Ticks   []Tick
	Rows    []RankedRow
	Words   string
	// Order is the button that turns the list round and says how it stands; Chosen the row
	// of the stone last looked at.
	Order  string
	Chosen int
}

// TheRanked is that page (FR-027).
func (d *Desk) TheRanked() RankedPage {
	at := d.page.Gemstones
	of := d.Stones.Rank(at.By)
	page := RankedPage{Words: rankings[at.By].words, Order: ordered(at)}
	for f := range gems.Fields {
		page.Choices = append(page.Choices, StoneChoice{rankings[f].label, f == at.By})
	}
	if len(of.NotKnown) > 0 {
		page.Words += " Of " + howMany(len(of.NotKnown), "stone", "stones") + " more the figure is not known."
	}
	if len(of.None) > 0 {
		page.Words += " In " + howMany(len(of.None), "stone", "stones") + " a ray stays one, so there is no gap."
	}
	if at.Least {
		slices.Reverse(of.Rows)
	}
	along := page.scale(at.By, of.Rows)
	for i, r := range of.Rows {
		low := along(r.Span.Low.Float())
		if r.Span.Mark == gems.UpTo {
			low = 0
		}
		if r.Stone.ID == at.Stone {
			page.Chosen = i
		}
		page.Rows = append(page.Rows, RankedRow{r.Stone.Name, ofMineral(r.Stone.Figures[at.By].Of), r.Span.String(), low, along(r.Span.High.Float()), d.numbered(r.Stone)})
	}
	return page
}

func ordered(at GemstonesAt) string {
	names := [2]string{"Greatest first", "Least first"}
	if at.By == gems.Hardness {
		names = [2]string{"Hardest first", "Softest first"}
	}
	if at.Least {
		return names[1]
	}
	return names[0]
}

// scale marks the scale for some rows and answers how far along it a figure is.
func (p *RankedPage) scale(by gems.Field, rows []gems.Ranked) func(float64) float64 {
	from, to, step := rankings[by].from, float64(hardest), figures.Decimal{Digits: 1}
	if by != gems.Hardness {
		to = 0
		for _, r := range rows {
			to = max(to, r.Span.High.Float())
		}
		step = evenStep(to - from)
		to = from + math.Ceil((to-from)/step.Float())*step.Float()
	}
	along := func(v float64) float64 { return (v - from) / (to - from) }
	for at := (figures.Decimal{Digits: int64(from)}); along(at.Float()) <= 1+step.Float()/(to-from)/2; at = at.Plus(step) {
		p.Ticks = append(p.Ticks, Tick{at.String(), along(at.Float())})
	}
	return along
}

// evenStep parts a length into ten at most by 1, 2 or 5 of a power of ten.
func evenStep(long float64) figures.Decimal {
	const most, ten = 10, 10
	places := int(math.Ceil(-math.Log10(long / most)))
	for {
		for _, n := range []int64{1, 2, 5} {
			if step := (figures.Decimal{Digits: n, Places: places}); long/step.Float() <= most {
				if places < 0 {
					return figures.Decimal{Digits: n * int64(math.Pow(ten, float64(-places)))}
				}
				return step
			}
		}
		places--
	}
}

// RankBy chooses the figure; TurnRanking puts the least first or the greatest.
func (d *Desk) RankBy(f gems.Field) { d.page.Gemstones.By = f }
func (d *Desk) TurnRanking()        { d.page.Gemstones.Least = !d.page.Gemstones.Least }

// rankedCredit names what the figures ranked by are from.
func (d *Desk) rankedCredit(by gems.Field) string {
	var all []string
	for _, r := range d.Stones.Rank(by).Rows {
		if of := from(r.Stone.Figures[by].From); !slices.Contains(all, of) {
			all = append(all, of)
		}
	}
	return "Figures: " + strings.Join(all, "; ") + "."
}
