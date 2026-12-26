package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"remarkablepro-common/infrastructure/pinned"
)

const (
	readable = 0o644
	folders  = 0o755

	// whole keeps the pinned reader from taking one file out of an archive: this part of
	// an address is never sent.
	whole = "#whole"
)

// had is a source from the folder of those kept; one that is not there is fetched
// after a wait and kept once it is known to be the version named.
func had(ctx context.Context, s pinned.Source, wait time.Duration) ([]byte, error) {
	body, err := s.Read(ctx, kept)
	if err == nil || !errors.Is(err, fs.ErrNotExist) {
		return body, errors.Join(err, pinned.Check(s.Name, s.Sum, body))
	}
	fmt.Println("Fetching", s.Address)
	select {
	case <-time.After(wait):
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	fetched := s
	fetched.Address += whole
	if body, err = fetched.Read(ctx, ""); err != nil {
		return nil, err
	}
	if err := pinned.Check(s.Name, s.Sum, body); err != nil {
		return nil, err
	}
	return body, errors.Join(os.MkdirAll(kept, folders), os.WriteFile(filepath.Join(kept, s.Name), body, readable))
}
