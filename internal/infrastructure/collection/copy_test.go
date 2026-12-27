package collection

import (
	"bytes"
	"encoding/xml"
	"errors"
	"image/color"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"remarkablepro-common/domain/ink"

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
	for name, page := range map[string][]byte{
		"no data": []byte("<p>"), "no end": page[:bytes.Index(page, before)+len(before)+1], "of another format": bytes.Replace(page, []byte(`"Format":1`), []byte(`"Format":9`), 1),
		"damaged": bytes.Replace(page, []byte(`"Format":1`), []byte(`"Format":`), 1),
	} {
		if _, err := Stones(page); err == nil {
			t.Errorf("%s: read", name)
		}
	}
}

// FR-084: a copy needs nothing but itself, so that it opens with no network. What was
// typed is words on it and never a part of the page.
func TestACopyStandsAlone(t *testing.T) {
	t.Parallel()
	page, _ := copied(t)
	if found := regexp.MustCompile(`(?i)https?:|//[a-z]|\b(src|href|srcset|action)\s*=|@import|url\(`).FindAll(page, -1); len(found) != 0 {
		t.Errorf("it asks for %q", found)
	}
	if n := bytes.Count(page, []byte("</script>")); n != 1 {
		t.Errorf("%d scripts end", n)
	}
	d := xml.NewDecoder(bytes.NewReader(page))
	d.Strict, d.AutoClose, d.Entity = false, xml.HTMLAutoClose, xml.HTMLEntity
	seen := map[string]int{}
	var words strings.Builder
	for {
		token, err := d.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		switch is := token.(type) {
		case xml.StartElement:
			seen[is.Name.Local]++
		case xml.CharData:
			words.Write(is)
		}
	}
	// A drawing for the name by hand and one for the page of notes that shows ink.
	if seen["section"] != 2 || seen["svg"] != 2 || seen["path"] != 2 || seen["b"] != 0 {
		t.Errorf("it has %v", seen)
	}
	for _, say := range []string{`</script><b>"one" & two`, "Your emerald", "9.1 mm", "a gem fair", "By hand."} {
		if !strings.Contains(words.String(), say) {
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
