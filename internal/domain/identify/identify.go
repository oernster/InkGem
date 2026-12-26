// Package identify holds what was measured of a stone against the figures of every
// gemstone (FR-070 to FR-075). It gives a list to learn from and no verdict: each
// measurement fits, conflicts or has nothing known to be held against.
package identify

import (
	"cmp"
	"slices"
	"strings"

	"remarkablepro-common/domain/figures"

	"inkgem/internal/domain/gems"
)

// Reading is a measured value and how far off it may be.
type Reading struct{ Value, Off figures.Decimal }

// Range is what the true value lies within (FR-070).
func (r Reading) Range() gems.Range {
	return gems.Range{Low: r.Value.Less(r.Off), High: r.Value.Plus(r.Off)}
}

// Test is one thing measured or seen.
type Test uint8

// The tests in the order the list gives them.
const (
	Index  Test = iota
	Second      // the other index of a stone that has two
	Gravity
	Birefringence
	Rays
	Colour
	Tests
)

var tests = [Tests]string{"Index", "Second index", "Specific gravity", "Birefringence", "Rays inside", "Colour"}

// String is the test's name.
func (t Test) String() string { return tests[t] }

// Measured is what the reader set; each may be left out: a nil reading, Untold rays,
// a colour Unset.
type Measured struct {
	Index, Second, Gravity, Birefringence *Reading
	Rays                                  gems.Rays
	Colour                                gems.Colour
}

// Any says whether anything was set.
func (m Measured) Any() bool { return m != Measured{} }

// Answer is how a gemstone stands to one measurement.
type Answer uint8

// The answers.
const (
	NotKnown Answer = iota
	Fits
	Conflicts
)

var answers = [...]string{gems.NotKnown, "fits", "conflicts"}

// String is the answer in words.
func (a Answer) String() string { return answers[a] }

// Held is a measurement held against what is known of a gemstone.
type Held struct {
	Test   Test
	Answer Answer
	// Against is the figure it was held against; nothing where none is known.
	Against string
	// Of is the mineral that figure is of where it is not the gemstone's own.
	Of string
}

// Candidate is a gemstone with every measurement held against it.
type Candidate struct {
	Stone *gems.Stone
	Held  []Held
}

// Count is how many of its measurements have an answer.
func (c Candidate) Count(of Answer) (n int) {
	for _, h := range c.Held {
		if h.Answer == of {
			n++
		}
	}
	return n
}

// measured is how many conflicts there are apart from the colour's, which is no
// proof (FR-074).
func (c Candidate) measured() (n int) {
	for _, h := range c.Held {
		if h.Answer == Conflicts && h.Test != Colour {
			n++
		}
	}
	return n
}

// Outcome is what came of holding the measurements against the gemstones.
type Outcome uint8

// The outcomes (FR-075).
const (
	NothingSet Outcome = iota
	NothingFits
	Listed
)

// What the page says of an outcome that is no list of its own; it asks or says that
// every gemstone conflicts.
var said = [...]string{
	"Set one measurement at least: an index, a specific gravity, a birefringence, the rays inside or a colour.",
	"No gemstone here fits all of that. These have the fewest conflicts.",
	"",
}

// String is what is said of the outcome.
func (o Outcome) String() string { return said[o] }

// NoVerdict is what the page says of every list (FR-073).
const NoVerdict = "A short list to learn from, not a verdict. These measurements cannot tell a natural stone from one grown in a laboratory or treated; a gemmological laboratory settles that."

// Against holds what was measured against each gemstone. Those with no conflict come
// first and the most fits at the top; a stone is never left out for its colour, nor
// for a figure that is not known. Where none fits, those with the fewest conflicts
// are given, among them those of which too little is known to conflict (FR-075).
func Against(stones []*gems.Stone, m Measured) (Outcome, []Candidate) {
	if !m.Any() {
		return NothingSet, nil
	}
	var all []Candidate
	for _, s := range stones {
		all = append(all, Candidate{Stone: s, Held: held(s, m)})
	}
	slices.SortStableFunc(all, func(a, b Candidate) int {
		return cmp.Or(cmp.Compare(a.measured(), b.measured()), cmp.Compare(a.Count(Conflicts), b.Count(Conflicts)),
			cmp.Compare(b.Count(Fits), a.Count(Fits)), strings.Compare(a.Stone.Name, b.Stone.Name))
	})
	fewest := len(tests)
	for _, c := range all {
		if c.measured() == 0 && c.Count(Fits) > 0 {
			return Listed, all
		}
		fewest = min(fewest, c.Count(Conflicts))
	}
	return NothingFits, slices.DeleteFunc(all, func(c Candidate) bool { return c.Count(Conflicts) > fewest })
}

// held is every measurement that was set against one stone.
func held(s *gems.Stone, m Measured) (out []Held) {
	for _, t := range []struct {
		test Test
		read *Reading
		of   gems.Field
	}{{Index, m.Index, gems.Index}, {Second, m.Second, gems.Index}, {Gravity, m.Gravity, gems.Gravity}, {Birefringence, m.Birefringence, gems.Birefringence}} {
		if t.read != nil {
			out = append(out, figure(s, t.test, t.of, t.read.Range()))
		}
	}
	if m.Rays != gems.Untold {
		h := Held{Test: Rays, Answer: Conflicts, Against: s.Rays.String()}
		switch {
		case s.Rays == gems.Untold:
			h.Answer, h.Against = NotKnown, ""
		case s.Rays == m.Rays:
			h.Answer = Fits
		case s.Rays == gems.One && s.Strained:
			h.Answer, h.Against = Fits, "one, though strain often shows two"
		}
		out = append(out, h)
	}
	if m.Colour != gems.Unset {
		h := Held{Test: Colour}
		if len(s.Colours) > 0 {
			h.Answer, h.Against = Conflicts, listed(s.Colours)
			if slices.Contains(s.Colours, m.Colour) {
				h.Answer = Fits
			}
		}
		out = append(out, h)
	}
	return out
}

// figure holds a measured range against each range of a field.
func figure(s *gems.Stone, t Test, of gems.Field, measured gems.Range) Held {
	known := s.Figures[of]
	h := Held{Test: t, Of: known.Of}
	cases := known.Cases()
	if of == gems.Birefringence && len(cases) == 0 && s.Rays == gems.One {
		cases, h.Against = []gems.Range{{}}, gems.None // one ray has no gap between two
	}
	for i, c := range cases {
		if i == 0 {
			h.Answer = Conflicts
			h.Against = cmp.Or(h.Against, c.String())
		}
		if c.Meets(measured) {
			h.Answer = Fits
			if i > 0 {
				h.Against = c.String() + " " + c.Note
			}
			break
		}
	}
	return h
}

func listed(all []gems.Colour) string {
	var out []string
	for _, c := range all {
		out = append(out, c.String())
	}
	return strings.Join(out, ", ")
}
