package application_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/hues"

	. "inkgem/internal/application"
	"inkgem/internal/domain/photo"
)

// turned opens the colours of a stone.
func (d desk) turned(id string) ColoursPage {
	d.OpenTurned(d.stone(id))
	return d.TheColours()
}

// inWords are swatches as their words.
func inWords(of []Swatch) string {
	var words []string
	for _, s := range of {
		words = append(words, s.Words)
	}
	return strings.Join(words, " | ")
}

func inFigures(rows []atlas.Row) string {
	var words []string
	for _, r := range rows {
		words = append(words, strings.TrimSpace(r.Label+" "+r.Note)+": "+r.Value)
	}
	return strings.Join(words, "; ")
}

// FR-092: iolite has a colour along each direction, in its article's words, with the photograph
// of two of them.
func TestTheColoursAlongEachDirection(t *testing.T) {
	t.Parallel()
	d := spectrum()
	page := d.turned("iolite")
	var along []string
	for _, a := range page.Along {
		along = append(along, fmt.Sprintf("%s %d %s", a.Axis, a.Way, a.Words))
	}
	same(t, "along each", strings.Join(along, "; "), "X 0 pale yellow, green; Y 1 violet, blue-violet; Z 2 pale blue")
	same(t, "sketched", page.Block, true)
	same(t, "its photograph", page.Key, LightPictures+IolitePicture)
	same(t, "its figures", inFigures(page.Rows), "How strong Wikipedia's list: very strong; In the list of blue stones cordierite: pale yellow, violet, pale blue; Seen by Herbert Smith 1919: smoky-blue and yellowish white; Crystal: orthorhombic")
	holds(t, strings.Join(page.Said, " "), "polarising filter", "strong pleochroism", "trichroic")
	holds(t, d.Head().Credit, "Mauswiesel, Public domain", "Smith: Gem-Stones, 1919")
	same(t, "it splits light", page.Splits, true)
	same(t, "nothing says why it is blue", page.Why, false)
	d.Photos = photo.Album{}
	same(t, "without that photograph it has its own", d.TheColours().Key == LightPictures+IolitePicture, false)
	holds(t, inFigures(d.turned("alexandrite").Rows), "In the list of green, red and pink stones: dark red, orange, green")
	holds(t, strings.Join(d.turned("benitoite").Said, " "), "ordinary ray, O")
	same(t, "two directions are no three", strings.Contains(strings.Join(d.turned("kunzite").Said, " "), "trichroic"), false)
}

// FR-092: which direction each of tanzanite's colours belongs to is said not to be known; the
// directions shown are its mineral's.
func TestColoursOfNoKnownDirection(t *testing.T) {
	t.Parallel()
	d := spectrum()
	page := d.turned("tanzanite")
	same(t, "its colours", inWords(page.Shown), "blue | violet | burgundy")
	holds(t, page.NotKnown, "not known")
	holds(t, page.First, "blue, violet and burgundy")
	holds(t, page.Heated, "After heating, tanzanite becomes dichroic.")
	same(t, "its mineral's", page.Title, "Its mineral, zoisite, direction by direction")
	same(t, "three of them", len(page.Along), 3)
	same(t, "the first", page.Along[0].Axis+" "+page.Along[0].Words, "X pale pink to red-violet")
	same(t, "no sketch", page.Block, false)
	holds(t, inFigures(page.Rows), "In the list of blue stones zoisite: blue, red-purple, yellow-green")
	for id, want := range map[string]struct{ first, of, not string }{
		"danburite": {"Its article does not say how its colour changes; the list does.", "Yellow stones, in Wikipedia's list", "Which"},
		"thulite":   {"Its article: \u201cPresent, dichroism or trichroism depending on colour\u201d.", "Seen by Herbert Smith, 1919", "Which"},
		"morganite": {"Morganite is pleochroic;", "Red and pink stones, in Wikipedia's list", ""},
		"sinhalite": {"Its article: \u201cTrichroism: green, light brown, dark brown\u201d.", "", "Which"},
	} {
		page := d.turned(id)
		holds(t, page.First, want.first)
		same(t, id+": of", page.ShownOf, want.of)
		same(t, id+": not known", page.NotKnown != "", want.not != "")
	}
	same(t, "what he saw is told once", strings.Contains(inFigures(d.turned("thulite").Rows), "Smith"), false)
	same(t, "its article's word where the list has none", d.turned("epidote").Rows[0].Note, "its article")
	same(t, "a stone nobody calls strong or weak", d.turned("azurite").Rows[0].Label, "Crystal")
	zircon := d.turned("zircon")
	same(t, "the rest of the list", len(zircon.Others), 4)
	same(t, "the first of it", zircon.Others[0].Name+", "+zircon.Others[0].Note+": "+inWords(zircon.Others[0].Colours), "Green, low: greenish brown | green")
}

// FR-092: the list goes by name or by how strong the change is; the stones that show none are
// told apart from those of which nothing is known.
func TestTheListOfThoseThatChange(t *testing.T) {
	t.Parallel()
	d := spectrum()
	d.SeeSpectra(TurnedStones)
	page := d.TheTurned()
	same(t, "says", page.Says, "Turn one of these stones and its colour changes. Colours are named for 48 gemstones; 38 show none.")
	same(t, "in all", len(page.Rows), 48)
	same(t, "the first", page.Rows[0].Name+": "+inWords(page.Rows[0].Colours), "Alexandrite: dark red-purple | orange | green")
	same(t, "nothing under a name", page.Rows[0].Note, "")
	for _, row := range page.Rows {
		for _, c := range row.Colours {
			if len(c.Tints) == 0 {
				t.Errorf("%s has nothing to draw for %q", row.Name, c.Words)
			}
		}
		for _, a := range d.turned(d.Stones.Stones[row.At].ID).Along {
			if len(a.Tints) == 0 {
				t.Errorf("%s has nothing to draw for %q", row.Name, a.Words)
			}
		}
	}
	d.SortTurned(StrongestFirst)
	page = d.TheTurned()
	same(t, "the strongest", page.Rows[0].Name+", "+page.Rows[0].Note, "Iolite, very strong")
	same(t, "the last is not known", page.Rows[len(page.Rows)-1].Note, "not known")
	d.OpenTurned(d.stone("iolite"))
	d.Move(1)
	same(t, "the arrows go by it", d.Head().Title, "Alexandrite: its colours")
	d.First()
	same(t, "the list has the last looked at", d.TheTurned().Chosen, 1)
	d.SortTurned(NoChange)
	holds(t, d.Head().Credit, "Each photograph is credited")
	none := d.TheUnturned()
	same(t, "none", len(none.Of), 38)
	for name, is := range map[string]bool{"Diamond": true, "Sodalite": true, "Agate": true, "Rose quartz": false, "Danburite": false, "Labradorite": false} {
		same(t, name, slices.ContainsFunc(none.Of, func(o GemstoneTile) bool { return o.Name == name }), is)
	}
}

// FR-092: from its colours a stone leads to its two rays, else to those of its mineral.
func TestFromColoursToTheTwoRays(t *testing.T) {
	t.Parallel()
	d := spectrum()
	d.TwoRaysOf(d.stone("emerald"))
	same(t, "the subject", d.Page().Subject, Light)
	same(t, "its mineral's", d.TheTwoRays().Stone, "Beryl")
	same(t, "a stone with no page of them", d.turned("cassiterite").Splits, false)
	d.TwoRaysOf(d.stone("cassiterite"))
	same(t, "leaves the last", d.TheTwoRays().Stone, "Beryl")
}

// NFR-COLOUR-001: a colour is drawn in the pure hues nearest to its words, pale or dark as they
// say.
func TestASwatchIsItsWords(t *testing.T) {
	t.Parallel()
	d := spectrum()
	tints := func(of Swatch) string { return fmt.Sprintf("%+v", of.Tints) }
	along := d.turned("iolite").Along
	same(t, "pale yellow, green", tints(along[0].Swatch), fmt.Sprintf("%+v", []Tint{{Hue: hues.Yellow, Pale: true}, {Hue: hues.Green}}))
	same(t, "one hue said twice", len(along[1].Tints), 2)
	same(t, "burgundy", tints(d.turned("tanzanite").Shown[2]), fmt.Sprintf("%+v", []Tint{{Hue: hues.Red, Dark: true}}))
	zircon := d.turned("zircon").Shown
	same(t, "clear", tints(zircon[1]), fmt.Sprintf("%+v", []Tint{{White: true}}))
	same(t, "gray", tints(zircon[2]), fmt.Sprintf("%+v", []Tint{{Grey: true}}))
}

// FR-004, FR-008: what is behind a page has every sentence of it; a bookmark on a stone or an
// order no longer held leads to the list.
func TestWhatIsBehindTheColours(t *testing.T) {
	t.Parallel()
	d := spectrum()
	d.turned("tanzanite")
	_, words := figuresOf(d)
	holds(t, words, "Tanzanite forms as a brownish crystal", "has zoisite among the blue stones as strong", "The colours a stone shows as it is turned")
	d.turned("ruby")
	_, words = figuresOf(d)
	holds(t, words, "G. F. Herbert Smith saw red and purplish-red (Gem-Stones, 1919).")
	d = opened(Page{Subject: Spectra, Spectra: SpectraAt{View: OneTurned, Turned: "unobtainium", Turns: 99}})
	d.Return(0)
	same(t, "the list", d.Page().Spectra, SpectraAt{View: TurnedStones})
}
