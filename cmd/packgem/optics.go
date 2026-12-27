package main

import (
	"archive/zip"
	"bytes"
	"context"
	_ "embed" // which records are used
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"inkgem/internal/infrastructure/packed"
	"inkgem/internal/infrastructure/sources"
)

// chosen are the records used, the stones they are of and the records left out.
//
//go:embed optics.json
var chosen []byte

// Optics makes the refractive indices from the release of the refractiveindex.info database
// and the book that optics.json names (FR-040 to FR-046).
func Optics(ctx context.Context) error {
	var in sources.WrittenOptics
	if err := json.Unmarshal(chosen, &in); err != nil {
		return err
	}
	body, err := had(ctx, in.Archive, 0)
	if err != nil {
		return err
	}
	book, err := had(ctx, in.Book, 0)
	if err != nil {
		return err
	}
	stones, err := packed.Gems()
	if err != nil {
		return err
	}
	archive, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return err
	}
	all, err := sources.Optics(in, func(path string) ([]byte, error) { return fs.ReadFile(archive, path) }, book, stones)
	if err != nil {
		return err
	}
	raw, err := packed.EncodeOptics(all)
	if err != nil {
		return err
	}
	fmt.Println(len(all.Records), "records of an index for", len(all.Stones), "stones,", len(all.Told), "spreads told,", len(all.Doubles), "stones of two rays and", len(in.Left), "records left out")
	fmt.Println(packed.OpticsFile, len(raw), "bytes")
	return os.WriteFile(filepath.Join(target, packed.OpticsFile), raw, readable)
}
