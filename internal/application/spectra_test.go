package application_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/hues"

	. "inkgem/internal/application"
	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/spectra"
)

// spectrum is the desk on this subject.
func spectrum() desk {
	d := opened()
	d.Show(Spectra)
	return d
}

func (d desk) stone(id string) int {
	return slices.IndexFunc(d.Stones.Stones, func(s gems.Stone) bool { return s.ID == id })
}

// bandsOf opens a stone's row, the one with the most bands.
func (d desk) bandsOf(id string) RowPage {
	key := d.Spectra.RowsOf(id)[0].Key()
	d.SeeSpectra(AllBands)
	d.OpenRow(slices.IndexFunc(d.Spectra.Rows, func(r spectra.Row) bool { return r.Key() == key }))
	return d.TheRow()
}

func labelled(s RowStrip) string {
	var of []string
	for _, l := range s.Labels {
		of = append(of, l.Words+" "+l.Under)
	}
	return strings.Join(of, "; ")
}

// at is what a strip shows at a wavelength: what lies on top there.
func at(s Strip, nm int) PartKind {
	kind, along := Coloured, (float64(nm)-spectra.Violet)/(spectra.Red-spectra.Violet)
	for _, p := range s {
		if along >= p.From && along <= p.To {
			kind = p.Kind
		}
	}
	return kind
}

// FR-080: the page that the subject opens on counts what is held and shows a stone's light.
func TestTheSpectraOpen(t *testing.T) {
	t.Parallel()
	d := spectrum()
	page := d.TheSpectra()
	var ways []string
	for _, w := range page.Ways {
		ways = append(ways, w.Title+": "+w.Count)
	}
	same(t, "the ways in", strings.Join(ways, "; "), "Colours taken away: 68 stones and minerals; Why this colour: 84 stones and minerals; Laser light: 22 minerals; Light sent back: 59 minerals")
	same(t, "ruby's band", at(page.Left, 590), Taken)
	same(t, "white light has none", at(page.White, 590), Coloured)
	same(t, "the tile's", at(d.TheFront().Spectra.Left, 590), Taken)
	same(t, "the second card", len(page.Coloured), 5)
	same(t, "the last card", page.SentBack[0].Name, "malachite")
	same(t, "its kind of figure", d.Head().Kind, "Measured")
	d.First()
	same(t, "nothing leads away", d.Page().Spectra.View, AllSpectra)
	same(t, "it has no notes", d.NotesLabel(), "")
	same(t, "nor an article", d.Article(), "")
}

// FR-080: ruby's bands stand at 680 and at 600 to 570 and emerald's at 640 and 620, faint
// ones; both are chromium's and the conditions of the paper stand on the page.
func TestTheBandsOfRubyAndEmerald(t *testing.T) {
	t.Parallel()
	d := spectrum()
	page := d.bandsOf("ruby")
	holds(t, labelled(page.RowStrip), "600 to 570 chromium", "680 chromium")
	holds(t, labelled(page.Other), "620 faint", "640 faint")
	same(t, "the one under it", page.Other.Name, "Emerald")
	same(t, "both", page.Shared, "both chromium")
	holds(t, page.Seen, "Seen by eye through a grain", "thickness of the stone")
	holds(t, page.Missing, "Laser light: not known.")
	same(t, "emerald's band", at(page.Other.Strip, 640), Faintly)
	same(t, "ruby's", at(page.Strip, 680), Taken)
	same(t, "a sentence is held", page.Why, true)
	page = d.bandsOf("emerald")
	holds(t, labelled(page.RowStrip), "620 chromium, faint", "640 chromium, faint")
	same(t, "the one under emerald", page.Other.Name, "Ruby")
	holds(t, page.Says, "Lined: a faint band.")
}

// FR-080, FR-100: alexandrite keeps 600 to 570; of its violet end the paper has a misprint, so
// that is not known. A stone with no band says so.
func TestABandThatIsNotKnown(t *testing.T) {
	t.Parallel()
	d := spectrum()
	page := d.bandsOf("alexandrite")
	holds(t, labelled(page.RowStrip), "not known", "600 to 570")
	same(t, "its band", at(page.Strip, 590), Taken)
	same(t, "its violet end", at(page.Strip, spectra.Violet), NotTold)
	same(t, "no chromium is said", strings.Contains(labelled(page.RowStrip), "chromium"), false)
	none := slices.IndexFunc(d.Spectra.Rows, func(r spectra.Row) bool { return len(r.Bands) == 0 })
	d.SeeSpectra(AllBands)
	d.OpenRow(none)
	same(t, "one with no band", d.TheRow().Listed, "No dark band is named.")
}

// FR-080: chromium is named for the bands of ruby and emerald alone.
func TestChromiumIsSaidOfTwo(t *testing.T) {
	t.Parallel()
	for _, r := range spectrum().Spectra.Rows {
		same(t, r.Key(), r.Element == "chromium", r.Stone == "ruby" || r.Stone == "emerald")
	}
}

// FR-080: the list has each stone with a band once by its name, each row there is by the
// colour of the stone and each with a band by the first of them.
func TestTheListOfBands(t *testing.T) {
	t.Parallel()
	d := spectrum()
	d.SeeSpectra(AllBands)
	names := func() (all []string) {
		for _, r := range d.TheBands().Rows {
			all = append(all, r.Name)
		}
		return all
	}
	byName := names()
	same(t, "by name", slices.IsSorted(byName) && len(slices.Compact(slices.Clone(byName))) == len(byName), true)
	d.SortBands(ByItsColour)
	page := d.TheBands()
	same(t, "every row", len(page.Rows), 97)
	same(t, "the first is of a red stone", page.Rows[0].Under, "red, pink or orange")
	holds(t, fmt.Sprint(page.Rows), "no dark band named")
	d.SortBands(ByFirstBand)
	last := spectra.Red
	for _, r := range d.TheBands().Rows {
		first := d.Spectra.Rows[r.At].Bands[0].From
		if first > last {
			t.Errorf("%s has its first band at %d after %d", r.Name, first, last)
		}
		last = first
	}
	d.bandsOf("ruby")
	d.SortBands(ByFirstBand)
	page = d.TheBands()
	same(t, "the one last looked at", page.Rows[page.Chosen].Name, "Ruby")
}

// FR-080: another stone is chosen to stand under the one showing, never itself.
func TestAnotherStoneBeneath(t *testing.T) {
	t.Parallel()
	d := spectrum()
	d.bandsOf("ruby")
	d.SeeSpectra(RowBeside)
	page := d.TheBands()
	same(t, "one is being picked", page.Picking, true)
	same(t, "from every row", len(page.Rows), 97)
	same(t, "emerald is there now", page.Rows[page.Chosen].Name, "Emerald")
	key := d.Spectra.RowsOf("zircon")[0].Key()
	d.OpenRow(slices.IndexFunc(d.Spectra.Rows, func(r spectra.Row) bool { return r.Key() == key }))
	same(t, "it stands under", d.TheRow().Other.Name, "Zircon")
	same(t, "the first stays", d.TheRow().Name, "Ruby")
	same(t, "nothing is shared", d.TheRow().Shared, "")
	same(t, "zircon has another under it", d.bandsOf("zircon").Other.Name, "Emerald")
	d.SeeSpectra(RowBeside)
	d.First()
	same(t, "back to the list", d.Page().Spectra.View, AllBands)
}

// FR-098: ruby, emerald, blue sapphire and alexandrite each have their sentence; an element is
// said only where the article names it.
func TestWhyAStoneHasItsColour(t *testing.T) {
	t.Parallel()
	d := spectrum()
	for id, says := range map[string]string{"ruby": "chromium", "emerald": "chromium", "sapphire-blue": "titanium", "alexandrite": "chromium"} {
		d.OpenWhy(d.stone(id))
		page := d.TheWhy()
		holds(t, strings.ToLower(page.First+strings.Join(page.Sentences, " ")), says)
		same(t, id+"'s kind of figure", d.Head().Kind, "Quoted")
	}
	d.OpenWhy(d.stone("alexandrite"))
	same(t, "it changes", d.Head().Title, "Alexandrite: why it changes")
	page := d.TheWhy()
	holds(t, page.Named, "Chromium is named for ", " other gemstones too")
	same(t, "the others", len(page.Others), 6)
	holds(t, fmt.Sprint(page.Labels), "600 to 570: gone")
	d.OpenWhy(d.stone("larimar"))
	page = d.TheWhy()
	same(t, "no bands are held", page.Bands, false)
	holds(t, page.Missing, "Colours taken away: not known.")
	same(t, "a title", d.Head().Title, "Larimar: why this colour")
	for _, w := range d.Spectra.Why { // each has its words and no empty line of an element
		d.OpenWhy(d.stone(w.Stone))
		page := d.TheWhy()
		same(t, w.Stone, page.First != "" && (page.Named != "") == (len(page.Others) > 0), true)
	}
}

// FR-098: the stones an element is named for, chromium's where none was looked at.
func TestTheStonesOfAnElement(t *testing.T) {
	t.Parallel()
	d := spectrum()
	d.SeeSpectra(ByElement)
	page := d.TheElement()
	holds(t, page.Says, "Chromium is named for ")
	same(t, "its button", page.Elements[slices.IndexFunc(page.Elements, func(e StoneChoice) bool { return e.On })].Name, "Chromium")
	iron := slices.IndexFunc(d.Spectra.Elements, func(e spectra.Element) bool { return e.Name == "iron" })
	d.ElementAt(iron)
	holds(t, d.TheElement().Says, "Iron is named for ")
	d.OpenWhy(d.stone("ruby"))
	d.ElementOf()
	same(t, "ruby's", d.Page().Spectra.Element, "chromium")
	d.OpenWhy(d.stone("larimar"))
	want := "chromium"
	if of := d.Spectra.ElementsOf("larimar"); len(of) > 0 {
		want = of[0].Name
	}
	d.ElementOf()
	same(t, "larimar's or the last", d.Page().Spectra.Element, want)
	for _, w := range d.Spectra.Why {
		if len(d.Spectra.ElementsOf(w.Stone)) == 0 {
			d.OpenWhy(d.stone(w.Stone))
			d.ElementOf()
			same(t, "one with no element leaves the last", d.Page().Spectra.Element, want)
			break
		}
	}
	d.First()
	same(t, "back to the list", d.Page().Spectra.View, WhyStones)
}

// FR-095: the strongest peak of quartz stands at 464.4 on the page of its record, which says
// what laser, at what temperature and where.
func TestTheRamanSpectrumOfQuartz(t *testing.T) {
	t.Parallel()
	d := spectrum()
	d.OpenRaman(d.stone("quartz"))
	page := d.TheRaman()
	same(t, "the record", d.Page().Spectra.Record, "ROD 3500272")
	same(t, "the strongest peak", page.Chart.Tops[0].Words, "464.4")
	holds(t, d.Head().Credit, "Raman Open Database, record 3500272, public domain")
	holds(t, fmt.Sprint(page.Rows), "Laser", " nm", "Temperature", "Measured at")
	same(t, "it has others", page.Others, true)
	first := d.Page().Spectra.Record
	d.AnotherRecord()
	same(t, "another", d.Page().Spectra.Record != first, true)
	for range len(d.Spectra.RecordsOf("quartz")) - 1 {
		d.AnotherRecord()
	}
	same(t, "round to the first", d.Page().Spectra.Record, first)
	d.SeePeaks()
	page = d.TheRaman()
	same(t, "its peaks are listed", page.Listed && page.Peaks[0].Value == "the strongest", true)
	_, words := figuresOf(d)
	holds(t, words, "The spectrum is of ", "Kumar, A.")
}

// figuresOf are the words of About these figures.
func figuresOf(d desk) (n int, words string) {
	for _, b := range d.Figures().Body {
		words += b.Text + "\n"
	}
	return len(d.Figures().Body), words
}

// FR-095: diamond's page says that its record is of a mixture holding 5% diamond.
func TestTheMixtureWithDiamond(t *testing.T) {
	t.Parallel()
	d := spectrum()
	d.OpenRaman(d.stone("diamond"))
	holds(t, d.TheRaman().Mixed, "The sample is a mixture:", "5")
	d.OpenRaman(d.stone("quartz"))
	same(t, "quartz's does not", d.TheRaman().Mixed, "")
}

// FR-095: a record says no more than it states; only the strongest of many peaks are listed and
// a stone named for its group says which mineral was measured.
func TestWhatARamanRecordStates(t *testing.T) {
	t.Parallel()
	d := spectrum()
	var most, unstated, others bool
	for i := range d.Spectra.Records {
		r := &d.Spectra.Records[i]
		d.OpenRaman(d.stone(r.Stone))
		for d.Page().Spectra.Record != r.Key {
			d.AnotherRecord()
		}
		d.SeePeaks()
		page := d.TheRaman()
		d.SeePeaks()
		if len(r.Peaks) > len(page.Peaks) {
			holds(t, page.Missing, fmt.Sprintf("The 8 strongest of %d peaks.", len(r.Peaks)))
			most = true
		}
		same(t, r.Key+": its laser", page.Rows[0].Value == gems.NotKnown, r.Laser == "")
		unstated = unstated || r.Laser == ""
		others = others || strings.Contains(page.Rows[4].Value, ": ")
		same(t, r.Key+": its first mark", page.Chart.Tops[0].Across > 0 && page.Chart.Tops[0].Across < 1, true)
	}
	same(t, "each of these was met", most && unstated && others, true)
}

// FR-096: the light malachite sends back is highest in the green; its page has the word
// Measured, the sample and the instrument.
func TestTheLightMalachiteSendsBack(t *testing.T) {
	t.Parallel()
	d := spectrum()
	d.OpenReflected(d.stone("malachite"))
	same(t, "the word", d.Head().Kind, "Measured")
	page := d.TheReflected()
	holds(t, page.Says, "The top of malachite's curve lies in the green.")
	same(t, "the hue of its top", page.Chart.Hue, hues.Green)
	r := d.Spectra.ReflectedBy("malachite")
	same(t, "the sample and the instrument", page.Rows[0].Value == r.Sample && page.Rows[1].Value == r.Device, true)
	same(t, "two to hold it against", page.Others[0].Name+", "+page.Others[1].Name, "Azurite, Rhodochrosite")
	d.SeePastRed(true)
	page = d.TheReflected()
	holds(t, page.Says, "The eye cannot see this light.")
	same(t, "no colour is drawn there", len(page.Chart.Fills), 0)
	same(t, "how many", len(d.Spectra.Reflected), 59)
}
