// Package optics is what a stone does to light: its refractive index as a published
// record gives it and what happens where a ray meets a flat surface (REQUIREMENTS.md
// FR-040 to FR-046).
package optics

import (
	"errors"
	"fmt"
	"math"

	"remarkablepro-common/domain/figures"
)

// Nanometres is a wavelength.
type Nanometres float64

// The lamps and lines that indices are compared at: the yellow of sodium and the dark
// lines B and G of the Sun, between which jewellers measure the spread of colours.
const (
	Sodium Nanometres = 589.3
	LineB  Nanometres = 686.7
	LineG  Nanometres = 430.8
)

// toNanometres is the power of ten from a micrometre, which the records are written in.
const toNanometres = 3

const perMicrometre = 1000

// Ray says which of a stone's indices a record is.
type Ray int

// A stone with one index has the Only; one whose crystal has one optic axis has two. A
// stone with three has them along its Axis, named as the record names it.
const (
	Only Ray = iota
	Ordinary
	Extraordinary
	OneOfThree
	Rays
)

// Form is how a record gives its index.
type Form int

// The forms, w being the wavelength in micrometres and C1, C2 and so on the constants:
//
//	SquaredPoles: n² − 1 = C1 + C2·w²/(w² − C3²) + C4·w²/(w² − C5²) and so on
//	Poles:        n² − 1 = C1 + C2·w²/(w² − C3) + C4·w²/(w² − C5) and so on
//	Powers:       n² = C1 + C2·w^C3/(w² − C4^C5) + C6·w^C7/(w² − C8^C9) + C10·w^C11 and so on
//	Table:        rows of a wavelength and its index
const (
	SquaredPoles Form = iota
	Poles
	Powers
	Table
	Forms
)

const (
	mostConstants = 17 // of an equation of any form
	pair          = 2  // constants of a term of the first two forms
	termsOfPowers = 9  // the constants of the third form before its bare powers
	ofPowers      = 4  // constants of each of its two terms with a pole
	fewestRows    = 2
)

// Row is one line of a table: micrometres and the index, as written.
type Row struct{ At, Index figures.Decimal }

// Paper is who measured and where it was published. Address is empty where the record
// gives none.
type Paper struct {
	By      string
	Year    int
	Address string `json:",omitempty"`
}

// Record is one published refractive index. Low and High are the ends of the range it
// was measured over, in micrometres as written.
type Record struct {
	Key string
	// Material is what was measured. Temperature is as the record words it, empty where
	// it gives none. Note is what else has to be told beside it.
	Material, Temperature, Note string `json:",omitempty"`
	Ray                         Ray
	Axis                        string `json:",omitempty"`
	Form                        Form
	Constants                   []figures.Decimal `json:",omitempty"`
	Rows                        []Row             `json:",omitempty"`
	Low, High                   figures.Decimal
	Paper                       Paper
	File                        string // its path in the database
}

// Range is the shortest and the longest wavelength measured.
func (r *Record) Range() (low, high Nanometres) {
	return Nanometres(r.Low.Shift(toNanometres).Float()), Nanometres(r.High.Shift(toNanometres).Float())
}

// Index is the index at a wavelength; false outside the range the record states, where
// nobody measured it (FR-044).
func (r *Record) Index(at Nanometres) (float64, bool) {
	if low, high := r.Range(); !(at >= low && at <= high) {
		return 0, false
	}
	w := float64(at) / perMicrometre
	if r.Form == Table {
		return r.between(w), true
	}
	c := make([]float64, len(r.Constants))
	for i, d := range r.Constants {
		c[i] = d.Float()
	}
	if r.Form == Powers {
		return math.Sqrt(powers(c, w)), true
	}
	return math.Sqrt(1 + poles(c, w*w, r.Form == SquaredPoles)), true
}

// poles is the first two forms at a wavelength whose square is given.
func poles(c []float64, square float64, squared bool) float64 {
	sum := c[0]
	for i := 1; i < len(c); i += pair {
		pole := c[i+1]
		if squared {
			pole *= pole
		}
		sum += c[i] * square / (square - pole)
	}
	return sum
}

// powers is the third form. A term whose top is nought is one the record does not use:
// its bottom may be nought as well.
func powers(c []float64, w float64) float64 {
	sum := c[0]
	for i := 1; i < termsOfPowers; i += ofPowers {
		if c[i] != 0 {
			sum += c[i] * math.Pow(w, c[i+1]) / (w*w - math.Pow(c[i+2], c[i+3]))
		}
	}
	for i := termsOfPowers; i < len(c); i += pair {
		sum += c[i] * math.Pow(w, c[i+1])
	}
	return sum
}

// between reads the table. Between two rows 1/(n² − 1) goes evenly with 1/w², as it does
// for an equation of one pole: left out and read off its neighbours, a row of YAG comes back
// over twenty times nearer than by a straight line.
func (r *Record) between(w float64) float64 {
	i := 1
	for i < len(r.Rows)-1 && r.Rows[i].At.Float() < w {
		i++
	}
	a, b := r.Rows[i-1], r.Rows[i]
	switch w { // a row is given back as written
	case a.At.Float():
		return a.Index.Float()
	case b.At.Float():
		return b.Index.Float()
	}
	across := func(w float64) float64 { return 1 / (w * w) }
	up := func(n float64) float64 { return 1 / (n*n - 1) }
	part := (across(w) - across(a.At.Float())) / (across(b.At.Float()) - across(a.At.Float()))
	return math.Sqrt(1 + 1/(up(a.Index.Float())*(1-part)+up(b.Index.Float())*part))
}

// Spread is how much more the index is at the line G than at B, which jewellers call
// fire; false where the record does not reach both (FR-043).
func (r *Record) Spread() (float64, bool) {
	red, long := r.Index(LineB)
	violet, short := r.Index(LineG)
	if !long || !short {
		return 0, false
	}
	return violet - red, true
}

// ErrRecord is a record that cannot be one of an index.
var ErrRecord = errors.New("not a record of an index")

// Check refuses a record with another number of constants than its form has, a range the
// wrong way round, rows out of order or an index that no stone has at an end of its range.
func (r *Record) Check() error {
	n := len(r.Constants)
	fault := ""
	switch low, high := r.Low.Float(), r.High.Float(); {
	case r.Ray < Only || r.Ray >= Rays || r.Form < SquaredPoles || r.Form >= Forms:
		fault = "of no form or ray known"
	case (r.Ray == OneOfThree) != (r.Axis != ""):
		fault = "an axis goes with one of three indices"
	case low <= 0 || high <= low:
		fault = "a range the wrong way round"
	case r.Form == Table:
		fault = r.checkRows()
	case n > mostConstants || n%pair == 0 || n < 1+pair || r.Form == Powers && n < termsOfPowers || len(r.Rows) > 0:
		fault = fmt.Sprintf("%d constants", n)
	}
	if fault == "" {
		low, high := r.Range()
		for _, at := range []Nanometres{low, high} {
			if n, _ := r.Index(at); !(n > 1) || math.IsInf(n, 0) {
				fault = fmt.Sprintf("an index of %v at %v nm", n, at)
			}
		}
	}
	if fault != "" {
		return fmt.Errorf("%w: %s: %s", ErrRecord, r.Key, fault)
	}
	return nil
}

func (r *Record) checkRows() string {
	if len(r.Rows) < fewestRows || len(r.Constants) > 0 || r.Rows[0].At != r.Low || r.Rows[len(r.Rows)-1].At != r.High {
		return "a table that does not span its range"
	}
	for i, row := range r.Rows {
		if i > 0 && row.At.Float() <= r.Rows[i-1].At.Float() || row.Index.Float() <= 1 {
			return fmt.Sprintf("row %d out of order or with no index of a stone", i+1)
		}
	}
	return ""
}
