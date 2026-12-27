package sources

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/passage"

	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/spectra"
)

func writtenColours() (WrittenColours, []byte, *gems.Atlas) {
	stone := gems.Stone{ID: "iolite", Name: "Iolite"}
	stone.Words[gems.Pleochroism].Text = "Strong: X = pale yellow, green; Z = pale blue"
	return WrittenColours{Article: "List", Revision: 5, Stones: []WrittenTurned{{
		Turned: spectra.Turned{Stone: "iolite", Named: []string{"Violet"}, Strength: "strong", Axes: []spectra.Along{{Axis: "X", Words: "pale yellow, green"}},
			Seen: []string{"smoky-blue", "white"}, Says: []passage.Passage{{Article: "Cordierite", Sentences: []string{"It is violet."}}},
			Heated: passage.Passage{Article: "Cordierite", Sentences: []string{"It fades."}}},
		Lines: []WrittenLine{{Of: "Blue", Line: "Cordierite (aka Iolite) (orthorhombic; very strong): clear / light blue, or light blue / dark blue"}},
		Quote: "smoky-blue and white",
	}}}, []byte("the colours smoky-blue\r\nand white are"), gems.New([]gems.Stone{stone})
}

// FR-092: a line of the list is read whole, with each of two ways it tells of the colours; the
// line and the sentences are held to their articles.
func TestTheColoursAreReadAsWritten(t *testing.T) {
	t.Parallel()
	in, book, stones := writtenColours()
	all, err := Colours(in, book, stones)
	if err != nil {
		t.Fatal(err)
	}
	of := all[0].Listed
	if len(of) != 2 || of[0].Name != "Cordierite" || of[0].Strength != "very strong" || !slices.Equal(of[0].Colours, []string{"clear", "light blue"}) || !slices.Equal(of[1].Colours, []string{"light blue", "dark blue"}) {
		t.Errorf("read as %+v", of)
	}
	held := ColourPassages(in)
	if held["the list of iolite 1"].Sentences[0] != in.Stones[0].Lines[0].Line || held["the list of iolite 1"].Revision != 5 || held["the colours of iolite 1"].Article != "Cordierite" || held["heating iolite"].Text() != "It fades." {
		t.Errorf("held to %+v", held)
	}
}

// What no source says is refused.
func TestAColourNobodyNamesIsRefused(t *testing.T) {
	t.Parallel()
	for want, plant := range map[string]func(*WrittenTurned){
		`no stone called "jet"`:     func(w *WrittenTurned) { w.Stone = "jet" },
		`written "Cordierite blue"`: func(w *WrittenTurned) { w.Lines[0].Line = "Cordierite blue" },
		`says "red"`:                func(w *WrittenTurned) { w.Named = []string{"red"} },
		`says "weak"`:               func(w *WrittenTurned) { w.Strength = "weak" },
		`says "pale green"`:         func(w *WrittenTurned) { w.Axes[0].Words = "pale green" },
		`says "brown"`:              func(w *WrittenTurned) { w.Seen = []string{"brown"} },
		"the book does not say":     func(w *WrittenTurned) { w.Quote = "smoky-blue or white" },
	} {
		in, book, stones := writtenColours()
		plant(&in.Stones[0])
		if _, err := Colours(in, book, stones); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", want, err)
		}
	}
}
