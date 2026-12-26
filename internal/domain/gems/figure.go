package gems

import (
	"cmp"
	"strings"

	"remarkablepro-common/domain/figures"
)

// Field is one of the figures a stone is ranked and told apart by.
type Field uint8

// The fields in the order a page gives them.
const (
	Hardness Field = iota
	Gravity
	Index
	Birefringence
	Dispersion
	Fields
)

var fields = [Fields]struct{ name, under string }{
	{"Hardness", "on Mohs' scale"},
	{"Specific gravity", "its weight against that of water"},
	{"Index", "how much it slows light"},
	{"Birefringence", "the gap between its indices"},
	{"Dispersion", "the gap between its indices for red and violet light, B to G"},
}

// String is the field's name.
func (f Field) String() string { return fields[f].name }

// Under is what the field tells, in a few words.
func (f Field) Under() string { return fields[f].under }

// Mark is what stands before a figure.
type Mark uint8

// The marks.
const (
	Exact Mark = iota
	About
	UpTo
	Marks
)

var marks = [Marks]string{"", "about ", "up to "}

// Ray is the one of a stone's rays an index belongs to.
type Ray uint8

// The rays: two of a stone with one optic axis, three of one with two.
const (
	AnyRay Ray = iota
	Ordinary
	Extraordinary
	Least
	Middle
	Greatest
	RayNames
)

var rays = [RayNames]string{"", "ordinary ray", "extraordinary ray", "least of three", "middle of three", "greatest of three"}

// String is the ray's name; none for one its source does not name.
func (r Ray) String() string { return rays[r] }

// Range is a figure as its source gives it. Both ends are the same where it gives
// one value (FR-024).
type Range struct {
	Low, High figures.Decimal
	Mark      Mark `json:",omitzero"`
	Ray       Ray  `json:",omitzero"`
	// Note is what the source says beside it: a condition or what it was measured on.
	Note string `json:",omitzero"`
}

// Over is what stands between the ends of a range.
const Over = " to "

// String is the range in digits with its mark, its ray and its note left out.
func (r Range) String() string {
	switch {
	case r.Mark == UpTo || r.Low == r.High:
		return marks[r.Mark] + r.High.String()
	}
	return marks[r.Mark] + r.Low.String() + Over + r.High.String()
}

// Meets says whether r and s have a value in common.
func (r Range) Meets(s Range) bool { return !less(r.High, s.Low) && !less(s.High, r.Low) }

func less(a, b figures.Decimal) bool { return a.Less(b).Digits < 0 }

// Figure is what is held of a field: every range its source gives.
type Figure struct {
	Ranges []Range `json:",omitempty"`
	// Of is the mineral it is measured on, by name, where the source has no figure
	// of the gemstone itself (FR-025).
	Of string `json:",omitzero"`
	// From is the source where it is not the stone's own article.
	From string `json:",omitzero"`
	// Left is what was left out of it and why (FR-029).
	Left string `json:",omitzero"`
}

// Known says whether there is any.
func (f Figure) Known() bool { return len(f.Ranges) > 0 }

// aside says whether r holds only in a case its note names, beside one that holds
// without it.
func (f Figure) aside(r Range) bool {
	if r.Note == "" {
		return false
	}
	for _, other := range f.Ranges {
		if other.Ray != AnyRay && r.Ray == AnyRay || other.Ray == r.Ray && other.Note == "" {
			return true
		}
	}
	return false
}

// Span reaches from the least to the greatest of the ranges that hold for the stone
// in general. It names no ray and is false where nothing is held.
func (f Figure) Span() (out Range, known bool) {
	for _, r := range f.Ranges {
		switch {
		case f.aside(r):
			continue
		case !known:
			out, known = Range{Low: r.Low, High: r.High, Mark: r.Mark}, true
			continue
		case r.Mark != out.Mark:
			out.Mark = About
		}
		if less(r.Low, out.Low) {
			out.Low = r.Low
		}
		if less(out.High, r.High) {
			out.High = r.High
		}
	}
	return out, known
}

// Cases are the span and the ranges that hold only in a case of their own, such as
// that of impure stones.
func (f Figure) Cases() (out []Range) {
	if span, known := f.Span(); known {
		out = append(out, span)
	}
	for _, r := range f.Ranges {
		if f.aside(r) {
			out = append(out, r)
		}
	}
	return out
}

// Short is the span in digits; nothing where none is held.
func (f Figure) Short() string {
	if span, known := f.Span(); known {
		return span.String()
	}
	return ""
}

// String is every range with its ray and its note.
func (f Figure) String() string {
	var out []string
	for _, r := range f.Ranges {
		one := r.String()
		if r.Ray != AnyRay {
			one = r.Ray.String() + " " + one
		}
		if r.Note != "" {
			one += " (" + r.Note + ")"
		}
		out = append(out, one)
	}
	return strings.Join(out, "; ")
}

// Two says whether the source gives the stone more than one index.
func (f Figure) Two() bool {
	for _, r := range f.Ranges {
		if r.Ray != f.Ranges[0].Ray && !f.aside(r) {
			return true
		}
	}
	return false
}

// above puts the range that reaches farthest first, then the one that starts so.
func above(a, b Range) int {
	return cmp.Or(cmp.Compare(b.High.Float(), a.High.Float()), cmp.Compare(b.Low.Float(), a.Low.Float()))
}
