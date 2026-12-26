package main

import (
	"testing"

	"remarkablepro-common/infrastructure/pinned"
)

// FR-062: every structure used is named with its version and every page with its revision.
func TestTheListOfStructuresIsWhole(t *testing.T) {
	t.Parallel()
	in, err := writtenStructures()
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range in.Structures {
		if (w.File == "") != (w.Laid != nil) || w.File != "" && len(w.Sum) != len(pinned.Sum(nil)) {
			t.Errorf("%s: file %q with sum %q", w.Name, w.File, w.Sum)
		}
	}
	pages, err := StructurePages()
	if err != nil || len(pages) == 0 {
		t.Fatal(pages, err)
	}
	for title, revision := range pages {
		if revision == 0 {
			t.Errorf("no revision of %s", title)
		}
	}
}
