package sources

import (
	"errors"
	"fmt"
	"strings"

	"remarkablepro-common/domain/figures"

	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/optics"
)

// WrittenDouble is a stone with one optic axis as it is kept by hand: the keys of its two
// records, the ordinary one first, its name in Herbert Smith's book or the ID of the stone
// whose article gives both its indices.
type WrittenDouble struct {
	Key        string
	Records    []string
	Smith, Gem string
}

// smithCredit is how a page names the book.
const smithCredit = "G. F. Herbert Smith, 1919, public domain"

// double is the stone with its two indices found.
func (w WrittenDouble) double(smith Smith, stones *gems.Atlas) (optics.Double, error) {
	out := optics.Double{Key: w.Key, Records: w.Records}
	switch {
	case w.Smith != "":
		low, high, _ := strings.Cut(smith.Index[w.Smith], indexTo)
		positive, known := smith.Positive[w.Smith]
		if !known {
			return out, fmt.Errorf("%w: Herbert Smith does not say which index of %q is the ordinary one", ErrOptics, w.Smith)
		}
		if !positive {
			low, high = high, low
		}
		ordinary, one := figures.Parse(low)
		extraordinary, other := figures.Parse(high)
		if err := errors.Join(one, other); err != nil {
			return out, fmt.Errorf("%w: %q: %w", ErrOptics, w.Smith, err)
		}
		out.Told, out.From = []figures.Decimal{ordinary, extraordinary}, smithCredit
	case w.Gem != "":
		s := stones.Stone(w.Gem)
		if s == nil {
			return out, fmt.Errorf("%w: no stone called %q", ErrOptics, w.Gem)
		}
		of := s.Figures[gems.Index].Ranges
		if len(of) != 2 || of[0].Ray != gems.Ordinary || of[1].Ray != gems.Extraordinary || of[0].Low != of[0].High || of[1].Low != of[1].High {
			return out, fmt.Errorf("%w: %s has not one figure for each of its two rays", ErrOptics, w.Gem)
		}
		out.Told, out.From = []figures.Decimal{of[0].Low, of[1].Low}, "Wikipedia, "+s.Article+", CC BY-SA 4.0"
	}
	return out, nil
}

// quoted refuses a sentence that does not stand in a book word for word, wherever its lines end.
func quoted(book, says string) error {
	if plain := strings.Join(strings.Fields(book), " "); says == "" || !strings.Contains(plain, says) {
		return fmt.Errorf("%w: the book does not say %q", ErrOptics, says)
	}
	return nil
}
