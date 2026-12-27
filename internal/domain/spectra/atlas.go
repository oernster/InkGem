package spectra

import (
	"fmt"
	"slices"

	"remarkablepro-common/domain/passage"
)

// Why is what articles say gives a stone its colour.
type Why struct {
	Stone    string
	Passages []passage.Passage
}

// Element is one that gives stones their colour, with those whose articles say so.
type Element struct {
	Name   string
	Stones []string
}

// Atlas is every spectrum held with what gives the stones their colours. Told are the
// sentences the pages quote of the kinds of spectrum.
type Atlas struct {
	Rows      []Row
	Records   []Raman
	Reflected []Reflected
	Why       []Why
	Elements  []Element
	Turned    []Turned
	Told      map[string]passage.Passage
}

// The keys of what is Told.
const (
	Unabsorbed = "unabsorbed"  // what makes a mineral's colour
	Used       = "raman"       // what a Raman spectrum is for
	Scattered  = "scattering"  // what the laser's light does
	Pleochroic = "pleochroism" // what it is to change colour as it is turned
	Trichroic  = "trichroic"   // which crystals show three
	Headline   = "headline/"   // with a stone after it: what stands over why it has its colour
)

// RowsOf are a stone's rows of the paper, the one with the most bands first; none where the
// paper has none.
func (a *Atlas) RowsOf(stone string) (out []*Row) {
	for i := range a.Rows {
		if a.Rows[i].Stone == stone {
			out = append(out, &a.Rows[i])
		}
	}
	slices.SortStableFunc(out, func(a, b *Row) int { return len(b.Bands) - len(a.Bands) })
	return out
}

// Row is the one with a key; nil where there is none.
func (a *Atlas) Row(key string) *Row {
	if i := slices.IndexFunc(a.Rows, func(r Row) bool { return r.Key() == key }); i >= 0 {
		return &a.Rows[i]
	}
	return nil
}

// RecordsOf are the Raman spectra of a mineral; Record is the one with a key, nil for none.
func (a *Atlas) RecordsOf(stone string) (out []*Raman) {
	for i := range a.Records {
		if a.Records[i].Stone == stone {
			out = append(out, &a.Records[i])
		}
	}
	return out
}

func (a *Atlas) Record(key string) *Raman {
	if i := slices.IndexFunc(a.Records, func(r Raman) bool { return r.Key == key }); i >= 0 {
		return &a.Records[i]
	}
	return nil
}

// ReflectedBy is the light a stone sends back and WhyOf what gives it its colour; nil for none.
func (a *Atlas) ReflectedBy(stone string) *Reflected {
	if i := slices.IndexFunc(a.Reflected, func(r Reflected) bool { return r.Stone == stone }); i >= 0 {
		return &a.Reflected[i]
	}
	return nil
}

func (a *Atlas) WhyOf(stone string) *Why {
	if i := slices.IndexFunc(a.Why, func(w Why) bool { return w.Stone == stone }); i >= 0 {
		return &a.Why[i]
	}
	return nil
}

// ElementsOf are those that are said to colour a stone.
func (a *Atlas) ElementsOf(stone string) (out []*Element) {
	for i := range a.Elements {
		if slices.Contains(a.Elements[i].Stones, stone) {
			out = append(out, &a.Elements[i])
		}
	}
	return out
}

// Stones are all the keys of stones that something is held of, each once.
func (a *Atlas) Stones() (out []string) {
	for _, r := range a.Rows {
		out = append(out, r.Stone)
	}
	for _, r := range a.Records {
		out = append(out, r.Stone)
	}
	for _, r := range a.Reflected {
		out = append(out, r.Stone)
	}
	for _, w := range a.Why {
		out = append(out, w.Stone)
	}
	for _, t := range a.Turned {
		out = append(out, t.Stone)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// Check refuses an atlas with a spectrum that cannot be one, two things of one key, a stone
// with no sentence or one that an element colours without a sentence of its own.
func (a *Atlas) Check() error {
	held := map[string]bool{}
	once := func(key string) error {
		if held[key] {
			return fmt.Errorf("%w: two called %s", ErrSpectra, key)
		}
		held[key] = true
		return nil
	}
	for i := range a.Rows {
		if err := first(a.Rows[i].Check(), once("row "+a.Rows[i].Key())); err != nil {
			return err
		}
	}
	for i := range a.Records {
		if err := first(a.Records[i].Check(), once("record "+a.Records[i].Key)); err != nil {
			return err
		}
	}
	for i := range a.Reflected {
		if err := first(a.Reflected[i].Check(), once("sample of "+a.Reflected[i].Stone)); err != nil {
			return err
		}
	}
	for _, w := range a.Why {
		if len(w.Passages) == 0 || slices.ContainsFunc(w.Passages, func(p passage.Passage) bool { return len(p.Sentences) == 0 }) {
			return fmt.Errorf("%w: nothing says why %s has its colour", ErrSpectra, w.Stone)
		}
		if err := once("why " + w.Stone); err != nil {
			return err
		}
	}
	for _, t := range a.Turned {
		if err := first(t.Check(), once("colours of "+t.Stone)); err != nil {
			return err
		}
	}
	return a.checkElements(once)
}

func (a *Atlas) checkElements(once func(string) error) error {
	for _, e := range a.Elements {
		for _, stone := range e.Stones {
			if err := once(e.Name + " in " + stone); err != nil {
				return err
			}
			if a.WhyOf(stone) == nil {
				return fmt.Errorf("%w: %s colours %s and no sentence says so", ErrSpectra, e.Name, stone)
			}
		}
	}
	for _, r := range a.Rows {
		if r.Element != "" && !slices.ContainsFunc(a.ElementsOf(r.Stone), func(e *Element) bool { return e.Name == r.Element }) {
			return fmt.Errorf("%w: the bands of %s are %s's and no sentence says so", ErrSpectra, r.Stone, r.Element)
		}
	}
	return nil
}

// first is the first of some faults that is one.
func first(of ...error) error {
	for _, err := range of {
		if err != nil {
			return err
		}
	}
	return nil
}
