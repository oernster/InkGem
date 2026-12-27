package spectra

import (
	"fmt"
	"slices"
)

// The least steps the curves are kept in: a tenth of a cm⁻¹ and of a nanometre across; up, a
// ten-thousandth of a Raman record's own range and a thousandth of a hundredth of the light.
const (
	Tenth = 10
	Whole = 10_000
	All   = 100_000
)

// Peak is a top of a Raman spectrum: where it stands in tenths of a cm⁻¹ and how high over the
// ground beside it, in thousandths of the strongest.
type Peak struct{ At, Share int }

// Raman is how one specimen shifts a laser's light. What its record does not state is empty.
type Raman struct {
	Stone       string // the atlas's key
	Key         string // of the record
	Named       string // the mineral as the record names it
	Archive     string // that holds the record with the terms it is under
	Address     string
	By          []string
	Year        string
	Sample      string `json:",omitempty"`
	Laser       string `json:",omitempty"` // in nm
	Resolution  string `json:",omitempty"` // in cm⁻¹
	Temperature string `json:",omitempty"` // in K
	Turned      string `json:",omitempty"` // how the crystal stood to the light
	Place       string `json:",omitempty"`
	Mixture     bool   `json:",omitempty"` // the sample holds another mineral too
	Peaks       []Peak // the strongest first
	Line        Curve
}

// Check refuses a record with no name, a curve that is none or a peak that does not stand on it.
func (r *Raman) Check() error {
	if r.Stone == "" || r.Key == "" || r.Archive == "" || r.Address == "" || len(r.By) == 0 || len(r.Peaks) == 0 {
		return fmt.Errorf("%w: a record %q of %q with %d peaks", ErrSpectra, r.Key, r.Stone, len(r.Peaks))
	}
	if err := r.Line.Check(); err != nil {
		return fmt.Errorf("%s: %w", r.Key, err)
	}
	for i, p := range r.Peaks {
		if _, on := slices.BinarySearch(r.Line.At, p.At); !on || i > 0 && p.Share > r.Peaks[i-1].Share {
			return fmt.Errorf("%w: %s has a peak at %d that is not on its curve or not in its place", ErrSpectra, r.Key, p.At)
		}
	}
	return nil
}

// Near is how far from another a peak may stand and be the same, in tenths of a cm⁻¹.
const Near = 10 * Tenth

// Tried is a record held against the others of its mineral, with the instrument it is from.
type Tried struct {
	Key, Stone, Device string
	Peaks              []Peak
}

// has says that a record has a peak where another has its strongest.
func (t Tried) has(strongest Peak) bool {
	return slices.ContainsFunc(t.Peaks, func(p Peak) bool {
		off := p.At - strongest.At
		return max(off, -off) <= Near
	})
}

// Disagreeing are the records to leave out, each with the reason (FR-099). One is left out if
// none of the others of its mineral has a peak where its strongest is; a mineral with one
// record has none to disagree with. Where two others agree against a record the fault is its
// instrument's, so what that measured of other minerals goes with it.
func Disagreeing(all []Tried) map[string]string {
	const against = 2
	out, faulty := map[string]string{}, map[string]bool{}
	for _, t := range all {
		var others []Tried
		alone := true
		for _, o := range all {
			if o.Stone == t.Stone && o.Key != t.Key {
				others = append(others, o)
				alone = alone && !o.has(t.Peaks[0])
			}
		}
		if len(others) == 0 || !alone {
			continue
		}
		out[t.Key] = "no other record of the mineral has a peak where its strongest is"
		if len(others) >= against && t.Device != "" && agree(others) {
			faulty[t.Device] = true
		}
	}
	for _, t := range all {
		if out[t.Key] == "" && faulty[t.Device] {
			out[t.Key] = "its instrument disagrees with the others on another mineral"
		}
	}
	return out
}

// agree says that each of some records has a peak where the first has its strongest.
func agree(of []Tried) bool {
	return !slices.ContainsFunc(of, func(t Tried) bool { return !t.has(of[0].Peaks[0]) })
}

// Reflected is the share of light a mineral sends back at each wavelength, in tenths of a
// nanometre, as one instrument measured it on one sample. Points and Beyond are how many places
// it was measured at in the light we see and in the infrared that is shown.
type Reflected struct {
	Stone, Sample, Record, Device string
	Points, Beyond                int
	Line                          Curve
}

// Infrared is how far past red the light sent back is shown, in nanometres.
const Infrared = 2500

// Check refuses a curve that is none or that leaves out a part of the light we see.
func (r *Reflected) Check() error {
	if r.Stone == "" || r.Sample == "" || r.Record == "" || r.Device == "" || r.Points < 1 || r.Beyond < 1 {
		return fmt.Errorf("%w: a sample %q of %q", ErrSpectra, r.Sample, r.Stone)
	}
	if err := r.Line.Check(); err != nil {
		return fmt.Errorf("%s: %w", r.Sample, err)
	}
	if from, to := r.Line.Ends(); from > Violet*Tenth || to <= Red*Tenth {
		return fmt.Errorf("%w: %s from %d to %d", ErrSpectra, r.Sample, from, to)
	}
	if top := slices.Max(r.Line.Up); top > All || slices.Min(r.Line.Up) < 0 {
		return fmt.Errorf("%w: %s sends back %d", ErrSpectra, r.Sample, top)
	}
	return nil
}
