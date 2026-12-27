package optics

import (
	"fmt"
	"slices"

	"remarkablepro-common/domain/figures"
)

// Double is a stone with one optic axis, in which a ray becomes two (FR-091). Its two
// indices, the ordinary one first, are those of two records at the yellow of sodium; where
// it has none they are those Told by the source that From names.
type Double struct {
	Key     string
	Records []string          `json:",omitempty"`
	Told    []figures.Decimal `json:",omitempty"`
	From    string            `json:",omitzero"`
}

// Quoted is what G. F. Herbert Smith's book says of what is seen of the two rays.
type Quoted struct {
	Edges  string // of a stone's back seen twice
	Turned string // of a stone turned between two polarisers
}

// rays is how many indices a stone with one optic axis has.
const rays = 2

// Double is the stone of a key; false where it is not one of them.
func (a *Atlas) Double(key string) (Double, bool) {
	if i := slices.IndexFunc(a.Doubles, func(d Double) bool { return d.Key == key }); i >= 0 {
		return a.Doubles[i], true
	}
	return Double{}, false
}

// Indices are the ordinary and the extraordinary index of one of them.
func (a *Atlas) Indices(d Double) (ordinary, extraordinary float64) {
	if len(d.Records) == 0 {
		return d.Told[0].Float(), d.Told[1].Float()
	}
	ordinary, _ = a.Record(d.Records[0]).Index(Sodium)
	extraordinary, _ = a.Record(d.Records[1]).Index(Sodium)
	return ordinary, extraordinary
}

// checkDoubles refuses two stones of one key, one with no two indices that differ and one
// whose records are not of its two rays or do not reach the yellow of sodium.
func (a *Atlas) checkDoubles() error {
	seen := map[string]bool{}
	for _, d := range a.Doubles {
		if d.Key == "" || seen[d.Key] {
			return fmt.Errorf("%w: a stone of two rays called %q twice or not at all", ErrRecord, d.Key)
		}
		seen[d.Key] = true
		switch {
		case len(d.Records) == rays && len(d.Told) == 0:
			for i, ray := range []Ray{Ordinary, Extraordinary} {
				r := a.Record(d.Records[i])
				if r == nil || r.Ray != ray {
					return fmt.Errorf("%w: %s has no record of its ray %d", ErrRecord, d.Key, ray)
				}
				if _, reaches := r.Index(Sodium); !reaches {
					return fmt.Errorf("%w: %s does not reach the yellow of sodium", ErrRecord, r.Key)
				}
			}
		case len(d.Records) != 0 || len(d.Told) != rays || d.From == "":
			return fmt.Errorf("%w: %s has %d records and %d figures of %q", ErrRecord, d.Key, len(d.Records), len(d.Told), d.From)
		}
		if o, e := a.Indices(d); !(o > 1 && e > 1 && o != e) {
			return fmt.Errorf("%w: %s has the indices %v and %v", ErrRecord, d.Key, o, e)
		}
	}
	return nil
}
