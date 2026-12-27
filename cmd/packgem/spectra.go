package main

import (
	"context"
	_ "embed" // the list
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"time"

	"remarkablepro-common/infrastructure/pinned"
	"remarkablepro-common/infrastructure/wikibox"

	"inkgem/internal/infrastructure/packed"
	"inkgem/internal/infrastructure/sources"
)

// spectraList is the bands of Wherry's paper as they were typed from it, the records and the
// samples used, why each stone has its colour and the elements that are said to give it.
//
//go:embed spectra.json
var spectraList []byte

// betweenRecords is the wait before a record that is not kept is asked for.
const betweenRecords = 9 * time.Second

// spectra makes the atlas of spectra (FR-080, FR-095 to FR-099).
func (m maker) spectra(ctx context.Context) error {
	var in sources.WrittenSpectra
	if err := json.Unmarshal(spectraList, &in); err != nil {
		return err
	}
	all, left, err := sources.Spectra(in, func(s pinned.Source) ([]byte, error) { return had(ctx, s, betweenRecords) })
	for _, key := range slices.Sorted(maps.Keys(left)) {
		fmt.Println("left out:", key, "since", left[key])
	}
	if err = errors.Join(err, wikibox.Check(ctx, m.wiki, sources.SpectraPassages(in))); err != nil {
		return err
	}
	raw, err := packed.EncodeSpectra(all)
	if err != nil {
		return err
	}
	fmt.Println(len(all.Rows), "rows of bands,", len(all.Records), "of", len(in.Raman), "Raman records,", len(all.Reflected), "samples and", len(all.Why), "stones with a cause")
	fmt.Println(packed.SpectraFile, len(raw), "bytes")
	return os.WriteFile(filepath.Join(target, packed.SpectraFile), raw, readable)
}
