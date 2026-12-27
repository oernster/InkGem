package packed

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"path"
	"path/filepath"
	"strings"

	"inkgem/internal/application"
	"inkgem/internal/domain/photo"
)

// The photographs of light in a stone, with their folder.
const (
	PhotosFile   = "photos.json"
	photosFolder = "photos"
	mostPhotos   = 50
)

//go:embed data/photos.json data/photos
var photoFiles embed.FS

// ErrPhotos is data that is not that of this atlas.
var ErrPhotos = errors.New("not the photographs of this atlas: go run ./cmd/packgem -only photos makes them")

// Photos are what is said of those built in. A failure is a build defect.
func Photos() (photo.Album, error) {
	raw, err := photoFiles.ReadFile(path.Join(gemsUnder, PhotosFile))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrPhotos, err)
	}
	return ReadPhotos(raw)
}

// ReadPhotos reads what WritePhotos wrote.
func ReadPhotos(raw []byte) (out photo.Album, err error) {
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrPhotos, err)
	}
	if n := len(out); n == 0 || n > mostPhotos {
		return nil, fmt.Errorf("%w: there are %d", ErrPhotos, n)
	}
	return out, nil
}

// WritePhotos writes them and what is said of them into a folder.
func WritePhotos(data string, all photo.Album, of map[string]Photographed) error {
	raw, err := json.Marshal(all)
	if err != nil {
		return err
	}
	if err := writePhotographs(filepath.Join(data, photosFolder), of); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(data, PhotosFile), append(raw, '\n'), readable)
}

// Picture is a photograph by the key a page gives it: one of light in a stone, one of the
// treatments' own or a stone's.
func Picture(key string, small bool) (image.Image, error) {
	for starts, from := range map[string]struct {
		files  embed.FS
		folder string
	}{application.LightPictures: {photoFiles, photosFolder}, application.TreatmentPictures: {treatmentFiles, treatmentsFolder}} {
		if own, ours := strings.CutPrefix(key, starts); ours {
			return pictureIn(from.files, from.folder, own, small)
		}
	}
	return pictureIn(gemFiles, gemsFolder, key, small)
}

// pictureIn is a photograph of a folder, whole for its page or small for a grid.
func pictureIn(files embed.FS, folder, key string, small bool) (image.Image, error) {
	ends := wholeEnds
	if small {
		ends = smallEnds
	}
	raw, err := files.ReadFile(path.Join(gemsUnder, folder, key+ends))
	if err != nil {
		return nil, err
	}
	return jpeg.Decode(bytes.NewReader(raw))
}
