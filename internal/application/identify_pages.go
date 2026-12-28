package application

import (
	"strings"

	"remarkablepro-common/domain/figures"
	"remarkablepro-common/domain/letters"
	"remarkablepro-common/domain/text"

	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/identify"
)

// notSet stands in the place of a measurement that was left out.
const notSet = "not set"

// how is where each reading comes from, in a few words.
var how = [readings]string{"from a refractometer, near 589 nm", "of a stone that shows two", "its weight against that of water", "the gap between its two indices"}

// MeasuresPage is the page the subject opens on: what the reader measured (FR-070). Asks
// says that its title asks for a measurement, since none was set (FR-075).
type MeasuresPage struct {
	Title    string
	Asks     bool
	Readings []ReadingRow
	Rays     gems.Rays
	Colour   gems.Colour
	// Before says that what was set before a stone of the reader's own is offered back (FR-088).
	Before bool
}

// ReadingRow is a number that may have been read off; Test is which.
type ReadingRow struct {
	Test       identify.Test
	How        string
	Value, Off Stepper
}

// TheMeasures is that page.
func (d *Desk) TheMeasures() MeasuresPage {
	at := d.page.Identify
	page := MeasuresPage{Title: "What did you measure? Leave out what you did not.", Asks: at.Asked, Rays: at.Rays, Colour: at.Colour, Before: d.mine.lent.offered()}
	if at.Asked {
		page.Title = identify.NothingSet.String()
	}
	stepper := func(label string, f Figure) Stepper {
		v, set := at.figure(f)
		if !set {
			return Stepper{Label: label, Value: notSet, Less: true, More: true}
		}
		return Stepper{Label: label, Value: v.String(), Less: below(spans[f].Least, v), More: below(v, spans[f].Most)}
	}
	for i := range at.Set {
		t := identify.Test(i)
		page.Readings = append(page.Readings, ReadingRow{
			Test: t, How: how[i], Value: stepper("measured", FigureOf(t, false)), Off: stepper("give or take", FigureOf(t, true)),
		})
	}
	return page
}

// MoveFigure changes a figure by so many steps and stops at its ends; one that was left out
// starts where the arrows do.
func (d *Desk) MoveFigure(f Figure, steps int) {
	at, s := &d.page.Identify, spans[f]
	v, set := at.figure(f)
	if !set {
		at.put(f, s.First)
		return
	}
	v = v.Plus(figures.Decimal{Digits: s.Step.Digits * int64(steps), Places: s.Step.Places})
	switch {
	case below(v, s.Least):
		v = s.Least
	case below(s.Most, v):
		v = s.Most
	}
	at.put(f, v)
}

// ClearReading leaves a measurement out; ClearMeasured all of them.
func (d *Desk) ClearReading(t identify.Test) { d.page.Identify.clear(t) }

func (d *Desk) ClearMeasured() {
	var none Page
	identifyTopic{}.Mend(&none)
	d.page.Identify = none.Identify
}

// SetRays says how many rays there are inside; SetColour what colour the stone is.
func (d *Desk) SetRays(r gems.Rays) { d.page.Identify.Rays, d.page.Identify.Asked = r, false }

func (d *Desk) SetColour(c gems.Colour) {
	d.page.Identify.Colour, d.page.Identify.Asked = c, false
}

// SeeWhatFits goes to the gemstones held against what was set; with nothing set it stays
// and asks for one measurement (FR-075).
func (d *Desk) SeeWhatFits() {
	at := &d.page.Identify
	if at.Asked = !at.measured().Any(); !at.Asked {
		at.View = WhatFits
	}
}

// Typing is what is typed on a board. Fresh is what stood there before: the first figure
// typed takes its place. Refused says that what is typed cannot be.
type Typing struct {
	Typed          string
	Fresh, Refused bool
}

// figure adds what a key types to a figure of so many letters at most; else it takes the last
// letter off. A second point is not taken.
func (e *Typing) figure(types string, deletes bool, most int) {
	if e.Fresh && !deletes {
		e.Typed = ""
	}
	e.Fresh, e.Refused = false, false
	if types != "." || !strings.Contains(e.Typed, types) {
		e.Typed = letters.Entered(e.Typed, types, deletes, most)
	}
}

// refusal is why a figure typed is not taken; ends are what it may be.
func (e Typing) refusal(ends string) string {
	if !e.Refused {
		return ""
	}
	if _, err := figures.Parse(e.Typed); err != nil {
		return "No figure is typed yet. Nothing is changed."
	}
	return e.Typed + " is not taken: it is not " + ends + ". Nothing is changed."
}

// between is what a figure may be, in words.
func between(least, most figures.Decimal) string {
	return "from " + least.String() + " to " + most.String()
}

// Entry is the figure being typed.
type Entry struct {
	Of Figure
	Typing
}

// mostTyped is the most letters a figure may have.
const mostTyped = 7

// EntryPage is the page a figure is typed on.
type EntryPage struct {
	Title, Typed string
	Range, How   string
	// Refused is why what was typed is not taken; empty when nothing is wrong.
	Refused string
	// Without is the button that leaves the figure out.
	Without string
}

// TypeFigure goes to the number pad for a figure.
func (d *Desk) TypeFigure(f Figure) {
	at := &d.page.Identify
	at.View, at.Entry = TypingFigure, Entry{Of: f}
	if v, set := at.figure(f); set {
		at.Entry.Typed, at.Entry.Fresh = v.String(), true
	}
}

// TypeKey answers a key of the pad.
func (d *Desk) TypeKey(types string, deletes bool) {
	d.page.Identify.Entry.figure(types, deletes, mostTyped)
}

// PutTyped sets what was typed and goes back; what cannot be is refused and nothing is
// changed.
func (d *Desk) PutTyped() {
	at := &d.page.Identify
	v, err := figures.Parse(at.Entry.Typed)
	if at.Entry.Refused = err != nil || !spans[at.Entry.Of].holds(v); at.Entry.Refused {
		return
	}
	at.put(at.Entry.Of, v)
	d.LeaveTyped()
}

// LeaveTyped goes back with the figure as it was; WithoutTyped leaves the measurement out,
// else puts back how far off one is taken to be at first.
func (d *Desk) LeaveTyped() { identifyTopic{subject{Desk: d}}.Lead() }

func (d *Desk) WithoutTyped() {
	at := &d.page.Identify
	if f := at.Entry.Of; f.isOff() {
		at.put(f, spans[f].First)
	} else {
		at.clear(f.test())
	}
	d.LeaveTyped()
}

// TheEntry is the page of the figure being typed.
func (d *Desk) TheEntry() EntryPage {
	e := d.page.Identify.Entry
	t, s := e.Of.test(), spans[e.Of]
	ends := between(s.Least, s.Most)
	page := EntryPage{Title: t.String() + ": what did you measure?", Typed: e.Typed, Range: "It may be " + ends + ".", How: text.Capital(how[t]) + ".", Without: "Not measured"}
	if e.Of.isOff() {
		page.Title, page.Without = t.String()+": how far off may it be?", "The usual "+s.First.String()
		page.How = "The measurement is held as a range: from this much less to this much more."
	}
	page.Refused = e.refusal(ends)
	return page
}

// FitsPage is the gemstones held against what was measured (FR-071). Says is empty unless
// none fits (FR-075); Words what every list says of itself (FR-073).
type FitsPage struct {
	Title, Says, Words string
	Tests              []identify.Test
	Rows               []FitRow
}

// FitRow is a gemstone with a cell for each test.
type FitRow struct {
	Name  string
	Cells []FitCell
}

// FitCell is how it stands to one of them; Against is the figure it was held against, empty
// for none, with the mineral it is of where that is not the gemstone's own (FR-025).
type FitCell struct {
	Answer  identify.Answer
	Against string
	Of      string
}

// candidates are the gemstones held against what was set, in the order they are listed in.
func (d *Desk) candidates() (identify.Outcome, []identify.Candidate) {
	return identify.Against(d.Stones.Gemstones(), d.page.Identify.measured())
}

// TheFits is the page of what fits.
func (d *Desk) TheFits() FitsPage {
	came, all := d.candidates()
	page := FitsPage{Title: text.Capital(strings.Join(d.page.Identify.said(), ", ")), Says: came.String(), Words: identify.NoVerdict}
	for _, h := range all[0].Held {
		page.Tests = append(page.Tests, h.Test)
	}
	for _, c := range all {
		row := FitRow{Name: c.Stone.Name}
		for _, h := range c.Held {
			row.Cells = append(row.Cells, d.cell(c.Stone, h))
		}
		page.Rows = append(page.Rows, row)
	}
	return page
}

// cell words a measurement held against a stone. The colours of a stone are many and are
// on its own page; a strained stone's rays are told in fewer words than the domain's.
func (d *Desk) cell(s *gems.Stone, h identify.Held) FitCell {
	out := FitCell{Answer: h.Answer, Against: h.Against}
	if h.Of != "" {
		out.Of = "of " + h.Of
	}
	switch {
	case h.Test == identify.Colour:
		out.Against = ""
	case h.Test == identify.Rays && h.Answer == identify.Fits && s.Rays != d.page.Identify.Rays:
		out.Against = "two by strain"
	}
	return out
}

// OpenCandidate opens the page of the gemstone at a place of the list.
func (d *Desk) OpenCandidate(i int) {
	_, all := d.candidates()
	d.OpenGemstone(all[i].Stone.ID)
}
