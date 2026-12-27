package main

import (
	"context"
	_ "embed" // the list
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"remarkablepro-common/infrastructure/picture"
	"remarkablepro-common/infrastructure/wikibox"
	"remarkablepro-common/infrastructure/wikipedia"
	"remarkablepro-common/ui/canvas"

	"inkgem/internal/infrastructure/packed"
	"inkgem/internal/infrastructure/sources"
)

// gemList is the gemstones and the minerals as they are kept by hand.
//
//go:embed gems.json
var gemList []byte

// credits is written with the photographs.
const credits = "SOURCES.md"

// originals are the limits of the photographs before they are made smaller.
var originals = picture.Limits{Bytes: 48 << 20, Side: 8192}

// smith reads the tables of the book that optics.json names.
func smith(ctx context.Context) (sources.Smith, error) {
	var in sources.WrittenOptics
	if err := json.Unmarshal(chosen, &in); err != nil {
		return sources.Smith{}, err
	}
	book, err := had(ctx, in.Book, 0)
	if err != nil {
		return sources.Smith{}, err
	}
	return sources.ReadSmith(string(book))
}

// gems makes the gemstones and the minerals from their articles' boxes, held to
// their rulings, with their photographs (FR-020 to FR-032).
func (m maker) gems(ctx context.Context) error {
	var in sources.Written
	if err := json.Unmarshal(gemList, &in); err != nil {
		return err
	}
	pages, err := wikibox.Pages(ctx, m.client, wikipedia.API, in.Pages)
	if err != nil {
		return err
	}
	tables, err := smith(ctx)
	if err != nil {
		return err
	}
	all, passed, err := sources.Gems(in, pages, tables)
	for _, p := range passed {
		fmt.Println("no figure:", p)
	}
	if err = errors.Join(err, wikibox.Check(ctx, m.wiki, sources.GemPassages(in))); err != nil {
		return err
	}
	photographs := map[string]packed.Photographed{}
	from := picture.Within(m.client, originals)
	for _, w := range in.Stones {
		if w.Picture == nil {
			continue
		}
		whole, small, fault := sources.Photograph(ctx, from, originals, canvas.Whole, *w.Picture)
		if fault != nil {
			err = errors.Join(err, fmt.Errorf("%s: %w", w.ID, fault))
		}
		photographs[w.ID] = packed.Photographed{Whole: whole, Small: small}
	}
	if err != nil {
		return err
	}
	fmt.Println(len(all), "stones;", len(photographs), "photographed")
	if err := packed.WriteGems(target, all, photographs); err != nil {
		return err
	}
	treated, err := packed.Treatments()
	if err != nil {
		return err
	}
	return os.WriteFile(credits, []byte(sources.Credits(all, treated.Pictures)), readable)
}
