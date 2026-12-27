package packed

import (
	"errors"
	"image"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"inkgem/internal/application"
	"inkgem/internal/domain/treatments"
)

func treated(t *testing.T) *treatments.Atlas {
	t.Helper()
	a, err := Treatments()
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// No sentence built in gives a temperature, a pressure, a time or a mixture for treating or
// growing a stone (FR-104). How many of the animals in amber are insects is none of these.
func TestNoSentenceIsARecipe(t *testing.T) {
	t.Parallel()
	const insects = "life, "
	degrees := regexp.MustCompile(`\d[\d,. ]*(?:°|degrees|[Kk]elvin|bars?\b|[KMG]?Pa\b)`)
	seen := 0
	treated(t).Sayings(func(about string, s treatments.Saying) {
		seen++
		if s.Text == "" || s.Article == "" || s.Revision == 0 {
			t.Errorf("%s: %+v is not a sentence of an article", about, s)
		}
		if found := treatments.Recipe(s.Text); (found != "" && about != insects) || degrees.MatchString(s.Text) {
			t.Errorf("%s: %q says %q", about, s.Text, found)
		}
	})
	const fewest = 300
	if seen < fewest {
		t.Errorf("only %d sentences were read", seen)
	}
}

// Every photograph is there in its two sizes with its maker and a licence that lets it be
// passed on, the large one no larger than a page has room for (FR-107, FR-003).
func TestTheTreatmentsPhotographs(t *testing.T) {
	t.Parallel()
	const wide, tall, smallWide, smallTall = 1500, 1000, 640, 480
	a := treated(t)
	for _, p := range a.Pictures {
		if p.Maker == "" || p.Words == "" || !strings.HasPrefix(p.Page, "https://commons.wikimedia.org/wiki/File:") || (!strings.HasPrefix(p.Licence, "CC") && p.Licence != "Public domain") {
			t.Errorf("%+v", p)
		}
		for small, room := range map[bool]image.Point{false: {X: wide, Y: tall}, true: {X: smallWide, Y: smallTall}} {
			img, err := Picture(application.TreatmentPictures+p.Key, small)
			if err != nil {
				t.Fatal(err)
			}
			if size := img.Bounds().Size(); size.X > room.X || size.Y > room.Y || size.X == 0 {
				t.Errorf("%s is %v", p.Key, size)
			}
		}
	}
	files, err := treatmentFiles.ReadDir("data/treatments")
	if err != nil || len(files) != 2*len(a.Pictures) {
		t.Errorf("%d files for %d photographs, %v", len(files), len(a.Pictures), err)
	}
	if _, err := Picture("ruby", true); err != nil {
		t.Errorf("a stone's own photograph: %v", err)
	}
	if _, err := Picture(application.TreatmentPictures+"none", false); err == nil {
		t.Error("a photograph that is not there is shown")
	}
}

// What is written is read again as it was; what is not this atlas's data is refused.
func TestTheTreatmentsAreWrittenAndRead(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	all := treatments.Atlas{Treatments: []treatments.Kind{{ID: "heating"}}}
	if err := WriteTreatments(folder, all, map[string]Photographed{"a": {Whole: []byte("w"), Small: []byte("s")}}); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(folder, TreatmentsFile))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := ReadTreatments(raw); err != nil || got.Treatments[0].ID != "heating" {
		t.Errorf("%+v, %v", got, err)
	}
	for _, bad := range []string{"{}", "no"} {
		if _, err := ReadTreatments([]byte(bad)); !errors.Is(err, ErrTreatments) {
			t.Errorf("%s: %v", bad, err)
		}
	}
	if err := WriteTreatments(filepath.Join(folder, TreatmentsFile), all, nil); err == nil {
		t.Error("a folder that is a file is written to")
	}
}
