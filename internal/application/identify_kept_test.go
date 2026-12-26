package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/figures"

	. "inkgem/internal/application"
	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/identify"
)

// FR-005, FR-013: a bookmark brings back all that was set and is named by as much of it as
// its line holds.
func TestABookmarkOfWhatFits(t *testing.T) {
	t.Parallel()
	d := measuring()
	d.reads(identify.Index, "1.580")
	d.Keep()
	d.reads(identify.Gravity, "2.72")
	d.SetRays(gems.Two)
	d.SetColour(gems.Green)
	d.SeeWhatFits()
	was := d.TheFits()
	d.Keep()
	d = opened(d.kept.State.Bookmarks...) // the app started again
	rows, _ := d.Bookmarks()
	var names []string
	for _, r := range rows {
		names = append(names, r.Name)
	}
	list := slices.Index(names, "What fits index 1.577 to 1.583, more")
	same(t, strings.Join(names, "; "), list >= 0 && slices.Contains(names, "Measured: index 1.577 to 1.583"), true)
	d.Return(list)
	same(t, "brought back", d.TheFits().Title, was.Title)
	same(t, "with its rows", len(d.TheFits().Rows), len(was.Rows))
	d.First()
	same(t, "its colour", d.TheMeasures().Colour, gems.Green)
}

// FR-009: what a later or an earlier version kept is put right on opening.
func TestWhatWasKeptIsMended(t *testing.T) {
	t.Parallel()
	var bad Page
	bad.Subject = Identify
	bad.Identify.View = WhatFits + 9
	bad.Identify.Rays, bad.Identify.Colour = gems.Two+1, gems.Colours
	for i := range bad.Identify.Set {
		bad.Identify.Set[i] = Reading{On: true, Value: figures.Decimal{Digits: 99}, Off: figures.Decimal{Digits: 99}}
	}
	d := opened(bad)
	d.Return(0)
	page := d.TheMeasures()
	same(t, "rays", page.Rays, gems.Untold)
	same(t, "colour", page.Colour, gems.Unset)
	for _, r := range page.Readings {
		same(t, r.Test.String(), r.Value.Value, "not set")
	}
	for _, at := range []IdentifyAt{{View: WhatFits}, {View: TypingFigure, Entry: Entry{Of: Figures}}, {View: -1}} {
		d := opened(Page{Subject: Identify, Identify: at})
		d.Return(0)
		same(t, "back to what was measured", d.Page().Identify.View, Measuring)
	}
}

// FR-071: a tap on a gemstone leaves for the gemstones; the way behind the list is told.
func TestACandidateOpens(t *testing.T) {
	t.Parallel()
	d := measuring()
	d.SetColour(gems.Red)
	d.SeeWhatFits()
	told := false
	for _, b := range d.Figures().Body {
		told = told || b.Text == identify.NoVerdict
	}
	same(t, "behind it", told, true)
	d.OpenCandidate(0)
	same(t, "opens", d.Page().Subject, Gemstones)
	d.Show(Identify)
	same(t, "what was set", d.TheMeasures().Colour, gems.Red)
}
