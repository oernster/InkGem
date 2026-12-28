package application

import (
	"math"
	"strconv"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/figures"

	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/treatments"
)

// Compared are the figures a stone and what stands in for it are set side by side by.
const Compared = 2

// Reach is a figure in its source's digits with where it lies along its scale, from 0 to 1;
// one not Known has neither.
type Reach struct {
	Text     string
	From, To float64
	Known    bool
}

// CompareScale is the scale of one figure with that of the stone itself; no Ticks where
// nothing on the page has one.
type CompareScale struct {
	Title string
	Own   Reach
	Ticks []Tick
}

// StandIn is something that stands in for a stone (FR-106). Held says that a photograph of
// it is.
type StandIn struct {
	Likeness
	Name    string
	Held    bool
	Figures [Compared]Reach
}

// StandInsPage is what stands in for a stone.
type StandInsPage struct {
	Of     GemstoneTile
	Marked string // what the stone's own mark is; empty where it has no figure
	Scales [Compared]CompareScale
	Rows   []StandIn
}

// measure is a figure as numbers.
type measure struct {
	text     string
	from, to float64
	known    bool
}

func measureOf(f gems.Figure) measure {
	r, known := f.Span()
	if !known {
		return measure{text: gems.NotKnown}
	}
	return measure{r.String(), r.Low.Float(), r.High.Float(), true}
}

// quotedMeasure is a figure in the digits of a sentence, which the maker of the data has held
// to it.
func quotedMeasure(digits string) measure {
	v, err := strconv.ParseFloat(digits, 64)
	if err != nil {
		return measure{text: gems.NotKnown}
	}
	return measure{digits, v, v, true}
}

// measures are the two figures of something that stands in for a stone: those of the stone it
// is, else those its sentence gives.
func (d *Desk) measures(p treatments.Pair) [Compared]measure {
	if s := d.Stones.Stone(p.Is); s != nil {
		return [Compared]measure{measureOf(s.Figures[gems.Index]), measureOf(s.Figures[gems.Gravity])}
	}
	var said treatments.Figures
	if p.Figures != nil {
		said = *p.Figures
	}
	return [Compared]measure{quotedMeasure(said.Index), quotedMeasure(said.Gravity)}
}

// steps are those a scale of each figure may have, the finest first.
var steps = [Compared][]figures.Decimal{
	{{Digits: 5, Places: 2}, {Digits: 1, Places: 1}, {Digits: 2, Places: 1}, {Digits: 5, Places: 1}},
	{{Digits: 1, Places: 1}, {Digits: 2, Places: 1}, {Digits: 5, Places: 1}, {Digits: 1}, {Digits: 2}},
}

// TheStandIns is that page: each beside the stone by the two figures.
func (d *Desk) TheStandIns() (page StandInsPage) {
	s := d.Stones.Stone(d.page.Treatments.Imitated)
	page.Of = d.gemstoneTile(s)
	pairs := d.Treated.Imitations(s.ID)
	all := [][Compared]measure{{measureOf(s.Figures[gems.Index]), measureOf(s.Figures[gems.Gravity])}}
	for _, p := range pairs {
		row := StandIn{Name: p.By}
		if of := d.Stones.Stone(p.Is); p.Picture != "" {
			row.Likeness, row.Held = shotOf(p.Picture), true
		} else if of != nil {
			row.Likeness = d.gemstoneShown(of)
			row.Held = row.Photographed
		}
		page.Rows = append(page.Rows, row)
		all = append(all, d.measures(p))
	}
	for i, title := range [Compared]string{"Refractive index", "Specific gravity"} {
		scale := CompareScale{Title: title}
		var of []measure
		for _, one := range all {
			of = append(of, one[i])
		}
		along := scale.marked(steps[i], of)
		scale.Own = along(of[0])
		if page.Scales[i] = scale; scale.Own.Known {
			page.Marked = "the blue line"
		}
		for j := range page.Rows {
			page.Rows[j].Figures[i] = along(of[j+1])
		}
	}
	return page
}

// marked marks the scale from a step under the least of some figures to one over the greatest
// and answers where each lies on it.
func (c *CompareScale) marked(steps []figures.Decimal, of []measure) func(measure) Reach {
	const most, fewest = 8, 4 // steps of a scale
	least, greatest := math.Inf(1), math.Inf(-1)
	for _, s := range of {
		if s.known {
			least, greatest = min(least, s.from), max(greatest, s.to)
		}
	}
	if least > greatest {
		return func(s measure) Reach { return Reach{Text: s.text} }
	}
	var step figures.Decimal
	var low, n int64
	for _, step = range steps {
		low = int64(math.Floor(least / step.Float()))
		if n = int64(math.Ceil(greatest/step.Float())) - low; n <= most {
			break
		}
	}
	n = max(n+n%2, fewest) // every other mark has its figure, so has the last
	from := figures.Decimal{Digits: low * step.Digits, Places: step.Places}
	for i := range n + 1 {
		tick := Tick{At: float64(i) / float64(n)}
		if i%2 == 0 {
			tick.Label = figures.Decimal{Digits: (low + i) * step.Digits, Places: step.Places}.String()
		}
		c.Ticks = append(c.Ticks, tick)
	}
	along := func(v float64) float64 { return (v - from.Float()) / (float64(n) * step.Float()) }
	return func(s measure) Reach {
		if !s.known {
			return Reach{Text: s.text}
		}
		return Reach{s.text, along(s.from), along(s.to), true}
	}
}

// synthetic starts the name of what is grown but has only the figures of the natural mineral.
const synthetic = "Synthetic "

// standInsCredit is where the figures are from; it says whose they are for a grown mineral.
func (d *Desk) standInsCredit() string {
	words := wikipedia + "; no test of a stone."
	var grown []string
	for _, p := range d.Treated.Imitations(d.page.Treatments.Imitated) {
		if name, is := strings.CutPrefix(p.By, synthetic); is {
			grown = append(grown, name)
		}
	}
	if len(grown) > 0 {
		words += " " + synthetic + strings.Join(grown, ", ") + ": the natural mineral's figures."
	}
	return words
}

// WhatArticlesSay is the sentence that says each thing stands in for the stone, under what
// it is said of and beside the article it is from.
func (d *Desk) WhatArticlesSay() (all []atlas.Group) {
	for _, l := range pairLines(d.Treated.Imitations(d.page.Treatments.Imitated)) {
		all = append(all, atlas.Group{Title: atlas.InARow(l.names), Rows: []atlas.Row{atlas.Plain(l.article, l.words)}})
	}
	return all
}

// line is a sentence with the names of all that it is said of.
type line struct {
	names          []string
	words, article string
}

func pairLines(of []treatments.Pair) (out []line) {
	for _, p := range of {
		if last := len(out) - 1; last >= 0 && out[last].words == p.Says.Text {
			out[last].names = append(out[last].names, p.By)
			continue
		}
		out = append(out, line{[]string{p.By}, p.Says.Text, p.Says.Article})
	}
	return out
}

// ApartSide is what is grown or what is copied.
type ApartSide struct {
	Title, Words string
	Shots        [2]Shot
}

// ApartPage parts a grown stone from a copied one (FR-106).
type ApartPage struct {
	Sides [2]ApartSide
	// Twice is the name said of both, with the stone it is of.
	Twice string
	Stone Likeness
	Words []string
}

// twiceNamed is the stone whose name is said of both.
const twiceNamed = "alexandrite"

// TheApart is that page.
func (d *Desk) TheApart() ApartPage {
	a := d.Treated.Apart
	side := func(title string, says treatments.Saying, from int) ApartSide {
		return ApartSide{title, says.Text, [2]Shot{d.shot(a.Pictures[from], from), d.shot(a.Pictures[from+1], from+1)}}
	}
	return ApartPage{
		Sides: [2]ApartSide{side("Grown: the same material", a.Grown, 0), side("Imitation: another material", a.Copied, 2)},
		Twice: "One name, two things: " + twiceNamed, Stone: d.gemstoneShown(d.Stones.Stone(twiceNamed)), Words: texts(a.Twice),
	}
}
