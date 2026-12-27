package optics

import (
	"fmt"
	"slices"

	"remarkablepro-common/domain/figures"
)

// Stone is a gemstone or a mineral with the records of its index, the one to use first
// before any other. Stands says what was measured where that is not the stone itself; it
// is empty where the records are the stone's own (FR-045).
type Stone struct {
	Key     string
	Records []string
	Stands  string `json:",omitempty"`
}

// Told is a spread from B to G that a book states, for stones that no record is held
// of. Of is the stone as the book names it.
type Told struct {
	Of     string
	Spread figures.Decimal
	Stones []string
}

// Atlas is every index held.
type Atlas struct {
	Records []Record
	Stones  []Stone
	Told    []Told
	Doubles []Double
	Quoted  Quoted
}

// Record is the one with a key; nil where there is none.
func (a *Atlas) Record(key string) *Record {
	if i := slices.IndexFunc(a.Records, func(r Record) bool { return r.Key == key }); i >= 0 {
		return &a.Records[i]
	}
	return nil
}

// Of is a stone's records, the one to use first, with what is told of whose they are; none
// where its index was never measured over the colours in a record held.
func (a *Atlas) Of(stone string) (of []*Record, stands string) {
	i := slices.IndexFunc(a.Stones, func(s Stone) bool { return s.Key == stone })
	if i < 0 {
		return nil, ""
	}
	for _, key := range a.Stones[i].Records {
		of = append(of, a.Record(key))
	}
	return of, a.Stones[i].Stands
}

// Split says that a stone has more than one index, so that a real ray splits in it (FR-046).
func (a *Atlas) Split(stone string) bool {
	of, _ := a.Of(stone)
	return slices.ContainsFunc(of, func(r *Record) bool { return r.Ray != Only })
}

// ToldOf is the spread a book states of a stone; false where it states none.
func (a *Atlas) ToldOf(stone string) (Told, bool) {
	i := slices.IndexFunc(a.Told, func(t Told) bool { return slices.Contains(t.Stones, stone) })
	if i < 0 {
		return Told{}, false
	}
	return a.Told[i], true
}

// Check refuses an atlas with a record that cannot be one, two things of one key, a stone
// with no record or one that is not there and a stone told of that has a record of its own.
func (a *Atlas) Check() error {
	records, stones := map[string]bool{}, map[string]bool{}
	for i := range a.Records {
		r := &a.Records[i]
		if err := r.Check(); err != nil {
			return err
		}
		if r.Key == "" || records[r.Key] {
			return fmt.Errorf("%w: two or none called %q", ErrRecord, r.Key)
		}
		records[r.Key] = true
	}
	once := func(key string) error {
		if key == "" || stones[key] {
			return fmt.Errorf("%w: a stone called %q twice or not at all", ErrRecord, key)
		}
		stones[key] = true
		return nil
	}
	for _, s := range a.Stones {
		if err := once(s.Key); err != nil {
			return err
		}
		if len(s.Records) == 0 || slices.ContainsFunc(s.Records, func(key string) bool { return !records[key] }) {
			return fmt.Errorf("%w: %s stands on %v", ErrRecord, s.Key, s.Records)
		}
	}
	for _, t := range a.Told {
		if t.Spread.Digits <= 0 || len(t.Stones) == 0 {
			return fmt.Errorf("%w: a spread of %v told of %q", ErrRecord, t.Spread, t.Of)
		}
		for _, key := range t.Stones {
			if err := once(key); err != nil {
				return err
			}
		}
	}
	return a.checkDoubles()
}
