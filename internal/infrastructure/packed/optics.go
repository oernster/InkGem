package packed

import (
	_ "embed" // the indices
	"encoding/json"
	"errors"
	"fmt"

	"remarkablepro-common/domain/figures"

	"inkgem/internal/domain/optics"
)

// OpticsFile holds the refractive indices, in the folder data beside this file.
const OpticsFile = "optics.json"

//go:embed data/optics.json
var opticsBuiltIn []byte

// ErrOptics is a file that does not hold the indices of this atlas.
var ErrOptics = errors.New("not the indices of this atlas")

// More than there is of anything in the file. It is built in, yet read as if it were not:
// nothing is worked through that is longer than it could be.
const (
	mostIndexBytes = 1 << 20
	mostIndices    = 200
	mostIndexRows  = 5000
	mostIndexed    = 500 // stones
	mostNames      = 50  // records of a stone, stones told of together or stones of two rays
	mostPlaces     = 30  // powers of ten either way of a figure's last digit
)

// Optics are the indices built in. A failure is a build defect.
func Optics() (optics.Atlas, error) { return ReadOptics(opticsBuiltIn) }

// EncodeOptics writes them; what could not be read back is refused.
func EncodeOptics(all optics.Atlas) ([]byte, error) {
	raw, err := json.MarshalIndent(all, "", " ")
	if err != nil {
		return nil, err
	}
	raw = append(raw, '\n')
	_, err = ReadOptics(raw)
	return raw, err
}

// ReadOptics reads what EncodeOptics wrote.
func ReadOptics(raw []byte) (all optics.Atlas, err error) {
	if len(raw) > mostIndexBytes {
		return all, fmt.Errorf("%w: %d bytes", ErrOptics, len(raw))
	}
	if err := json.Unmarshal(raw, &all); err != nil {
		return optics.Atlas{}, fmt.Errorf("%w: %w", ErrOptics, err)
	}
	if fault := opticsCounts(&all); fault != "" {
		return optics.Atlas{}, fmt.Errorf("%w: %s", ErrOptics, fault)
	}
	if err := all.Check(); err != nil {
		return optics.Atlas{}, fmt.Errorf("%w: %w", ErrOptics, err)
	}
	return all, nil
}

// opticsCounts tells of a number of things that no atlas has or a figure too long to work
// with, before anything is worked out from them.
func opticsCounts(all *optics.Atlas) string {
	if n := len(all.Records); n == 0 || n > mostIndices {
		return fmt.Sprintf("%d records", n)
	}
	if n := len(all.Stones) + len(all.Told); n > mostIndexed {
		return fmt.Sprintf("%d stones", n)
	}
	for _, r := range all.Records {
		if len(r.Rows) > mostIndexRows || len(r.Constants) > mostNames {
			return fmt.Sprintf("%s has %d rows and %d constants", r.Key, len(r.Rows), len(r.Constants))
		}
		numbers := append([]figures.Decimal{r.Low, r.High}, r.Constants...)
		for _, row := range r.Rows {
			numbers = append(numbers, row.At, row.Index)
		}
		for _, d := range numbers {
			if d.Places > mostPlaces || d.Places < -mostPlaces {
				return fmt.Sprintf("%s has a figure of %d places", r.Key, d.Places)
			}
		}
	}
	for _, s := range all.Stones {
		if len(s.Records) > mostNames {
			return fmt.Sprintf("%s has %d records", s.Key, len(s.Records))
		}
	}
	if n := len(all.Doubles); n > mostNames {
		return fmt.Sprintf("%d stones of two rays", n)
	}
	for _, d := range all.Doubles {
		if len(d.Records)+len(d.Told) > mostNames {
			return fmt.Sprintf("%s has %d records and %d figures", d.Key, len(d.Records), len(d.Told))
		}
		for _, t := range d.Told {
			if t.Places > mostPlaces || t.Places < 0 {
				return fmt.Sprintf("%s has a figure of %d places", d.Key, t.Places)
			}
		}
	}
	for _, t := range all.Told {
		if len(t.Stones) > mostNames || t.Spread.Places > mostPlaces || t.Spread.Places < 0 {
			return fmt.Sprintf("%s is told of %d stones to %d places", t.Of, len(t.Stones), t.Spread.Places)
		}
	}
	return ""
}
