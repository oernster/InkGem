package application

import (
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/domain/hues"

	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/spectra"
)

// PartKind is what a part of a strip of light shows.
type PartKind int

const (
	Coloured PartKind = iota // light that comes through
	Taken                    // light the stone keeps
	Faintly                  // light it keeps a little of
	NotTold                  // light the paper says nothing of
)

// StripPart is a part of a strip, from one share of its length to another.
type StripPart struct {
	Kind     PartKind
	Hue      hues.Hue // of one that is Coloured
	From, To float64
}

// Strip is what the eye sees in a spectroscope: every colour in its place, then what a stone
// does to it over that.
type Strip []StripPart

// alongLight is how far along the light we see a wavelength is.
func alongLight(nm int) float64 {
	return float64(min(max(nm, spectra.Violet), spectra.Red)-spectra.Violet) / (spectra.Red - spectra.Violet)
}

// white is a strip with nothing taken from it.
func white() (s Strip) {
	for _, p := range spectra.Within(spectra.Violet, spectra.Red) {
		s = append(s, StripPart{Coloured, p.Hue, alongLight(p.From), alongLight(p.To)})
	}
	return s
}

// ofMiddle is how much is drawn on either side of a band that the paper gives the middle of
// alone, in nanometres.
const ofMiddle = 2

// stripOf is a stone's light by its row of the paper (FR-080).
func stripOf(r *spectra.Row) Strip {
	s := white()
	add := func(k PartKind, from, to int) {
		if from < to {
			s = append(s, StripPart{Kind: k, From: alongLight(from), To: alongLight(to)})
		}
	}
	add(Taken, r.UpTo, spectra.Red)
	if r.Below > 0 {
		add(Taken, spectra.Violet, r.Below)
	} else {
		add(NotTold, spectra.Violet, r.Lowest())
	}
	for _, b := range r.Bands {
		kind, from, to := Taken, b.To, b.From
		if b.Faint {
			kind = Faintly
		}
		if from == to {
			from, to = from-ofMiddle, to+ofMiddle
		}
		add(kind, from, to)
	}
	return s
}

// Axis is one side of a chart: what its figures are, the unit every one of them is in and its
// marks (FR-097).
type Axis struct {
	Name, Unit string
	Marks      []AxisMark
}

// AxisMark is a figure on an axis at a share of its length.
type AxisMark struct {
	At   float64
	Says string
}

// The units of the axes.
const (
	inNm       = "nm"
	wavenumber = "cm⁻¹"
	perCent    = "%"
)

// ColourNamed is a colour's name over the middle of its light, which takes Wide of the strip.
type ColourNamed struct {
	Name     string
	At, Wide float64
}

// LightScale is what stands round a strip or a chart of the light we see.
type LightScale struct {
	Names []ColourNamed
	Axis  Axis
}

func lightScale() (l LightScale) {
	const apart = 50 // nanometres
	for _, p := range spectra.Within(spectra.Violet, spectra.Red) {
		from, to := alongLight(p.From), alongLight(p.To)
		l.Names = append(l.Names, ColourNamed{p.Name, (from + to) / 2, to - from})
	}
	l.Axis = Axis{Name: "the light we see", Unit: inNm}
	for nm := spectra.Violet; nm <= spectra.Red; nm += apart {
		l.Axis.Marks = append(l.Axis.Marks, AxisMark{alongLight(nm), strconv.Itoa(nm)})
	}
	return l
}

// BandsRow is one stone of the list: Under tells it from another of its name, Clear and Faint
// are its bands in figures and At its place in the paper's rows.
type BandsRow struct {
	Name, Under, Clear, Faint string
	Strip                     Strip
	At                        int
}

// BandsPage is what the stones take out of the light (FR-080). Chosen is the row last looked at;
// Picking that one is being chosen to stand under another.
type BandsPage struct {
	Legend  string
	Scale   LightScale
	Order   BandOrder
	Rows    []BandsRow
	Chosen  int
	Picking bool
}

const (
	bandsLegend = "Black: light kept. Lined: a faint band. Grey: not known."
	noBand      = "no dark band named"
)

// everyRow is each row of the paper by its stone's name, those of one stone as RowsOf has them.
func (d *Desk) everyRow() (rows []*spectra.Row) {
	var stones []string
	for _, r := range d.Spectra.Rows {
		stones = append(stones, r.Stone)
	}
	for _, stone := range d.byName(stones) {
		rows = append(rows, d.Spectra.RowsOf(stone)...)
	}
	return rows
}

// bandRows are the rows in the order of the list. By name it has each stone with a band once,
// by its first band each row with one and by colour every row there is, which is also what one
// is picked from.
func (d *Desk) bandRows() []*spectra.Row {
	all, at := d.everyRow(), d.page.Spectra
	banded := func(r *spectra.Row) bool { return len(r.Bands) > 0 }
	switch at.Order {
	case ByItsColour:
		slices.SortStableFunc(all, func(a, b *spectra.Row) int { return int(a.Colour - b.Colour) })
		return all
	case ByFirstBand:
		all = slices.DeleteFunc(all, func(r *spectra.Row) bool { return !banded(r) })
		slices.SortStableFunc(all, func(a, b *spectra.Row) int { return b.Bands[0].From - a.Bands[0].From })
		return all
	}
	if at.View == RowBeside {
		return all
	}
	last := ""
	return slices.DeleteFunc(all, func(r *spectra.Row) bool {
		again := r.Stone == last
		last = r.Stone
		return again || !banded(r)
	})
}

// TheBands is that page.
func (d *Desk) TheBands() BandsPage {
	at := d.page.Spectra
	page := BandsPage{Legend: bandsLegend, Scale: lightScale(), Order: at.Order, Picking: at.View == RowBeside}
	chosen := at.Row
	if page.Picking {
		chosen = d.under(d.Spectra.Row(at.Row)).Key()
	}
	for i, r := range d.bandRows() {
		if r.Key() == chosen {
			page.Chosen = i
		}
		row := BandsRow{Name: d.Stones.Stone(r.Stone).Name, Strip: stripOf(r), At: slices.IndexFunc(d.Spectra.Rows, func(o spectra.Row) bool { return o.Key() == r.Key() })}
		if at.Order != BandsByStone || page.Picking {
			row.Under = r.Colour.String()
		}
		row.Clear, row.Faint = figuresOf(r)
		page.Rows = append(page.Rows, row)
	}
	return page
}

// figuresOf are a row's bands as the paper writes them, the faint ones told apart.
func figuresOf(r *spectra.Row) (clear, faint string) {
	var of, faintly []string
	for _, b := range r.Bands {
		if b.Faint {
			faintly = append(faintly, b.String())
		} else {
			of = append(of, b.String())
		}
	}
	if len(faintly) > 0 {
		faint = "faint " + strings.Join(faintly, ", ")
	}
	if len(r.Bands) == 0 {
		return noBand, ""
	}
	return strings.Join(of, ", "), faint
}

// BandLabel is what stands under a band of a strip: its figures over what is told of it.
type BandLabel struct {
	At           float64
	Words, Under string
	Band         bool // no more than where the light ends otherwise
}

// RowPage is the light one stone lets through with another's under it (FR-080).
type RowPage struct {
	Says  string
	Scale LightScale
	RowStrip
	Other RowStrip
	// Shared is said where one element gives both their bands.
	Shared string
	// Seen is how the paper saw them, Missing the kinds of spectrum not held of the stone.
	Seen, Missing string
	Why           bool // a sentence on its colour is held
}

// RowStrip is one of the two: Labels are its bands from the shortest wavelength, Listed the
// same in words for one with more than there is room for.
type RowStrip struct {
	Name, Says, Listed string
	Strip              Strip
	Labels             []BandLabel
	Sentences          []string
}

const (
	rowLegend = "Black: light the stone keeps. Colour: light that comes through."
	howSeen   = "Seen by eye through a grain, under a microscope with a spectroscope eyepiece. The dark ends move with the thickness of the stone."
)

// under is the row that stands under another: the one chosen or the atlas's own.
func (d *Desk) under(r *spectra.Row) *spectra.Row {
	if o := d.Spectra.Row(d.page.Spectra.Beside); o != nil && o.Key() != r.Key() {
		return o
	}
	if r.Stone == underAnother {
		return d.Spectra.RowsOf(underItself)[0]
	}
	return d.Spectra.RowsOf(underAnother)[0]
}

// TheRow is that page.
func (d *Desk) TheRow() RowPage {
	r := d.Spectra.Row(d.page.Spectra.Row)
	o := d.under(r)
	page := RowPage{Says: rowLegend, Scale: lightScale(), RowStrip: d.rowStrip(r), Other: d.rowStrip(o), Missing: d.notHeld(r.Stone), Why: d.Spectra.WhyOf(r.Stone) != nil}
	if r.Below == 0 || slices.ContainsFunc(r.Bands, func(b spectra.Band) bool { return b.Faint }) {
		page.Says = bandsLegend
	}
	page.Seen = howSeen + " In the paper it is " + r.Paper + ", among the stones that are " + r.Colour.String() + "."
	page.Other.Says = "seen in the same way"
	if r.Element != "" && r.Element == o.Element {
		page.Other.Says = "coloured by " + r.Element + " too; its bands stand in other places"
		page.Shared = "both " + r.Element
		for i := range page.Other.Labels { // which says it for all of them
			l := &page.Other.Labels[i]
			l.Under = strings.TrimPrefix(strings.TrimPrefix(l.Under, r.Element), ", ")
		}
	}
	return page
}

// rowStrip is a row with its bands told under it.
func (d *Desk) rowStrip(r *spectra.Row) RowStrip {
	s := RowStrip{Name: d.Stones.Stone(r.Stone).Name, Strip: stripOf(r)}
	ends := BandLabel{At: alongLight(r.Lowest()) / 2, Words: "below " + strconv.Itoa(r.Lowest()), Under: "no light"}
	if r.Below == 0 {
		ends.Under = gems.NotKnown
	}
	s.Labels = append(s.Labels, ends)
	var listed []string
	for _, b := range slices.Backward(r.Bands) {
		l := BandLabel{At: (alongLight(b.From) + alongLight(b.To)) / 2, Words: b.Words(), Under: r.Element, Band: true}
		said := b.Words()
		if b.Faint {
			l.Under = strings.TrimPrefix(r.Element+", faint", ", ")
			said += " (faint)"
		}
		s.Labels, listed = append(s.Labels, l), append(listed, said)
	}
	s.Listed = "No dark band is named."
	if len(listed) > 0 {
		s.Listed = "Bands: " + strings.Join(listed, ", ") + " " + inNm
	}
	if why := d.Spectra.WhyOf(r.Stone); why != nil {
		s.Sentences = sentencesOf(why)
	}
	return s
}

// notHeld names the kinds of spectrum that the atlas has none of for a stone (FR-100).
func (d *Desk) notHeld(stone string) string {
	var none []string
	for _, k := range []struct {
		kind string
		held bool
	}{
		{"Colours taken away", len(d.Spectra.RowsOf(stone)) > 0},
		{"Laser light", len(d.Spectra.RecordsOf(stone)) > 0},
		{"Light sent back", d.Spectra.ReflectedBy(stone) != nil},
	} {
		if !k.held {
			none = append(none, k.kind+": "+gems.NotKnown+".")
		}
	}
	return strings.Join(none, " ")
}
