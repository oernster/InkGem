package packed

import (
	"bytes"
	"errors"
	"slices"
	"testing"

	"inkgem/internal/domain/spectra"
)

func spectraHeld(t *testing.T) spectra.Atlas {
	t.Helper()
	all, err := Spectra()
	if err != nil {
		t.Fatal(err)
	}
	return all
}

// FR-080, FR-095, FR-096, FR-098, FR-099: as many of each kind are held as were gathered.
func TestTheSpectraHeld(t *testing.T) {
	t.Parallel()
	all := spectraHeld(t)
	var minerals []string
	for _, r := range all.Records {
		minerals = append(minerals, r.Stone)
	}
	slices.Sort(minerals)
	for what, n := range map[string][2]int{
		"rows of the paper": {len(all.Rows), 97}, "Raman records": {len(all.Records), 42}, "minerals with one": {len(slices.Compact(minerals)), 22},
		"samples": {len(all.Reflected), 59}, "stones with a cause": {len(all.Why), 84},
		"stones that change colour": {len(all.Turned), 48},
	} {
		if n[0] != n[1] {
			t.Errorf("%s: %d, not %d", what, n[0], n[1])
		}
	}
	for _, stone := range []string{"ruby", "emerald", "sapphire-blue", "alexandrite"} {
		if all.WhyOf(stone) == nil {
			t.Errorf("nothing says why %s has its colour", stone)
		}
	}
	for _, stone := range []string{"corundum", "ruby", "sapphire-blue"} {
		if len(all.RecordsOf(stone)) > 0 {
			t.Errorf("%s has a Raman spectrum", stone)
		}
	}
	for _, r := range all.RecordsOf("diamond") {
		if !r.Mixture {
			t.Errorf("%s is not said to be of a mixture", r.Key)
		}
	}
}

// FR-080: every spectrum is of a stone that the atlas has.
func TestEachSpectrumIsOfAStone(t *testing.T) {
	t.Parallel()
	all := spectraHeld(t)
	from, err := Sources()
	if err != nil {
		t.Fatal(err)
	}
	for _, stone := range all.Stones() {
		if from.Stones.Stone(stone) == nil {
			t.Errorf("there is no stone %s", stone)
		}
	}
	for _, of := range all.Turned {
		if s := from.Stones.Stone(of.Stone); s != nil && !s.Gem {
			t.Errorf("%s changes colour and is no gemstone", of.Stone)
		}
		if of.Mineral != "" && from.Stones.Stone(of.Mineral) == nil {
			t.Errorf("%s has the directions of %s, which is not held", of.Stone, of.Mineral)
		}
	}
}

// A file that is not whole or that holds what cannot be is refused; what is built in is written
// as it was read.
func TestABadSpectraFileIsRefused(t *testing.T) {
	t.Parallel()
	raw, err := EncodeSpectra(spectraHeld(t))
	if err != nil || !bytes.Equal(raw, spectraBuiltIn) {
		t.Fatalf("not written as it was read: %v", err)
	}
	for name, bad := range map[string][]byte{
		"empty": nil, "none": []byte("{}"), "cut": raw[:len(raw)/2], "too large": make([]byte, mostSpectraBytes+1),
	} {
		if _, err := ReadSpectra(bad); !errors.Is(err, ErrSpectra) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, plant := range map[string]func(*spectra.Atlas){
		"a band past red":     func(a *spectra.Atlas) { a.Rows[0].UpTo = spectra.Red + 1 },
		"too many of a kind":  func(a *spectra.Atlas) { a.Rows = make([]spectra.Row, mostSpectra+1) },
		"none of a kind":      func(a *spectra.Atlas) { a.Reflected = nil },
		"a curve too long":    func(a *spectra.Atlas) { a.Records[0].Line.At = make([]int, mostPlacesOn+1) },
		"a peak off its line": func(a *spectra.Atlas) { a.Records[0].Peaks[0].At++ },
	} {
		all := spectraHeld(t)
		plant(&all)
		if _, err := EncodeSpectra(all); !errors.Is(err, ErrSpectra) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
