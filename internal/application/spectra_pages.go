package application

import (
	"slices"
	"strings"

	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/spectra"
)

// SpectraPage is the page the subject opens on: the light of the Sun over what a stone leaves
// of it, then the ways in.
type SpectraPage struct {
	Likeness
	Says                string
	White, Left         Strip
	WhiteSays, LeftSays string
	Ways                [4]SpectraWay
	Bands               []BandsRow // on the first way's card
	Coloured            []Likeness // on the second's
	Shifted             RamanChart // on the third's
	ShiftedOf           string
	SentBack            []ReflectedChart // on the last's
}

// SpectraWay is a way into the subject, with how many stones it has and what it shows.
type SpectraWay struct{ Title, Count, Says string }

// The stones on the opening page's cards, some of which one of the layouts leaves out.
var (
	cardBands    = []string{"emerald", "alexandrite", "almandine", "zircon", "spinel"}
	cardColoured = []string{"emerald", "amethyst", "alexandrite", "sapphire-blue", "lapis-lazuli"}
	cardSentBack = []string{"malachite", "rhodochrosite"}
)

const cardShifted = "ROD 3500278" // the record on the third's

// TheSpectra is that page.
func (d *Desk) TheSpectra() SpectraPage {
	ruby := d.Stones.Stone(underItself)
	stones := func(n int) string { return howMany(n, "stone or mineral", "stones and minerals") }
	minerals := func(n int) string { return howMany(n, "mineral", "minerals") }
	var rows []string
	for _, r := range d.everyRow() {
		rows = append(rows, r.Stone)
	}
	page := SpectraPage{
		Likeness: d.spectrumShown(ruby), Says: d.Spectra.Told[spectra.Unabsorbed].Text(),
		White: white(), WhiteSays: "White light holds every colour",
		Left: stripOf(d.Spectra.RowsOf(underItself)[0]), LeftSays: "What ruby lets through; it keeps the black parts",
		Ways: [4]SpectraWay{
			{"Colours taken away", stones(len(slices.Compact(rows))), "The dark bands a jeweller's spectroscope shows."},
			{"Why this colour", stones(len(d.Spectra.Why)), "Chromium, iron, radiation or structure."},
			{"Laser light", minerals(len(d.ramanStones())), "Each mineral shifts a laser's light its own way."},
			{"Light sent back", minerals(len(d.Spectra.Reflected)), "How much of each colour the mineral returns."},
		},
	}
	for _, key := range cardBands {
		page.Bands = append(page.Bands, BandsRow{Name: d.Stones.Stone(key).Name, Strip: stripOf(d.Spectra.RowsOf(key)[0])})
	}
	for _, key := range cardColoured {
		page.Coloured = append(page.Coloured, d.spectrumShown(d.Stones.Stone(key)))
	}
	r := d.Spectra.Record(cardShifted)
	page.Shifted, page.ShiftedOf = ramanChart(r), gems.Within(d.Stones.Stone(r.Stone).Name)
	for _, key := range cardSentBack {
		c := d.reflectedChart(d.Spectra.ReflectedBy(key), false, 1)
		c.Name = gems.Within(c.Name)
		page.SentBack = append(page.SentBack, c)
	}
	return page
}

// HeldPage is the stones something is held of: Chosen is the one last looked at. Elements are
// the buttons over those an element is named for, none on another page.
type HeldPage struct {
	Says     string
	Elements []StoneChoice
	Of       []GemstoneTile
	Chosen   int
}

func (d *Desk) held(says string, keys []string, last string) HeldPage {
	page := HeldPage{Says: says, Chosen: max(0, slices.Index(keys, last))}
	for _, key := range keys {
		s := d.Stones.Stone(key)
		page.Of = append(page.Of, GemstoneTile{Likeness: d.spectrumShown(s), Name: s.Name, At: d.numbered(s)})
	}
	return page
}

// TheWhyStones are those with a sentence on their colour (FR-098).
func (d *Desk) TheWhyStones() HeldPage {
	return d.held("What gives each its colour, in the words of its article.", d.colouredStones(), d.page.Spectra.Stone)
}

// TheRamanMinerals are those with a Raman spectrum (FR-095).
func (d *Desk) TheRamanMinerals() HeldPage {
	last := ""
	if r := d.Spectra.Record(d.page.Spectra.Record); r != nil {
		last = r.Stone
	}
	return d.held("How each shifts a laser's light.", d.ramanStones(), last)
}

// TheReflectedMinerals are those whose light sent back was measured (FR-096).
func (d *Desk) TheReflectedMinerals() HeldPage {
	return d.held("How much of each colour each sends back.", d.reflectingStones(), d.page.Spectra.Sample)
}

// TheElement is the stones that an element is named for.
func (d *Desk) TheElement() HeldPage {
	e := d.element(d.page.Spectra.Element)
	if e == nil {
		e = d.element(firstElement)
	}
	page := d.held(sentence(e.Name)+" is named for "+howMany(len(e.Stones), "stone or mineral", "stones and minerals")+".", d.byName(slices.Clone(e.Stones)), d.page.Spectra.Stone)
	for _, o := range d.Spectra.Elements {
		page.Elements = append(page.Elements, StoneChoice{sentence(o.Name), o.Name == e.Name})
	}
	return page
}

// WhyPage is what gives one stone its colour (FR-098). First is the line over the rest; Strip
// is empty where the paper has nothing of the stone.
type WhyPage struct {
	Likeness
	Credit    string
	First     string
	Sentences []string
	Scale     LightScale
	RowStrip
	Named   string // what an element is named for, with Others
	Others  []GemstoneTile
	Missing string
	Bands   bool
	At      int  // the stone's place among the atlas's
	Turned  bool // its colours as it is turned are held
}

// howGone is said of the light in a band by whether that is faint.
var howGone = map[bool]string{false: "gone", true: "faint"}

// otherStones is how many stones of the same element have a button.
const otherStones = 6

// TheWhy is that page.
func (d *Desk) TheWhy() WhyPage {
	s := d.colouredStone()
	of := sentencesOf(d.Spectra.WhyOf(s.ID))
	page := WhyPage{Likeness: d.spectrumShown(s), Scale: lightScale(), Missing: d.notHeld(s.ID), At: d.numbered(s), Turned: d.Spectra.TurnedOf(s.ID) != nil}
	page.Credit = pictureCredit(s, page.Likeness)
	if told, ok := d.Spectra.Told[spectra.Headline+s.ID]; ok {
		page.First, page.Sentences = told.Text(), of
	} else {
		page.First, page.Sentences = of[0], of[1:]
	}
	if rows := d.Spectra.RowsOf(s.ID); len(rows) > 0 {
		page.RowStrip, page.Bands = d.rowStrip(rows[0]), true
		for i := range page.Labels {
			if l := &page.Labels[i]; i > 0 {
				l.Words, l.Under = l.Words+": "+howGone[strings.HasSuffix(l.Under, "faint")], ""
			}
		}
	}
	elements := d.Spectra.ElementsOf(s.ID)
	if len(elements) == 0 {
		return page
	}
	n := 0
	for _, key := range elements[0].Stones {
		o := d.Stones.Stone(key)
		if key == s.ID || !o.Gem {
			continue
		}
		if n++; n <= otherStones {
			page.Others = append(page.Others, d.gemstoneTile(o))
		}
	}
	if n > 0 {
		page.Named = sentence(elements[0].Name) + " is named for " + howMany(n, "other gemstone", "other gemstones") + " too"
	}
	return page
}

func sentencesOf(w *spectra.Why) (of []string) {
	for _, p := range w.Passages {
		of = append(of, p.Sentences...)
	}
	return of
}

// behindSpectra is what About these figures says of the subject (FR-004).
var behindSpectra = []string{
	"The bands are those E. T. Wherry saw by eye in 1915 through a grain of each stone, under a microscope with a spectroscope eyepiece (The Microspectroscope in Mineralogy, Smithsonian Miscellaneous Collections 65, no. 5). He wrote that the ends of the light let through move with the thickness of the stone. A band he gives the middle of alone is drawn narrow. Alexandrite's violet end is a misprint in the paper, so it is not known.",
	"Where one colour ends and the next begins is as D. Malacara gives it, by way of Wikipedia's article Spectral color. The panel shows a colour as one pure hue: where a band stands is exact, the shade beside it is not.",
	"What gives a stone its colour is told in whole sentences of its Wikipedia article. An element is named only where they name it; the bands of a stone are told to be an element's for ruby and emerald alone.",
	"The Raman spectra are records of the Raman Open Database (public domain) and files on Zenodo (CC BY 4.0). The light counted depends on the instrument, so it has no figures; the least of a record stands at the foot of its chart. A peak is a top that stands well over the ground beside it. Five records of 47 are left out since they disagree with the others of their mineral or come from an instrument that does: of corundum none is left. The spectrum of diamond is of a mixture with 5% diamond in it.",
	"The light sent back is from the Spectral Library Version 7 of the United States Geological Survey, which is in the public domain. Most samples are crushed to grains; another sample of the same mineral sends back another share.",
	"The colours a stone shows as it is turned are those of the list in Wikipedia's article Pleochroism, of the stone's own article and of G. F. Herbert Smith, Gem-Stones, 1919. How strong the change is has the list's word where it is there. A swatch is the nearest pure hue, in thin lines where the words call the colour pale, crossed with black where they call it dark; two hues stand side by side where the words name both.",
	"The curves are kept with fewer places than were measured. None is left out that the panel would show; no peak is.",
}
