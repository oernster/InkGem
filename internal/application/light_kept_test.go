package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"

	. "inkgem/internal/application"
	"inkgem/internal/domain/optics"
)

// FR-009: the stone, the angle and the light stay as they were left.
func TestLightStaysAsItWasLeft(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Light)
	d.LightIn("spinel")
	d.TurnLight(11)
	d.ShiftLight(1)
	d.SeeLight(ByColour)
	d.Contents()
	d.Show(Light)
	page := d.TheLight()
	same(t, "from the tile", page.Title+" "+page.Angle.Value+" "+page.Wave.Value, "Light leaving a spinel 31.0° 600 nm")
	same(t, "the page it opens on", d.Page().Light.View, OneRay)
}

// FR-006, FR-013: each page is kept by its stone's key under a name of its own; a page
// about one stone has the stone's notebook.
func TestLightKeptAndNoted(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Light)
	d.LightIn("ruby")
	for v, want := range map[LightView]string{OneRay: "One ray: Ruby", ThrownBack: "Thrown back: Ruby", ByColour: "By colour: Diamond, Colourless sapphire, Quartz", LightStones: "Choose a stone", ColourStones: "Choose a stone"} {
		d.SeeLight(v)
		d.Keep()
		after := opened(d.kept.State.Bookmarks[0])
		rows, _ := after.Bookmarks()
		same(t, "its name", rows[0].Name, want)
		after.Return(0)
		same(t, "the page kept", after.Page().Light, d.Page().Light)
		same(t, want+" has notes", d.NotesLabel() != "", v == OneRay || v == ThrownBack)
	}
	d.SeeLight(ThrownBack)
	d.First()
	same(t, "a list has no list", d.Inner(), false)
	same(t, "a stone without an index", d.LightIn("opal"), false)
}

// FR-013: what is written on a page of light leads back to a ray in its stone; the page of
// the same stone cut has the same notebook.
func TestNotesOfLight(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Light)
	d.LightIn("ruby")
	n := d.Write()
	n.Down(ink.Point{X: 100, Y: 100}, surface.Plain)
	n.Moved(ink.Point{X: 300, Y: 300}, surface.Plain)
	n.Up()
	n.Saved(n.Saving()())
	d.Wrote()
	d.CutLight()
	same(t, "on its cut stone", d.NotesLabel(), "Notes 1")
	d.LightIn("quartz")
	same(t, "in the list", d.Notes()[0].Name+", "+d.Notes()[0].Sort, "Ruby, Light in a stone")
	d.OpenNotes(0)
	same(t, "the page it is about", d.TheLight().Title, "Light leaving a ruby")
}

// FR-003, FR-045: a credit too long for its line keeps the surnames; an extraordinary
// index is told as one.
func TestTheWordsOfARecord(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Light)
	for _, key := range []string{"alexandrite", "cubic-zirconia", "moissanite"} {
		d.SeeLight(ColourStones)
		d.PickLight(place(t, d, key))
	}
	same(t, "three long ones", d.Head().Credit, "Index: Walling and others; Wood and Nassau; Wang and others, from refractiveindex.info, CC0.")

	turned := *d.Optics
	turned.Records = slices.Clone(turned.Records)
	for i := range turned.Records {
		if turned.Records[i].Ray == optics.Ordinary {
			turned.Records[i].Ray = optics.Extraordinary
		}
	}
	d.Optics = &turned
	d.LightIn("quartz")
	same(t, "the other index", strings.HasPrefix(d.TheLight().Whose, "The index used is the extraordinary one, "), true)
}

// A page kept by another version is put right rather than refused.
func TestLightMended(t *testing.T) {
	t.Parallel()
	d := opened(Page{Subject: Light, Light: LightAt{View: 99, From: LightStones, Stone: "unobtainium", Angle: 400, Wave: optics.Sodium, Beside: [3]string{"gone", "ruby", "ruby"}}})
	d.Return(0)
	same(t, "what shows", d.Page().Light, LightAt{Stone: "diamond", Angle: 89, Wave: optics.Sodium, Beside: [3]string{"ruby"},
		Two: TwoAt{Stone: "calcite", From: TwoRays, Lean: 45, Thick: 10, Seen: 20, Turn: 30}})
}
