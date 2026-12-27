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
	"inkgem/internal/domain/treatments"
)

// The treatments with the folder of their photographs, two to each as the stones have them.
const (
	TreatmentsFile   = "treatments.json"
	treatmentsFolder = "treatments"
)

//go:embed data/treatments.json data/treatments
var treatmentFiles embed.FS

// ErrTreatments is data that is not that of this atlas.
var ErrTreatments = errors.New("not the treatments of this atlas: go run ./cmd/packgem -only treatments makes them")

// Treatments are those built in. A failure is a build defect, since the file is part of the
// binary.
func Treatments() (*treatments.Atlas, error) {
	raw, err := treatmentFiles.ReadFile(path.Join(gemsUnder, TreatmentsFile))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrTreatments, err)
	}
	return ReadTreatments(raw)
}

// ReadTreatments reads what WriteTreatments wrote.
func ReadTreatments(raw []byte) (*treatments.Atlas, error) {
	var out treatments.Atlas
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrTreatments, err)
	}
	if len(out.Treatments) == 0 {
		return nil, fmt.Errorf("%w: there are none", ErrTreatments)
	}
	return &out, nil
}

// Picture is a photograph by the key a page gives it: one of the treatments' own or a stone's.
func Picture(key string, small bool) (image.Image, error) {
	own, ours := strings.CutPrefix(key, application.TreatmentPictures)
	if !ours {
		return GemPicture(key, small)
	}
	ends := wholeEnds
	if small {
		ends = smallEnds
	}
	raw, err := treatmentFiles.ReadFile(path.Join(gemsUnder, treatmentsFolder, own+ends))
	if err != nil {
		return nil, err
	}
	return jpeg.Decode(bytes.NewReader(raw))
}

// WriteTreatments writes the treatments and their photographs by their keys into a folder.
func WriteTreatments(data string, all treatments.Atlas, of map[string]Photographed) error {
	raw, err := json.Marshal(all)
	if err != nil {
		return err
	}
	if err := writePhotographs(filepath.Join(data, treatmentsFolder), of); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(data, TreatmentsFile), append(raw, '\n'), readable)
}
