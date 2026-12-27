package packed

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"inkgem/internal/application"
	"inkgem/internal/domain/photo"
)

// FR-003, FR-092, FR-111: both photographs of light in a stone are there with their maker and
// a licence that lets them be passed on.
func TestThePhotographsOfLight(t *testing.T) {
	t.Parallel()
	all, err := Photos()
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{application.CalcitePicture, application.IolitePicture} {
		p := all.Of(key)
		if p.Maker == "" || p.Words == "" || !strings.HasPrefix(p.Page, "https://commons.wikimedia.org/wiki/File:") || (p.Licence != "CC0" && p.Licence != "Public domain") {
			t.Errorf("%+v", p)
		}
		if img, err := Picture(application.LightPictures+key, false); err != nil || img.Bounds().Empty() {
			t.Errorf("%s: %v", key, err)
		}
	}
	files, err := photoFiles.ReadDir("data/photos")
	if err != nil || len(files) != 2*len(all) {
		t.Errorf("%d files for %d photographs, %v", len(files), len(all), err)
	}
}

func TestThePhotographsAreWrittenAndRead(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	if err := WritePhotos(folder, photo.Album{{Key: "a"}}, map[string]Photographed{"a": {}}); err != nil {
		t.Fatal(err)
	}
	if err := WritePhotos(filepath.Join(folder, PhotosFile), nil, nil); err == nil {
		t.Error("a folder that is a file is written to")
	}
	for bad, want := range map[string]error{"[]": ErrPhotos, "no": ErrPhotos, "[" + strings.Repeat("{},", mostPhotos) + "{}]": ErrPhotos, `[{"Key":"a"}]`: nil} {
		if _, err := ReadPhotos([]byte(bad)); !errors.Is(err, want) {
			t.Errorf("%.9s: %v", bad, err)
		}
	}
}
