package packed

import (
	_ "embed" // the spectra
	"encoding/json"
	"errors"
	"fmt"

	"inkgem/internal/domain/spectra"
)

// SpectraFile holds the spectra, in the folder data beside this file.
const SpectraFile = "spectra.json"

//go:embed data/spectra.json
var spectraBuiltIn []byte

// ErrSpectra is a file that does not hold the spectra of this atlas.
var ErrSpectra = errors.New("not the spectra of this atlas")

// More than there is of anything in the file, read as if it were not built in.
const (
	mostSpectraBytes = 4 << 20
	mostSpectra      = 500 // of a kind
	mostPlacesOn     = 5000
)

// Spectra are those built in. A failure is a build defect.
func Spectra() (spectra.Atlas, error) { return ReadSpectra(spectraBuiltIn) }

// EncodeSpectra writes them; what could not be read back is
// refused.
func EncodeSpectra(all spectra.Atlas) ([]byte, error) {
	raw, err := json.Marshal(all)
	if err != nil {
		return nil, err
	}
	raw = append(raw, '\n')
	_, err = ReadSpectra(raw)
	return raw, err
}

// ReadSpectra reads what EncodeSpectra wrote.
func ReadSpectra(raw []byte) (all spectra.Atlas, err error) {
	if len(raw) > mostSpectraBytes {
		return all, fmt.Errorf("%w: %d bytes", ErrSpectra, len(raw))
	}
	if err := json.Unmarshal(raw, &all); err != nil {
		return spectra.Atlas{}, fmt.Errorf("%w: %w", ErrSpectra, err)
	}
	for _, n := range []int{len(all.Rows), len(all.Records), len(all.Reflected), len(all.Why), len(all.Elements), len(all.Turned)} {
		if n == 0 || n > mostSpectra {
			return spectra.Atlas{}, fmt.Errorf("%w: %d of a kind", ErrSpectra, n)
		}
	}
	var lines []spectra.Curve
	for _, r := range all.Records {
		lines = append(lines, r.Line)
	}
	for _, r := range all.Reflected {
		lines = append(lines, r.Line)
	}
	for _, l := range lines {
		if n := len(l.At) + len(l.Up); n > mostPlacesOn {
			return spectra.Atlas{}, fmt.Errorf("%w: a curve of %d figures", ErrSpectra, n)
		}
	}
	if err := all.Check(); err != nil {
		return spectra.Atlas{}, fmt.Errorf("%w: %w", ErrSpectra, err)
	}
	return all, nil
}
