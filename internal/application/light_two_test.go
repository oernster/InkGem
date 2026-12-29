package application_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"

	. "inkgem/internal/application"
	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/photo"
)

// split is the two rays as they open, in calcite.
func split() desk {
	d := opened()
	d.Show(Light)
	d.SplitLight()
	return d
}

func alike(t *testing.T, what string, got, want []atlas.Row) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s: %v, not %v", what, got, want)
	}
}

// called is the name a page is kept by.
func called(d desk) string {
	rows, _ := opened(d.Page()).Bookmarks()
	return rows[0].Name
}

func inAtlas(d desk, id string) int {
	return slices.IndexFunc(d.Stones.Stones, func(s gems.Stone) bool { return s.ID == id })
}

func rowOf(t *testing.T, rows []TwoRow, label string) string {
	t.Helper()
	for _, r := range rows {
		if r.Label == label {
			return r.Ordinary + "; " + r.Extraordinary
		}
	}
	t.Fatalf("no figure called %q", label)
	return ""
}

// FR-091: the page opens on 10 mm of calcite with its axis at 45 degrees and says that its
// rule was checked with the figures Huygens published.
func TestTwoRays(t *testing.T) {
	t.Parallel()
	d := split()
	page := d.TheTwoRays()
	same(t, "the title", page.Title+", "+page.Stone, "One ray becomes two, Calcite")
	for label, want := range map[string]string{
		"Index on this way": "1.6583; 1.5652", "Index of the stone": "1.6583; 1.4861", "Angle of its waves": "0°; 0°",
		"Angle of its light": "0°; 6.23°", "Swings": "across the axis; in its plane",
	} {
		same(t, label, rowOf(t, page.Rows, label), want)
	}
	same(t, "on the drawing", page.Rays.Apart+", "+page.Rays.Extraordinary.Says[0], "1.09 mm apart, 6.23° aside,")
	alike(t, "Huygens", page.Checks, []atlas.Row{
		atlas.Plain("His ray in calcite, axis at 44° 40\u2032", "6° 40\u2032 aside"),
		atlas.Plain("This page's rule with his figures", "6° 40\u2032 aside")})
	same(t, "its credit", d.Head().Credit, "Indices: Ghosh, 1999, from refractiveindex.info, CC0. Method checked against C. Huygens, 1690.")
	same(t, "its figures are", d.Head().Kind, "Worked out")
}

// FR-091: along the axis and across it the two go one way; the page says why. Light on a
// slant bends both.
func TestTheWaysOfTheAxis(t *testing.T) {
	t.Parallel()
	d := split()
	d.MoveTwo(TwoLean, -farther)
	same(t, "along it", strings.HasPrefix(d.TheTwoRays().Words, "The light goes along the axis."), true)
	same(t, "apart", d.TheTwoRays().Rays.Apart, "0.000 mm apart")
	d.MoveTwo(TwoLean, farther)
	same(t, "across it", strings.HasPrefix(d.TheTwoRays().Words, "The light goes straight across the axis."), true)
	d.MoveTwo(TwoSlant, 4)
	page := d.TheTwoRays()
	same(t, "on a slant", page.Rays.Ordinary.Says[0], "keeps Snell's law,")
	same(t, "said of it", strings.HasPrefix(page.Words, "The ordinary ray bends as in glass."), true)
	same(t, "the ordinary's waves and light", strings.Split(rowOf(t, page.Rows, "Angle of its waves"), "; ")[0], strings.Split(rowOf(t, page.Rows, "Angle of its light"), "; ")[0])
}

// FR-091: each arrow stops at its ends; Reset puts all back but the stone.
func TestTheArrowsOfTheTwoRays(t *testing.T) {
	t.Parallel()
	d := split()
	for i, ends := range [][2]string{{"Calcite", "Zoisite"}, {"0°", "40°"}, {"0°", "90°"}, {"5 mm", "50 mm"}} {
		d.MoveTwo(i, -farther)
		least := d.TheTwoRays().Steppers[i]
		same(t, least.Label+", least", least.Value+atEnd(least), ends[0]+" and more")
		d.MoveTwo(i, farther)
		if i == TwoStone {
			last := d.TheTwoRays().Steppers[i]
			same(t, "the last stone", last.More, false)
			d.MoveTwo(i, -farther)
			d.MoveTwo(i, 1)
			continue
		}
		most := d.TheTwoRays().Steppers[i]
		same(t, most.Label+", most", most.Value+atEnd(most), ends[1]+" and less")
	}
	stone := d.Page().Light.Two.Stone
	d.ResetTwo()
	same(t, "put back", d.Page().Light.Two, TwoAt{Stone: stone, From: TwoRays, Lean: 45, Thick: 10, Seen: 20, Turn: 30})
	same(t, "another stone", stone != "calcite", true)
}

func atEnd(s CutStepper) string {
	switch {
	case s.Less && s.More:
		return ", both"
	case s.More:
		return " and more"
	}
	return " and less"
}

// FR-091: zircon's figures are the book's, with as many digits as it has.
func TestAStoneOfTheBook(t *testing.T) {
	t.Parallel()
	d := split()
	d.PickTwo(inAtlas(d, "zircon"))
	page := d.TheTwoRays()
	same(t, "its indices", rowOf(t, page.Rows, "Index of the stone"), "1.927; 1.980")
	same(t, "its credit", d.Head().Credit, "Indices: G. F. Herbert Smith, 1919, public domain. Method checked against C. Huygens, 1690.")
}

// FR-113: topaz lists its three indices; no ray of it is drawn and none is said to be.
func TestThreeIndices(t *testing.T) {
	t.Parallel()
	d := split()
	d.PickTwo(inAtlas(d, "topaz"))
	page := d.TheTwoRays()
	same(t, "rays", page.Rays, (*SplitRays)(nil))
	same(t, "in their place", strings.Join(page.Instead, " "), "Two optic axes: its rays are not drawn")
	alike(t, "the three", page.Three, []atlas.Row{atlas.Plain("Least", "1.606 to 1.629"), atlas.Plain("Middle", "1.609 to 1.631"), atlas.Plain("Greatest", "1.616 to 1.638")})
	same(t, "its character", strings.Contains(page.Words, "Biaxial (+)"), true)
	same(t, "no light to turn", page.Steppers[1].Less || page.Steppers[1].More, false)
	same(t, "its credit", d.Head().Credit, "Indices: Wikipedia, Topaz, CC BY-SA 4.0.")
	d.SeeLight(Polarisers)
	same(t, "it goes light and dark", d.ThePolarisers().Splits, true)
	d.SeeLight(SeenDouble)
	same(t, "not seen double: another is to be chosen", d.Page().Light.View, TwoStones)
	same(t, "those with one axis", len(d.TheTwoStones().Of), 19)
	d.PickTwo(inAtlas(d, "rutile"))
	same(t, "and the page asked for", called(d), "Seen double: Rutile")
}

// FR-111: the letter in calcite as the photograph shows it, zircon's back edges and the
// stones with the furthest apart first.
func TestSeenDouble(t *testing.T) {
	t.Parallel()
	d := split()
	d.SeeLight(SeenDouble)
	page := d.TheDoubled()
	same(t, "the letter", page.Says, "20 mm of calcite: 2.18 mm apart")
	same(t, "the picture", page.Photo, Likeness{Key: "photos/calcite-double", Photographed: true})
	same(t, "zircon", page.Told[1], "The back edges of a round zircon 6 mm across, 0.10 mm apart at the point. A diamond shows each edge once.")
	same(t, "edges twice", len(page.Table.Images[0]), len(page.Table.Images[1]))
	same(t, "the first", page.Ranked[0], ApartRow{Name: "Calcite", Apart: "1.09 mm", Share: 1, On: true})
	same(t, "in order", slices.IsSortedFunc(page.Ranked, func(a, b ApartRow) int { return int(farther * (b.Share - a.Share)) }), true)
	d.MoveTwo(TwoSeen, 2)
	same(t, "thicker", d.TheDoubled().Says, "30 mm of calcite: 3.28 mm apart")
	same(t, "credited", strings.HasPrefix(d.Head().Credit, "Photograph: Twyla Baker, CC0."), true)

	d.Photos = photo.Album{}
	same(t, "without its photograph", d.TheDoubled().Photo.Photographed, false)
}

// FR-112: four times light and four times dark in a turn for a stone that splits light;
// one of a single index stays dark.
func TestPolarisers(t *testing.T) {
	t.Parallel()
	d := split()
	d.SeeLight(Polarisers)
	page := d.ThePolarisers()
	same(t, "at 30 degrees", value(t, page.Rows, "Light that comes through"), "75%")
	light := 0
	for _, s := range page.Ring {
		if s.Bright {
			light++
		}
	}
	same(t, "light in a turn", light, 4)
	same(t, "said", value(t, page.Rows, "Light and dark in one turn"), "4 and 4")
	d.MoveTwo(TwoTurn, -4)
	same(t, "it goes round", d.ThePolarisers().Stepper.Value, "350°")
	d.SeePlain(true)
	page = d.ThePolarisers()
	same(t, "of one index", value(t, page.Rows, "Light that comes through")+" "+page.Rows[1].Value, "0% dark throughout")
	same(t, "the most of it", slices.Max(page.Curve), 0.0)
	same(t, "credited", strings.HasPrefix(d.Head().Credit, "Statement: G. F. Herbert Smith"), true)
}

// The list goes back to the page it was asked for from; a stone of the page of one ray is
// taken along, as its mineral where it is a kind of one.
func TestTheStonesOfTwoRays(t *testing.T) {
	t.Parallel()
	d := split()
	d.SeeLight(Polarisers)
	d.First()
	list := d.TheTwoStones()
	same(t, "the first of the list", list.Of[0].Name+", "+list.Of[1].Name, "Calcite, Rutile")
	same(t, "more than those of one axis", len(list.Of) > 19, true)
	same(t, "its credit", strings.HasPrefix(d.Head().Credit, "Indices: refractiveindex.info"), true)
	same(t, "its figures are", d.Head().Kind, "Quoted")
	d.PickTwo(inAtlas(d, "quartz"))
	same(t, "back at", called(d), "Between two polarisers: Quartz")

	d.LightIn("ruby")
	d.SplitLight()
	same(t, "of ruby", called(d), "Two rays: Corundum")
	d.LightIn("diamond")
	d.SplitLight()
	same(t, "diamond splits none", called(d), "Two rays: Corundum")
	told := fmt.Sprint(d.Figures())
	same(t, "behind the figures", strings.Contains(told, "Christiaan Huygens measured"), true)
	for _, s := range d.Optics.Doubles {
		same(t, s.Key+" is told of", strings.Contains(told, d.Stones.Stone(s.Key).Name+": "), true)
	}
}

// FR-006, FR-014, FR-016: the pages are kept, found by their names and have a notebook.
func TestTwoRaysKeptAndFound(t *testing.T) {
	t.Parallel()
	d := split()
	n := d.Write()
	n.Down(ink.Point{X: 100, Y: 100}, surface.Plain)
	n.Moved(ink.Point{X: 300, Y: 300}, surface.Plain)
	n.Up()
	n.Saved(n.Saving()())
	d.Wrote()
	d.SeeLight(Polarisers)
	same(t, "the same notes", d.NotesLabel(), "Notes 1")
	d.SeeLight(TwoStones)
	same(t, "none on the list", d.NotesLabel(), "")
	same(t, "in the list of notes", d.Notes()[0].Name+", "+d.Notes()[0].Sort, "Calcite, Two rays")
	d.OpenNotes(0)
	same(t, "the page it is about", called(d), "Two rays: Calcite")
	for typed, want := range map[string]string{"one ray becomes": "Two rays: Calcite", "seen double": "Seen double: Calcite", "between two pol": "Between two polarisers: Calcite"} {
		d.Look(d.Find(typed).Rows[0].At)
		same(t, "found by "+typed, called(d), want)
	}
	d.Keep()
	kept := d.kept.State.Bookmarks[0]
	kept.Light.Two.From, kept.Light.Two.Stone, kept.Light.View = SeenDouble, "topaz", SeenDouble
	after := opened(kept)
	after.Return(0)
	same(t, "topaz cannot be seen double", called(after), "Two rays: Topaz")
}
