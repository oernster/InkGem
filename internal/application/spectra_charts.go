package application

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/hues"

	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/spectra"
)

// Top is a place on a curve with what is said of it.
type Top struct {
	Across, Up float64
	Words      string
}

// RamanChart is how far a mineral shifts a laser's light against how much of it was counted
// (FR-095). Measured is where along the chart the record starts; the first of Tops is the
// strongest.
type RamanChart struct {
	Across, Up Axis
	Line       Curve
	Measured   float64
	Tops       []Top
}

// The scale of a Raman chart, in cm⁻¹.
const (
	ramanFrom  = 100
	ramanTo    = 1300
	ramanFar   = 1600 // where a peak that is marked stands past the end
	ramanApart = 200
	ramanEdge  = 20  // a peak nearer to the end than this is past it
	ramanTops  = 4   // how many are marked
	headroom   = 1.2 // for the words on a peak as high as the strongest
)

func ramanChart(r *spectra.Raman) RamanChart {
	marked := r.Peaks[:min(ramanTops, len(r.Peaks))]
	to := ramanTo
	if slices.ContainsFunc(marked, func(p spectra.Peak) bool { return p.At > (ramanTo-ramanEdge)*spectra.Tenth }) {
		to = ramanFar
	}
	across := func(at int) float64 {
		return (float64(at)/spectra.Tenth - ramanFrom) / float64(to-ramanFrom)
	}
	up := func(light int) float64 { return float64(light) / (spectra.Whole * headroom) }
	c := RamanChart{Across: Axis{Name: "how far the laser's light is shifted", Unit: wavenumber}, Up: Axis{Name: "light counted"}}
	for v := ramanFrom + ramanFrom; v < to; v += ramanApart {
		c.Across.Marks = append(c.Across.Marks, AxisMark{across(v * spectra.Tenth), strconv.Itoa(v)})
	}
	points := r.Line.Between(ramanFrom*spectra.Tenth, to*spectra.Tenth)
	for _, p := range points {
		c.Line = append(c.Line, [2]float64{across(p.At), up(p.Up)})
	}
	if from := points[0].At; from >= (ramanFrom+ramanEdge)*spectra.Tenth {
		c.Measured = across(from)
	}
	for _, p := range marked {
		light, _ := r.Line.Height(p.At)
		c.Tops = append(c.Tops, Top{across(p.At), up(light), inTenthsOf(p.At)})
	}
	return c
}

// inTenthsOf writes a number of tenths, with no nought behind the point.
func inTenthsOf(n int) string {
	return strings.TrimSuffix(fmt.Sprintf("%d.%d", n/spectra.Tenth, n%spectra.Tenth), ".0")
}

// RamanPage is one record of a mineral (FR-095). Mixed says that the sample holds another
// mineral too; Peaks are listed in place of Rows where they were asked for.
type RamanPage struct {
	Says, Mixed string
	Chart       RamanChart
	Rows, Peaks []atlas.Row
	More        string // what the light does, where there is room
	Missing     string
	Others      bool // the mineral has more records
	Listed      bool
}

const mostPeaks = 8 // that are listed

// TheRaman is that page.
func (d *Desk) TheRaman() RamanPage {
	r := d.Spectra.Record(d.page.Spectra.Record)
	page := RamanPage{Says: d.Spectra.Told[spectra.Used].Text(), Chart: ramanChart(r), More: d.Spectra.Told[spectra.Scattered].Text(),
		Missing: d.notHeld(r.Stone), Others: len(d.Spectra.RecordsOf(r.Stone)) > 1, Listed: d.page.Spectra.Peaks}
	if r.Mixture {
		page.Mixed = "The sample is a mixture: " + r.Sample + ". Peaks of both are here."
	}
	stated := func(words, unit string) string {
		if words == "" {
			return gems.NotKnown
		}
		return words + unit
	}
	sample := cmp.Or(r.Sample, gems.NotKnown)
	if name := d.spectrumStone().Name; !strings.HasPrefix(strings.ToLower(r.Named), strings.ToLower(name)) {
		sample = sentence(r.Named) + ": " + sample // the stone goes by the name of a group
	}
	page.Rows = []atlas.Row{
		atlas.Plain("Laser", stated(r.Laser, " nm")), atlas.Plain("Resolution", stated(r.Resolution, " "+wavenumber)), atlas.Plain("Temperature", stated(r.Temperature, " K")),
		atlas.Plain("Direction of the crystal", stated(r.Turned, "")), atlas.Plain("Sample", sample), atlas.Plain("Measured at", stated(r.Place, "")),
	}
	if n := len(r.Peaks); page.Listed && n > mostPeaks {
		page.Missing = "The " + strconv.Itoa(mostPeaks) + " strongest of " + strconv.Itoa(n) + " peaks. " + page.Missing
	}
	for i, p := range r.Peaks[:min(mostPeaks, len(r.Peaks))] {
		row := atlas.Plain(inTenthsOf(p.At)+" "+wavenumber, wholly(float64(p.Share)/perThousand))
		if i == 0 {
			row = atlas.Plain(row.Label, "the strongest")
		}
		page.Peaks = append(page.Peaks, row)
	}
	return page
}

const perThousand = 1000

// ReflectedChart is how much light a mineral sends back at each wavelength (FR-096): Fills are
// the parts under its curve that have a colour, none past red. Most and Least are the ends of
// it.
type ReflectedChart struct {
	Name, Top   string
	Across, Up  Axis
	Colours     []ColourNamed
	Fills       []Fill
	Line        Curve
	Most, Least Top
	Hue         hues.Hue  // of the light it sends back most of; none past red
	Ends        [2]string // what its two ends are
	Measured    float64   // where along the chart the record ends
}

// Fill is the part of a chart under a curve that has one hue.
type Fill struct {
	Hue  hues.Hue
	Line Curve
}

// The scales of the light sent back.
const (
	pastRedApart = 500 // nanometres from mark to mark in the infrared
	overMost     = 1.35
	mostMarks    = 5
)

// shareSteps are what the marks of the light sent back may be apart, in hundredths.
var shareSteps = []int{1, 2, 5, 10, 20, 25}

// smallTops are how high a small chart may reach, in hundredths.
var smallTops = []int{10, 20, 50, 100}

// reflectedChart is a sample's in the light we see or past red, up to a share of the light;
// nought is as high as it asks for.
func (d *Desk) reflectedChart(r *spectra.Reflected, past bool, top float64) ReflectedChart {
	from, to := spectra.Violet, spectra.Red
	if past {
		from, to = spectra.Red, spectra.Infrared
	}
	points := r.Line.Between(from*spectra.Tenth, to*spectra.Tenth)
	high, low := spectra.Highest(points), spectra.Lowest(points)
	across := func(at int) float64 { return (float64(at)/spectra.Tenth - float64(from)) / float64(to-from) }
	share := func(up int) float64 { return float64(up) / spectra.All }
	if top == 0 {
		top = share(high.Up) * overMost
	}
	place := func(p spectra.Point) [2]float64 { return [2]float64{across(p.At), share(p.Up) / top} }
	said := func(which string, p spectra.Point) Top {
		at := place(p)
		return Top{at[0], at[1], which + ": " + inHundredths(share(p.Up)) + " at " + strconv.Itoa((p.At+spectra.Tenth/2)/spectra.Tenth) + " " + inNm}
	}
	c := ReflectedChart{Name: d.Stones.Stone(r.Stone).Name, Across: lightScale().Axis, Up: Axis{Name: "light sent back", Unit: perCent},
		Most: said("most", high), Least: said("least", low), Measured: across(points[len(points)-1].At)}
	for _, p := range points {
		c.Line = append(c.Line, place(p))
	}
	step := shareSteps[slices.IndexFunc(shareSteps, func(s int) bool { return float64(s*mostMarks) >= min(top, 1)*hundred })]
	for s := step; float64(s) < top*hundred && s <= hundred; s += step {
		c.Up.Marks = append(c.Up.Marks, AxisMark{float64(s) / hundred / top, strconv.Itoa(s) + perCent})
	}
	if past {
		c.Across, c.Hue = Axis{Name: "light past red", Unit: inNm}, hues.Infrared
		c.Ends = [2]string{strconv.Itoa(from) + " " + inNm, strconv.Itoa(to) + " " + inNm}
		for nm := pastRedApart + pastRedApart; nm <= to; nm += pastRedApart {
			c.Across.Marks = append(c.Across.Marks, AxisMark{across(nm * spectra.Tenth), strconv.Itoa(nm)})
		}
		return c
	}
	c.Colours, c.Ends = lightScale().Names, [2]string{"violet", "red"}
	for _, p := range spectra.Within(from, to) {
		f := Fill{Hue: p.Hue}
		if p.From*spectra.Tenth <= high.At {
			c.Hue = p.Hue
		}
		for _, one := range r.Line.Between(p.From*spectra.Tenth, p.To*spectra.Tenth) {
			f.Line = append(f.Line, place(one))
		}
		c.Fills = append(c.Fills, f)
	}
	return c
}

// ends are where the light we see ends or that past red, in tenths of a nanometre.
func ends(past bool) (from, to int) {
	if past {
		return spectra.Red * spectra.Tenth, spectra.Infrared * spectra.Tenth
	}
	return spectra.Violet * spectra.Tenth, spectra.Red * spectra.Tenth
}

func highestIn(r *spectra.Reflected, past bool) spectra.Point {
	return spectra.Highest(r.Line.Between(ends(past)))
}

// ReflectedPage is the light one mineral sends back (FR-096), with two others to hold it
// against where there is room.
type ReflectedPage struct {
	Says      string
	Chart     ReflectedChart
	Sentences []string
	Rows      []atlas.Row
	Others    []ReflectedChart
	Infrared  bool
	Missing   string
}

// heldAgainst are the minerals another is held against, two of which are not that one.
var heldAgainst = []string{"azurite", "rhodochrosite", "malachite"}

// TheReflected is that page.
func (d *Desk) TheReflected() ReflectedPage {
	at := d.page.Spectra
	r := d.Spectra.ReflectedBy(at.Sample)
	name := gems.Within(d.Stones.Stone(r.Stone).Name)
	page := ReflectedPage{Chart: d.reflectedChart(r, at.Infrared, 0), Infrared: at.Infrared, Missing: d.notHeld(r.Stone)}
	points, span := r.Points, "0.4 to 0.72 μm"
	if at.Infrared {
		page.Says = "How much of the light past red the mineral sends back. The eye cannot see this light."
		points, span = r.Beyond, "from 0.72 μm on"
	} else {
		page.Says = "How much of each colour the mineral sends back. The top of " + name + "'s curve lies in the " + spectra.PartOf(highestIn(r, false).At/spectra.Tenth) + "."
	}
	if why := d.Spectra.WhyOf(r.Stone); why != nil {
		page.Sentences = sentencesOf(why)
	}
	count := atlas.Plain("Points", strconv.Itoa(points))
	count.Note = span
	page.Rows = []atlas.Row{atlas.Plain("Sample", r.Sample), atlas.Plain("Instrument", r.Device), count}
	for _, key := range heldAgainst {
		const two = 2
		if key == r.Stone || len(page.Others) == two {
			continue
		}
		o := d.Spectra.ReflectedBy(key)
		most := highestIn(o, at.Infrared).Up
		top := smallTops[slices.IndexFunc(smallTops, func(t int) bool { return t*spectra.All >= most*hundred })]
		c := d.reflectedChart(o, at.Infrared, float64(top)/hundred)
		c.Top = "top of the box: " + strconv.Itoa(top) + perCent
		page.Others = append(page.Others, c)
	}
	return page
}
