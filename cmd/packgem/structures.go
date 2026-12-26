package main

import (
	"context"
	_ "embed" // which structures are used
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"remarkablepro-common/infrastructure/pinned"

	"inkgem/internal/infrastructure/packed"
	"inkgem/internal/infrastructure/sources"
)

const (
	// openDatabase serves the files of the Crystallography Open Database by number. A
	// mirror writes the date in another way, so only this address has the files pinned.
	openDatabase = "http://www.crystallography.net/cod/"
	// between is how long it is left alone from one file to the next.
	between = 8 * time.Second
)

// structuresList are the structures used, the pieces of their articles and the records
// left out.
//
//go:embed structures.json
var structuresList []byte

// StructurePages are the articles that Structures reads, by title with their revisions.
func StructurePages() (map[string]int64, error) {
	in, err := writtenStructures()
	return in.Revisions(), err
}

func writtenStructures() (in sources.WrittenStructures, err error) {
	return in, json.Unmarshal(structuresList, &in)
}

// Structures makes the crystals' structures from the files that structures.json names and
// from the wikitexts of StructurePages by title (FR-062, FR-063).
func Structures(ctx context.Context, pages map[string]string) error {
	in, err := writtenStructures()
	if err != nil {
		return err
	}
	files := map[string][]byte{}
	for _, w := range in.Structures {
		if w.File == "" {
			continue
		}
		if files[w.File], err = had(ctx, pinned.Source{Name: w.File, Address: openDatabase + w.File, Sum: w.Sum}, between); err != nil {
			return err
		}
	}
	all, err := sources.Structures(in, pages, files)
	if err != nil {
		return err
	}
	raw, err := packed.EncodeStructures(all)
	if err != nil {
		return err
	}
	for _, s := range all.Structures {
		fmt.Printf("%s %s: %s kg/m³, its mineral %s to %s\n", s.Name, s.Record, s.Density, s.Least, s.Most)
	}
	fmt.Println(len(all.Structures), "structures,", len(in.Left), "records left out,", len(raw), "bytes")
	return os.WriteFile(filepath.Join(target, packed.StructuresFile), raw, readable)
}
