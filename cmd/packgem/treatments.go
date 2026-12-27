package main

import (
	"context"
	_ "embed" // the list
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	_ "golang.org/x/image/tiff" // one photograph is kept so

	"remarkablepro-common/infrastructure/pinned"
	"remarkablepro-common/infrastructure/wikibox"
	"remarkablepro-common/ui/canvas"

	"inkgem/internal/infrastructure/packed"
	"inkgem/internal/infrastructure/sources"
)

// treatmentList is the treatments, the grown stones, the imitations and the inclusions as
// they are kept by hand.
//
//go:embed treatments.json
var treatmentList []byte

// shot is a photograph read from the folder of those kept, else fetched.
type shot sources.WrittenShot

// Bytes answers sources.Bytes.
func (s shot) Bytes(ctx context.Context, link string) ([]byte, error) {
	const wait = 9 * time.Second // between two files asked for
	return had(ctx, pinned.Source{Name: s.Key, Address: link, Sum: s.Sum}, wait)
}

// treatments makes what happened to a stone from its list: every sentence is held to its
// article and every photograph to its sum (FR-082, FR-104 to FR-108).
func (m maker) treatments(ctx context.Context) error {
	var in sources.WrittenTreatments
	if err := json.Unmarshal(treatmentList, &in); err != nil {
		return err
	}
	stones, err := packed.Gems()
	if err != nil {
		return err
	}
	all, err := sources.Treatments(in, stones)
	passages := sources.TreatmentPassages(in)
	if err = errors.Join(err, wikibox.Check(ctx, m.wiki, passages)); err != nil {
		return err
	}
	photographs := map[string]packed.Photographed{}
	for _, p := range in.Pictures {
		whole, small, fault := sources.PhotographIn(ctx, shot(p), originals, canvas.Whole, p.WrittenPicture, sources.ShotRoom, sources.SmallShotRoom)
		if fault != nil {
			err = errors.Join(err, fmt.Errorf("%s: %w", p.Key, fault))
		}
		photographs[p.Key] = packed.Photographed{Whole: whole, Small: small}
	}
	if err != nil {
		return err
	}
	size := 0
	for _, p := range photographs {
		size += len(p.Whole) + len(p.Small)
	}
	fmt.Println(len(all.Treatments), "treatments,", len(all.Ways), "ways,", len(all.Pairs), "pairs and", len(all.Inclusions), "inclusions from", len(passages), "articles;",
		len(photographs), "photographs of", size, "bytes")
	if err := packed.WriteTreatments(target, all, photographs); err != nil {
		return err
	}
	return os.WriteFile(credits, []byte(sources.Credits(stones.Stones, all.Pictures)), readable)
}
