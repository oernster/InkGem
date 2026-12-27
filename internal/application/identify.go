package application

import (
	"strings"
	"unicode/utf8"

	"remarkablepro-common/domain/figures"

	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/identify"
)

// IdentifyView is which of the pages of what fits shows. What is kept has its number, so a
// new one goes at the end.
type IdentifyView int

const (
	Measuring    IdentifyView = iota // what the reader measured
	WhatFits                         // the gemstones held against it
	TypingFigure                     // one figure on the number pad
	identifyViews
)

// readings is how many of the domain's tests are a number the reader reads off.
const readings = int(identify.Rays)

// Reading is one of them as it was set: On says that it was measured. Off is how far off
// it may be, which is there before it is.
type Reading struct {
	On         bool
	Value, Off figures.Decimal
}

// IdentifyAt is where the reader is among what fits a reader's measurements. What is kept
// has the names of its fields, so a new one is added and none is renamed.
type IdentifyAt struct {
	View IdentifyView
	// Set are in the order of the domain's tests, to which a new one is added at the end.
	Set    [readings]Reading
	Rays   gems.Rays
	Colour gems.Colour
	// Asked says that what fits was asked for with nothing set (FR-075).
	Asked bool
	Entry Entry
}

// Figure is one of the numbers the reader sets: a measurement or how far off it may be.
type Figure int

// Figures are how many there are: two to each reading.
const Figures = Figure(2 * readings)

// FigureOf is the figure of a test; off is how far off it may be.
func FigureOf(t identify.Test, off bool) Figure {
	if off {
		return 2*Figure(t) + 1
	}
	return 2 * Figure(t)
}

func (f Figure) test() identify.Test { return identify.Test(f / 2) }
func (f Figure) isOff() bool         { return f%2 == 1 }

// span is what a figure may be: from Least to Most. First is what the arrows set where
// nothing is set and how far off a reading may be before the reader says; Step what they
// change it by.
type span struct{ Least, First, Most, Step figures.Decimal }

func places(least, first, most int64, at int) span {
	d := func(digits int64) figures.Decimal { return figures.Decimal{Digits: digits, Places: at} }
	return span{d(least), d(first), d(most), d(1)}
}

// limited is the span of a test's own figure within its limits.
func limited(first int64, t identify.Test) span {
	least, most := identify.Limits(t)
	return places(least.Digits, first, most.Digits, most.Places)
}

// spans are what each figure may be. The arrows start at the figures of quartz.
var spans = [Figures]span{
	limited(1544, identify.Index), places(1, 3, 100, 3),
	limited(1553, identify.Second), places(1, 3, 100, 3),
	limited(265, identify.Gravity), places(1, 5, 100, 2),
	limited(9, identify.Birefringence), places(1, 2, 100, 3),
}

func (s span) holds(d figures.Decimal) bool { return !below(d, s.Least) && !below(s.Most, d) }

func below(a, b figures.Decimal) bool { return a.Less(b).Digits < 0 }

// figure is one of what was set; false for a measurement left out.
func (at *IdentifyAt) figure(f Figure) (figures.Decimal, bool) {
	r := at.Set[f.test()]
	if f.isOff() {
		return r.Off, true
	}
	return r.Value, r.On
}

func (at *IdentifyAt) put(f Figure, d figures.Decimal) {
	at.Asked = false
	r := &at.Set[f.test()]
	if f.isOff() {
		r.Off = d
		return
	}
	r.On, r.Value = true, d
}

// clear puts a reading back to where it was before anything was set.
func (at *IdentifyAt) clear(t identify.Test) {
	at.Set[t] = Reading{Off: spans[FigureOf(t, true)].First}
}

// measured is what was set as the domain takes it (FR-070).
func (at *IdentifyAt) measured() identify.Measured {
	of := func(t identify.Test) *identify.Reading {
		if r := at.Set[t]; r.On {
			return &identify.Reading{Value: r.Value, Off: r.Off}
		}
		return nil
	}
	return identify.Measured{
		Index: of(identify.Index), Second: of(identify.Second), Gravity: of(identify.Gravity), Birefringence: of(identify.Birefringence),
		Rays: at.Rays, Colour: at.Colour,
	}
}

// said is each thing that was set in words, each measurement as the range it is held as;
// that goes no lower than the measurement can.
func (at *IdentifyAt) said() (out []string) {
	for t, r := range at.Set {
		if r.On {
			held := identify.Reading{Value: r.Value, Off: r.Off}.Range()
			if least := spans[FigureOf(identify.Test(t), false)].Least; below(held.Low, least) {
				held.Low = least
			}
			out = append(out, strings.ToLower(identify.Test(t).String())+" "+held.String())
		}
	}
	switch at.Rays {
	case gems.One:
		out = append(out, "one ray inside")
	case gems.Two:
		out = append(out, "two rays inside")
	}
	if at.Colour != gems.Unset {
		out = append(out, at.Colour.String())
	}
	return out
}

// IdentifyTile is what the subject's tile shows.
type IdentifyTile struct{}

func (d *Desk) identifyTile() IdentifyTile { return IdentifyTile{} }

// identifyTopic is the desk as this subject uses it.
type identifyTopic struct{ subject }

func (t identifyTopic) Basis() string {
	if t.page.Identify.View == WhatFits {
		return workedOut
	}
	return yours
}

func (t identifyTopic) Credits() string {
	const private = "Nothing you enter leaves the tablet."
	switch t.page.Identify.View {
	case WhatFits:
		return "Figures and words: Wikipedia, CC BY-SA 4.0. Fits are worked out from them."
	case TypingFigure:
		return private
	}
	return "Tap a figure to type it. " + private
}

// Mend puts back what a later or an earlier version cannot show.
func (t identifyTopic) Mend(p *Page) {
	at := &p.Identify
	for i := range at.Set {
		test := identify.Test(i)
		r := &at.Set[i]
		if r.On && !spans[FigureOf(test, false)].holds(r.Value) {
			at.clear(test)
		}
		if off := spans[FigureOf(test, true)]; !off.holds(r.Off) {
			r.Off = off.First
		}
	}
	if at.Rays > gems.Two {
		at.Rays = gems.Untold
	}
	if at.Colour >= gems.Colours {
		at.Colour = gems.Unset
	}
	switch {
	case at.View < 0 || at.View >= identifyViews, at.View == WhatFits && !at.measured().Any(), at.Entry.Of < 0 || at.Entry.Of >= Figures:
		at.View, at.Entry = Measuring, Entry{}
	}
}

func (t identifyTopic) Enter() {
	t.page.Identify.Asked = false
	t.Lead()
}

func (t identifyTopic) Lead() { t.page.Identify.View, t.page.Identify.Entry = Measuring, Entry{} }

// calledRoom is how many letters the name of a bookmark may have to stand on its line in
// portrait.
const calledRoom = 46

// Called names as much of what was set as its line holds.
func (t identifyTopic) Called() string {
	at := t.page.Identify
	all := at.said()
	if len(all) == 0 {
		return "What did you measure?"
	}
	before := "Measured: "
	if at.View == WhatFits {
		before = "What fits "
	}
	words := before + strings.Join(all, ", ")
	for held := len(all) - 1; utf8.RuneCountInString(words) > calledRoom && held > 0; held-- {
		words = before + strings.Join(all[:held], ", ") + ", more"
	}
	return words
}

func (t identifyTopic) Behind() (heading string, words []string) {
	return Identify.String(), []string{
		"What you measured is held against the figures of each gemstone. A measurement fits where its range, taken as far off as you say it may be, has a value in common with the gemstone's own. It conflicts where the two have none; where no figure is held the page says not known, which counts against no stone.",
		"The figures are those of the pages of the gemstones, from Wikipedia (CC BY-SA 4.0), each with its range. Where only the mineral's is held, its name stands under it. An index is held against all of a stone's indices together, from the least to the greatest; read yours in yellow light, near 589 nm.",
		"A stone with one index turns one ray into one; it has no birefringence. Some of them are strained and seem to give two rays, so two rays do not rule those out.",
		"The gemstones with the fewest conflicts come first, then those that fit the most. Colour is no proof: a stone may be of more colours than its source names, so one whose colour alone conflicts stands before any whose measurements do.",
		identify.NoVerdict,
	}
}
