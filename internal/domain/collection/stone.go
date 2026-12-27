// Package collection is the reader's own stones (FR-083 to FR-089, FR-093, FR-094): what each holds, as the
// reader wrote and measured it, what a figure of one may be and the shape it is drawn in.
// Nothing here is checked against what the atlas knows.
package collection

import (
	"cmp"
	"slices"

	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/figures"
	"remarkablepro-common/domain/ink"

	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/identify"
)

// Figure is a number the reader gives a stone. What is kept has its number, so a new one
// goes at the end.
type Figure int

const (
	Length Figure = iota // in mm, as the width and the depth are
	Width
	Depth
	Mass // in carats
	Index
	Second
	Gravity
	Figures
)

// Span is what a figure may be, from Least to Most.
type Span struct{ Least, Most figures.Decimal }

// Span is that of a figure (FR-087); those Identify asks for too are what they are there.
func (f Figure) Span() Span {
	switch f {
	case Mass:
		return Span{figures.Decimal{Digits: 1, Places: 2}, figures.Decimal{Digits: 9999999, Places: 2}}
	case Index:
		return tested(identify.Index)
	case Second:
		return tested(identify.Second)
	case Gravity:
		return tested(identify.Gravity)
	}
	return Span{figures.Decimal{Digits: 1, Places: 1}, figures.Decimal{Digits: 9999, Places: 1}}
}

func tested(t identify.Test) Span {
	least, most := identify.Limits(t)
	return Span{least, most}
}

// mostPlaces is more than any figure is typed to: one read from a file that has more was
// not typed.
const mostPlaces = 12 // and digits

// Holds reports whether a figure may be d.
func (s Span) Holds(d figures.Decimal) bool {
	return d.Places >= 0 && d.Places <= mostPlaces && d.Count() <= mostPlaces && s.Least.Less(d).Digits <= 0 && d.Less(s.Most).Digits <= 0
}

// Reading is a figure as it was given; On says that it was.
type Reading struct {
	On    bool
	Value figures.Decimal
}

// Kind is what a stone is said to be: the ID of a gemstone with its name; the zero one is
// not known.
type Kind struct{ ID, Name string }

// Stone is one of the reader's. ID tells it from every other there has been; 0 is one not
// kept yet. Name and From, where it came from, are written by hand or typed.
type Stone struct {
	ID         int
	Name, From ink.Words
	Kind       Kind
	Shape      Shape
	Of         [Figures]Reading
	Colour     gems.Colour
}

// Number, Numbered and On are what a journal asks of its entries. A stone has no date: the
// last one added comes first.
func (s Stone) Number() int { return s.ID }

func (s Stone) Numbered(n int) Stone {
	s.ID = n
	return s
}

func (s Stone) On() dates.Date { return dates.Date{} }

// Valid reports whether s could have been entered.
func (s Stone) Valid() bool {
	for f, r := range s.Of {
		if r.On && !Figure(f).Span().Holds(r.Value) {
			return false
		}
	}
	return s.ID > 0 && s.Shape >= 0 && s.Shape < Shapes && s.Colour < gems.Colours
}

// Tested reports whether anything is set that Identify can hold against a gemstone (FR-088).
func (s Stone) Tested() bool {
	return s.Of[Index].On || s.Of[Second].On || s.Of[Gravity].On || s.Colour != gems.Unset
}

// Heaviest are stones by their mass, those not weighed last.
func Heaviest(of []Stone) []Stone {
	of = slices.Clone(of)
	slices.SortStableFunc(of, func(a, b Stone) int {
		x, y := a.Of[Mass], b.Of[Mass]
		switch {
		case !x.On || !y.On:
			return cmp.Compare(weighed(y), weighed(x))
		}
		return int(y.Value.Less(x.Value).Digits)
	})
	return of
}

func weighed(r Reading) int {
	if r.On {
		return 1
	}
	return 0
}

// Total is what the stones that were weighed have together and how many those are.
func Total(of []Stone) (mass figures.Decimal, n int) {
	for _, s := range of {
		if r := s.Of[Mass]; r.On {
			mass, n = mass.Plus(r.Value), n+1
		}
	}
	return mass, n
}
