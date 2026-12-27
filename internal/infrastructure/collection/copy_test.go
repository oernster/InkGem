package collection

import (
	"image/color"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"remarkablepro-common/domain/ink"
	commonkit "remarkablepro-common/testkit"

	"inkgem/internal/application"
	"inkgem/internal/domain/collection"
	"inkgem/testkit"
)

// copying is a collection of two stones, one with three pages of notes: one written on, one
// with ink that is hidden and an empty one.
func copying() (application.Copying, []collection.Stone) {
	second := collection.Stone{ID: 2, Name: ink.Words{Typed: `</script><b>"one" & two`}}
	first := testkit.Emerald(1)
	on := func(hidden bool, strokes []ink.Stroke) ink.Page {
		return ink.Page{Layers: []ink.Layer{{Strokes: strokes, Hidden: hidden}}}
	}
	notes := ink.Book{Pages: []ink.Page{on(false, testkit.Line(500)), on(true, testkit.Line(600)), on(false, nil)}}
	return application.Copying{Title: "My collection", Says: "By hand.", Stones: []application.CopiedStone{
		{Stone: second, Called: second.Name.Typed, Lines: []application.StoneLine{{Label: "Shape", Value: "Not known"}}},
		{Stone: first, Called: "Your emerald", Lines: []application.StoneLine{{Label: "Length", Value: "9.1 mm"}}, Notes: notes},
	}}, []collection.Stone{second, first}
}

// inks are those of a pen, told from each other.
func inks(h ink.Hue) color.RGBA { return color.RGBA{A: 0xff, R: uint8(h)} }

func copied(t *testing.T) (page []byte, stones []collection.Stone) {
	t.Helper()
	of, stones := copying()
	path := filepath.Join(t.TempDir(), "copy.html")
	at, err := CopyTo(path, inks).Copy(of)
	if err != nil || at != path {
		t.Fatalf("copied to %q, %v", at, err)
	}
	if page, err = os.ReadFile(path); err != nil {
		t.Fatal(err)
	}
	return page, stones
}

// FR-084: the data within a copy, read back, gives the same stones.
func TestACopyReadBack(t *testing.T) {
	t.Parallel()
	page, stones := copied(t)
	got, err := Stones(page)
	if err != nil || !reflect.DeepEqual(got, stones) {
		t.Errorf("read back %+v, %v", got, err)
	}
	if _, err := Stones([]byte("<p>")); err == nil {
		t.Error("a page with no data is read")
	}
}

// FR-084: a copy needs nothing but itself, so that it opens with no network, with every word that
// was typed.
func TestACopyStandsAlone(t *testing.T) {
	t.Parallel()
	page, _ := copied(t)
	seen, words := commonkit.StandsAlone(t, page)
	// A drawing for the name by hand and one for the page of notes that shows ink.
	if seen["section"] != 2 || seen["svg"] != 2 || seen["path"] != 2 || seen["b"] != 0 {
		t.Errorf("it has %v", seen)
	}
	for _, say := range []string{`</script><b>"one" & two`, "Your emerald", "9.1 mm", "a gem fair", "By hand."} {
		if !strings.Contains(words, say) {
			t.Errorf("it does not say %q", say)
		}
	}
}

// FR-084: a copy that cannot be written says so.
func TestACopyThatCannotBeWritten(t *testing.T) {
	t.Parallel()
	of, _ := copying()
	file := filepath.Join(t.TempDir(), "full")
	write(t, file, "")
	if _, err := CopyTo(filepath.Join(file, "copy.html"), inks).Copy(of); err == nil {
		t.Error("it is written")
	}
}
