package application_test

import (
	"reflect"
	"strconv"
	"strings"
	"testing"

	. "inkgem/internal/application"
	"inkgem/internal/domain/cut"
	"inkgem/internal/domain/optics"
)

const inLight = int(cut.Kinds) // the wavelength among what the steppers change

// FR-002, FR-050, FR-051, FR-053: the page opens on diamond as it is drawn.
func TestACutStone(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Cut)
	page := d.TheCut()
	same(t, "the title", page.Title, "A diamond lit from above")
	same(t, "its figures are", d.Head().Kind, "Worked out")
	same(t, "their source", d.Head().Credit, "Index: F. Peter, 1923, from refractiveindex.info, CC0. A flat slice, not a real stone.")
	whole := 0.0
	for i, want := range []string{"73.8%", "56.7%", "8.8%", "17.3%", "0.0%"} {
		same(t, page.Rows[i].Label, page.Rows[i].Value, want)
		share, err := strconv.ParseFloat(strings.TrimSuffix(page.Rows[i].Value, "%"), 64)
		if err != nil {
			t.Fatal(err)
		}
		if i != 1 { // which is a part of the first
			whole += share
		}
	}
	if whole < 99.8 || whole > 100.2 { // each is rounded
		t.Errorf("the shares add up to %v", whole)
	}
	same(t, "what is followed", len(page.Paths), len(cut.Shown()))
	same(t, "no real stone", strings.Contains(page.Words, "it is not a real round brilliant"), true)
	same(t, "no grade", strings.Contains(page.Words, "It is no grade of any stone"), true)
	same(t, "the same each time", reflect.DeepEqual(page, d.TheCut()), true)
}

// FR-050, FR-052: an arrow changes its own setting alone and stops where the shape would
// not be one.
func TestTheArrowsOfTheCut(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Cut)
	usual := d.TheCut()
	same(t, "what can be changed", len(usual.Steppers), int(cut.Kinds)+1)
	for i, of := range usual.Steppers {
		if !of.Less || !of.More {
			t.Errorf("%s cannot be changed", of.Label)
		}
		d.MoveCut(of.At, 1)
		for j, now := range d.TheCut().Steppers {
			same(t, of.Label+" changes "+now.Label, now.Value != usual.Steppers[j].Value, i == j)
		}
		for _, way := range []int{-1, 1} {
			for d.TheCut().Steppers[i].Less && way < 0 || d.TheCut().Steppers[i].More && way > 0 {
				d.MoveCut(of.At, way)
			}
			before := d.Page().Cut
			d.MoveCut(of.At, way)
			same(t, of.Label+" past its end", d.Page().Cut, before)
			same(t, "a slice", before.Settings.Valid(), true)
		}
		d.ResetCut()
		same(t, "after Reset", reflect.DeepEqual(d.TheCut(), usual), true)
	}
}

// FR-054: in diamond the three colours leave at different angles, which the words give.
func TestEachColour(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Cut)
	d.SeeCut(EachColour)
	page := d.TheCut()
	same(t, "the colours", len(page.Paths), 3)
	seen := map[string]bool{}
	for i, name := range []string{"Red", "Green", "Violet"} {
		same(t, "its name", page.Rows[i].Label, name)
		same(t, "its line", page.Paths[i].Name, name)
		seen[page.Rows[i].Value] = true
		last := page.Paths[i].Pieces[len(page.Paths[i].Pieces)-1]
		same(t, name+" is followed until it leaves", last.Kind, cut.Leaving)
	}
	same(t, "the angles they leave at", len(seen), 3)
	same(t, "red", page.Rows[0].Value+", "+page.Rows[0].Note, "9.40° to the left, 686.7 nm, index 2.4073")
	same(t, "a stepper of the light", len(page.Steppers), int(cut.Kinds))

	d.CutLight() // no change but to the whole of it
	d.SeeCut(EachColour)
	right := false
	for tilt := -30; tilt <= 30; tilt++ {
		d.ResetCut()
		d.MoveCut(int(cut.Tilt), tilt)
		right = right || strings.HasSuffix(d.TheCut().Rows[0].Value, "to the right")
	}
	same(t, "to the right at some tilt", right, true)
}

// FR-044, FR-054: a colour outside a stone's record is said to be and has no line. Where
// the colours part before they leave there is no one way out to compare.
func TestColoursThatCannotBeTold(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Cut)
	d.First()
	d.PickCut(place(t, d, "moissanite"))
	d.SeeCut(EachColour)
	page := d.TheCut()
	same(t, "violet in moissanite", page.Rows[2].Value+", "+page.Rows[2].Note, NotMeasured+", 430.8 nm")
	same(t, "the lines", len(page.Paths), 2)

	parted := false
	for i := range d.Optics.Stones {
		d.SeeCut(CutStones)
		d.PickCut(i)
		d.SeeCut(EachColour)
		for of := range cut.Kinds {
			for _, end := range []int{-farther, -7, 7, farther} {
				d.ResetCut()
				d.MoveCut(int(of), end)
				page := d.TheCut()
				if page.Rows[0].Value == "they part inside" {
					parted = true
					same(t, "what is drawn of them", len(page.Paths[0].Pieces) > 1, true)
				}
			}
		}
	}
	same(t, "some shape parts them", parted, true)
}

// FR-009, FR-050: the list goes back to the page it was opened from; light and stone go
// with the reader between a ray and a cut stone.
func TestChoosingAStoneToCut(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Cut)
	d.SeeCut(EachColour)
	d.First()
	same(t, "the list", d.TheCutStones().Rows[place(t, d, "diamond")].On, true)
	d.First()
	d.PickCut(place(t, d, "quartz"))
	same(t, "back", d.TheCut().Title+", "+d.TheCut().Heading, "Quartz lit from above, One ray: its angle from straight up")
	d.MoveCut(inLight, 1)
	d.RayOfCut()
	same(t, "its ray", d.TheLight().Title+" "+d.TheLight().Wave.Value, "Light leaving quartz 600 nm")
	d.LightIn("spinel")
	d.CutLight()
	same(t, "and cut", d.TheCut().Title, "A spinel lit from above")
	same(t, "in the same light", d.Page().Cut.Wave, 600)
	d.Contents()
	d.Show(Cut)
	same(t, "from the tile", d.TheCut().Title, "A spinel lit from above")
}

// FR-006, FR-016: each page has a name of its own; a stone's notes are those of the pages
// of light.
func TestCutKeptAndNoted(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Cut)
	for v, want := range map[CutView]string{WholeCut: "Cut: Diamond", EachColour: "Each colour: Diamond", CutStones: "Choose a stone",
		SolidCut: "Round brilliant: its facets", SolidLit: "Round brilliant: light in a diamond", AllCuts: "All cuts"} {
		d.SeeCut(v)
		d.Keep()
		after := opened(d.kept.State.Bookmarks[0])
		rows, _ := after.Bookmarks()
		same(t, "its name", rows[0].Name, want)
		after.Return(0)
		same(t, "the page kept", after.Page().Cut, d.Page().Cut)
		same(t, want+" has notes", d.NotesLabel() != "", v != CutStones && v != AllCuts)
	}
}

// A page kept by another version is put right rather than refused.
func TestCutMended(t *testing.T) {
	t.Parallel()
	d := opened(Page{Subject: Cut, Cut: CutAt{View: 99, From: CutStones, Stone: "unobtainium"}})
	d.Return(0)
	same(t, "what shows", d.Page().Cut, CutAt{Stone: "diamond", Settings: cut.Usual(), Wave: optics.Sodium, Solid: SolidAt{Cut: "round", Sky: SmallLamps, Turn: 14}})
}
