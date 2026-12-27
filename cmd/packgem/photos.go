package main

import (
	"context"
	_ "embed" // the list
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"remarkablepro-common/ui/canvas"

	"inkgem/internal/infrastructure/packed"
	"inkgem/internal/infrastructure/sources"
)

// photoList is the photographs of light in a stone as they are kept by hand.
//
//go:embed photos.json
var photoList []byte

// photographed makes the two pictures of each of some, held to their sums.
func photographed(ctx context.Context, of []sources.WrittenShot) (out map[string]packed.Photographed, err error) {
	out = map[string]packed.Photographed{}
	for _, p := range of {
		whole, small, fault := sources.PhotographIn(ctx, shot(p), originals, canvas.Whole, p.WrittenPicture, sources.ShotRoom, sources.SmallShotRoom)
		if fault != nil {
			err = errors.Join(err, fmt.Errorf("%s: %w", p.Key, fault))
		}
		out[p.Key] = packed.Photographed{Whole: whole, Small: small}
	}
	return out, err
}

// photos makes the photographs of light in a stone (FR-092 and FR-111).
func photos(ctx context.Context) error {
	var in []sources.WrittenShot
	if err := json.Unmarshal(photoList, &in); err != nil {
		return err
	}
	made, err := photographed(ctx, in)
	if err != nil {
		return err
	}
	fmt.Println(len(made), "photographs of light in a stone")
	if err := packed.WritePhotos(target, sources.Album(in), made); err != nil {
		return err
	}
	return writeCredits()
}

// writeCredits writes who made every photograph built in.
func writeCredits() error {
	stones, err := packed.ReadGems(os.DirFS(target))
	if err != nil {
		return err
	}
	light, err := read(packed.PhotosFile, packed.ReadPhotos)
	if err != nil {
		return err
	}
	treated, err := read(packed.TreatmentsFile, packed.ReadTreatments)
	if err != nil {
		return err
	}
	return os.WriteFile(credits, []byte(sources.Credits(stones.Stones, light, treated.Pictures)), readable)
}

// read is a file just written, which what is built into this command may not hold yet.
func read[T any](name string, by func([]byte) (T, error)) (out T, err error) {
	raw, err := os.ReadFile(target + "/" + name)
	if err != nil {
		return out, err
	}
	return by(raw)
}
