// Package packed holds the data built into the atlas and the format it is written
// and read in. cmd/packgem makes the files from the published sources
// (REQUIREMENTS.md 6).
package packed

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	"inkgem/internal/domain/gems"
)

// The gemstones and the minerals with the folder of their photographs, two to each:
// the one for its page and the one for the grid.
const (
	GemsFile = "gems.json"

	gemsFolder = "gems"
	wholeEnds  = ".jpg"
	smallEnds  = "-small.jpg"
	gemsUnder  = "data"
)

//go:embed data/gems.json data/gems
var gemFiles embed.FS

// ErrGems is data that is not that of this atlas.
var ErrGems = errors.New("not the gemstones of this atlas: go run ./cmd/packgem makes them")

// Gems are the stones built in. A failure is a build defect, since the file is part
// of the binary.
func Gems() (*gems.Atlas, error) {
	in, err := fs.Sub(gemFiles, gemsUnder)
	if err != nil {
		return nil, err
	}
	return ReadGems(in)
}

// ReadGems reads the stones in a folder. Each stone's mineral must be among them.
func ReadGems(in fs.FS) (*gems.Atlas, error) {
	raw, err := fs.ReadFile(in, GemsFile)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrGems, err)
	}
	var all []gems.Stone
	if err := json.Unmarshal(raw, &all); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrGems, err)
	}
	atlas := gems.New(all)
	if len(all) == 0 {
		return nil, fmt.Errorf("%w: there are none", ErrGems)
	}
	for _, s := range all {
		if s.Of != "" && atlas.Stone(s.Of) == nil || s.Kind == gems.Variety && s.Of == "" || s.Kind >= gems.Kinds {
			return nil, fmt.Errorf("%w: %s is of %q", ErrGems, s.ID, s.Of)
		}
	}
	return atlas, nil
}

// GemPicture is a stone's photograph, whole for its page or small for the grid.
func GemPicture(id string, small bool) (image.Image, error) {
	ends := wholeEnds
	if small {
		ends = smallEnds
	}
	raw, err := gemFiles.ReadFile(path.Join(gemsUnder, gemsFolder, id+ends))
	if err != nil {
		return nil, err
	}
	return jpeg.Decode(bytes.NewReader(raw))
}

// Photographed is a stone's two pictures as JPEGs.
type Photographed struct{ Whole, Small []byte }

// WriteGems writes the stones and their photographs into a folder. Whatever
// photographs were there are taken away first, so that none outlives its stone.
func WriteGems(data string, all []gems.Stone, of map[string]Photographed) error {
	raw, err := json.Marshal(all)
	if err != nil {
		return err
	}
	if err := writePhotographs(filepath.Join(data, gemsFolder), of); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(data, GemsFile), append(raw, '\n'), readable)
}

// readable is how what the maker writes may be used.
const readable = 0o644

// writePhotographs writes the photographs of a folder in the place of all that were in it.
func writePhotographs(in string, of map[string]Photographed) error {
	const open = 0o755
	if err := errors.Join(os.RemoveAll(in), os.MkdirAll(in, open)); err != nil {
		return err
	}
	for key, p := range of {
		at := filepath.Join(in, key)
		if err := errors.Join(os.WriteFile(at+wholeEnds, p.Whole, readable), os.WriteFile(at+smallEnds, p.Small, readable)); err != nil {
			return err
		}
	}
	return nil
}
