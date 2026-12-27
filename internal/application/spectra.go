package application

import (
	"cmp"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/passage"

	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/spectra"
)

// SpectraView is a page about spectra. What is kept has its number, so a new one goes at the
// end.
type SpectraView int

const (
	AllSpectra        SpectraView = iota
	AllBands                      // what every stone takes out of the light
	OneRow                        // what one takes
	RowBeside                     // where another is chosen to stand under it
	WhyStones                     // those with a sentence on their colour
	OneWhy                        // what gives one its colour
	ByElement                     // the stones an element is named for
	RamanMinerals                 // those with a Raman spectrum
	OneRaman                      // one record of one
	ReflectedMinerals             // those whose light sent back was measured
	OneReflected                  // that of one
	TurnedStones                  // those whose colour changes as they are turned
	OneTurned                     // the colours of one
	spectraViews
)

// BandOrder is how the list of what stones take away goes.
type BandOrder int

const (
	BandsByStone BandOrder = iota
	ByItsColour
	ByFirstBand
	bandOrders
)

// SpectraAt is where the reader is in the subject. What is kept has the names of its
// fields, so a new one is added and none is renamed.
type SpectraAt struct {
	View  SpectraView
	Order BandOrder
	// Row and Beside are the keys of the stone in the paper last looked at and of the one
	// under it, which is one of the atlas's choosing where it is empty.
	Row, Beside string
	// Stone is the one whose colour is told of and Element the one whose stones are shown.
	Stone, Element string
	// Record is the key of a Raman record; Peaks that all its peaks are listed.
	Record string
	Peaks  bool
	// Sample is the stone whose light sent back shows; Infrared that it is past red.
	Sample   string
	Infrared bool
	// Turned is the stone whose colours show as it is turned; Turns how the list of them goes.
	Turned string
	Turns  TurnOrder
}

// What a part of the subject opens on where none of it was looked at, as it is drawn.
const (
	firstElement = "chromium"
	underAnother = "emerald" // the stone under every other
	underItself  = "ruby"    // the one under that
)

// SpectraTile is what the subject's tile shows: the light of the Sun and what a stone leaves.
type SpectraTile struct{ White, Left Strip }

func (d *Desk) spectraTile() SpectraTile {
	return SpectraTile{White: white(), Left: stripOf(d.Spectra.RowsOf(underItself)[0])}
}

// spectraTopic is the desk as this subject uses it.
type spectraTopic struct{ subject }

func (t spectraTopic) Heading() string {
	at := t.page.Spectra
	switch at.View {
	case AllBands:
		return "Colours taken away"
	case OneRow:
		return t.spectrumOf() + ": colours taken away"
	case RowBeside:
		return "Next to another"
	case WhyStones:
		return "Why this colour"
	case OneWhy:
		if _, turns := t.Spectra.Told[spectra.Headline+at.Stone]; turns {
			return t.spectrumOf() + ": why it changes"
		}
		return t.spectrumOf() + ": why this colour"
	case ByElement:
		return "By element"
	case RamanMinerals:
		return "Laser light"
	case OneRaman:
		return t.spectrumOf() + ": laser light"
	case ReflectedMinerals:
		return "Light sent back"
	case OneReflected:
		return t.spectrumOf() + ": light sent back"
	case TurnedStones:
		return "More than one colour"
	case OneTurned:
		return t.spectrumOf() + ": its colours"
	}
	return Spectra.String()
}

func (t spectraTopic) Basis() string {
	switch t.page.Spectra.View {
	case WhyStones, OneWhy, ByElement, TurnedStones, OneTurned:
		return quoted
	}
	return measured
}

const (
	bandsCredit = "Bands: E. T. Wherry, 1915, public domain in the US."
	bandsBrief  = "Wherry, 1915, public domain (US)."
	wordsCredit = " Words: " + wikipedia + "."
	namesFirst  = "Each photograph is credited on its stone's page."
)

func (t spectraTopic) Credits() string {
	switch at := t.page.Spectra; at.View {
	case AllBands, RowBeside:
		return bandsCredit
	case OneRow:
		return bandsCredit + wordsCredit
	case WhyStones, ByElement:
		return "Words: " + wikipedia + ". " + namesFirst
	case OneWhy:
		s := t.colouredStone()
		credit := wikipedia + ". " + strings.Replace(pictureCredit(s, t.spectrumShown(s)), "Photograph", "Photo", 1)
		if len(t.Spectra.RowsOf(at.Stone)) > 0 {
			return bandsBrief + " " + credit // a longer one takes a second line
		}
		return "Words: " + credit
	case RamanMinerals:
		return "Spectra: Raman Open Database; Zenodo. " + namesFirst
	case TurnedStones:
		if at.Turns == NoChange {
			return "Words: " + wikipedia + ". " + namesFirst
		}
		return "Words: " + wikipedia + ", the list in Pleochroism and each stone's own article."
	case OneTurned:
		return t.turnedCredit()
	case OneRaman:
		return sentence(t.Spectra.Record(at.Record).Archive) + "." + wordsCredit
	case ReflectedMinerals:
		return "Spectra: USGS Spectral Library Version 7. " + namesFirst
	case OneReflected:
		r := t.Spectra.ReflectedBy(at.Sample)
		return "USGS Spectral Library Version 7, " + r.Sample + ", record " + r.Record + "." + wordsCredit
	}
	return wikipedia + "; Wherry, 1915; Raman Open Database; USGS. Photographs: see their pages."
}

// spectrumStone is the stone the page is about; nil for a page about no one stone.
func (d *Desk) spectrumStone() *gems.Stone {
	at := d.page.Spectra
	switch at.View {
	case OneRow:
		return d.Stones.Stone(d.Spectra.Row(at.Row).Stone)
	case OneWhy:
		return d.colouredStone()
	case OneRaman:
		return d.Stones.Stone(d.Spectra.Record(at.Record).Stone)
	case OneReflected:
		return d.Stones.Stone(at.Sample)
	case OneTurned:
		return d.turnedStone()
	}
	return nil
}

func (d *Desk) spectrumOf() string         { return d.spectrumStone().Name }
func (d *Desk) colouredStone() *gems.Stone { return d.Stones.Stone(d.page.Spectra.Stone) }

// spectrumShown is what shows a stone in this subject.
func (d *Desk) spectrumShown(s *gems.Stone) Likeness {
	if s.Gem {
		return d.gemstoneShown(s)
	}
	return d.mineralShown(s)
}

func (t spectraTopic) Reading() string {
	if s := t.spectrumStone(); s != nil {
		return s.Article
	}
	return ""
}

func (t spectraTopic) Mend(p *Page) {
	at := &p.Spectra
	if at.View < 0 || at.View >= spectraViews {
		at.View = AllSpectra
	}
	if at.Order < 0 || at.Order >= bandOrders {
		at.Order = BandsByStone
	}
	if at.Turns < 0 || at.Turns >= turnOrders {
		at.Turns = TurnedByName
	}
	// lost empties a key of what is not held and leads away from the page about it
	lost := func(key *string, held bool, one, list SpectraView) {
		if !held {
			*key = ""
			if at.View == one {
				at.View = list
			}
		}
	}
	lost(&at.Row, t.Spectra.Row(at.Row) != nil, OneRow, AllBands)
	lost(&at.Beside, t.Spectra.Row(at.Beside) != nil, spectraViews, AllBands)
	lost(&at.Stone, t.Spectra.WhyOf(at.Stone) != nil, OneWhy, WhyStones)
	lost(&at.Element, t.element(at.Element) != nil, spectraViews, WhyStones)
	lost(&at.Record, t.Spectra.Record(at.Record) != nil, OneRaman, RamanMinerals)
	lost(&at.Sample, t.Spectra.ReflectedBy(at.Sample) != nil, OneReflected, ReflectedMinerals)
	lost(&at.Turned, t.Spectra.TurnedOf(at.Turned) != nil, OneTurned, TurnedStones)
	if at.View == RowBeside && at.Row == "" {
		at.View = AllBands
	}
}

func (t spectraTopic) Enter() { t.page.Spectra.View = AllSpectra }

// Lead goes to the list a page is of; from there to the page the subject opens on.
func (t spectraTopic) Lead() {
	at := &t.page.Spectra
	switch at.View {
	case OneRow, RowBeside:
		at.View = AllBands
	case OneWhy, ByElement:
		at.View = WhyStones
	case OneRaman:
		at.View = RamanMinerals
	case OneReflected:
		at.View = ReflectedMinerals
	case OneTurned:
		at.View = TurnedStones
	default:
		at.View = AllSpectra
	}
}

// Step goes round the stones in the order of the list they are in.
func (t spectraTopic) Step(n int) {
	at := &t.page.Spectra
	round := func(all []string, key string) string {
		return all[(slices.Index(all, key)+n+len(all))%len(all)]
	}
	switch at.View {
	case OneRow:
		all := keysOf(t.bandRows())
		if at.Order == BandsByStone || !slices.Contains(all, at.Row) { // the list by name has one of each stone
			all = keysOf(t.everyRow())
		}
		at.Row = round(all, at.Row)
	case OneWhy:
		at.Stone = round(t.colouredStones(), at.Stone)
	case OneRaman:
		at.Record = t.Spectra.RecordsOf(round(t.ramanStones(), t.Spectra.Record(at.Record).Stone))[0].Key
	case OneReflected:
		at.Sample = round(t.reflectingStones(), at.Sample)
	case OneTurned:
		at.Turned = round(t.turnedStones(), at.Turned)
	}
}

func (t spectraTopic) Called() string {
	if t.page.Spectra.View == OneRow {
		if r := t.Spectra.Row(t.page.Spectra.Row); len(t.Spectra.RowsOf(r.Stone)) > 1 {
			return t.Heading() + " (" + r.Colour.String() + ")"
		}
	}
	return t.Heading()
}

// Matter is the stone itself: what is written of it here is in the notebook of its own page.
func (t spectraTopic) Matter() (atlas.Thing, bool) {
	s := t.spectrumStone()
	switch {
	case s == nil:
		return atlas.Thing{}, false
	case s.Gem:
		return atlas.Thing{Key: "gemstone/" + s.ID, Name: s.Name, Sort: "Gemstone"}, true
	}
	return atlas.Thing{Key: "mineral/" + s.ID, Name: s.Name, Sort: "Mineral"}, true
}

func (t spectraTopic) Behind() (heading string, words []string) {
	if s := t.spectrumStone(); s != nil {
		if why := t.Spectra.WhyOf(s.ID); why != nil {
			for _, p := range why.Passages {
				words = append(words, saidIn(p))
			}
		}
	}
	if r := t.Spectra.Record(t.page.Spectra.Record); r != nil && t.page.Spectra.View == OneRaman {
		words = append(words, "The spectrum is of "+strings.Join(r.By, ", ")+", "+r.Year+" ("+r.Archive+", "+r.Address+").")
	}
	if t.page.Spectra.View == OneTurned {
		words = append(words, t.behindColours()...)
	}
	return Spectra.String(), append(words, behindSpectra...)
}

// saidIn is a passage with whose it is.
func saidIn(p passage.Passage) string { return p.Text() + " (Wikipedia, " + p.Article + ")" }

// element is the one with a name; nil for none.
func (d *Desk) element(name string) *spectra.Element {
	if i := slices.IndexFunc(d.Spectra.Elements, func(e spectra.Element) bool { return e.Name == name }); i >= 0 {
		return &d.Spectra.Elements[i]
	}
	return nil
}

// byName puts the keys of stones in the order of their names, each once.
func (d *Desk) byName(keys []string) []string {
	name := func(key string) string { return d.Stones.Stone(key).Name }
	slices.SortFunc(keys, func(a, b string) int { return cmp.Compare(name(a), name(b)) })
	return slices.Compact(keys)
}

func (d *Desk) colouredStones() (all []string) {
	for _, w := range d.Spectra.Why {
		all = append(all, w.Stone)
	}
	return d.byName(all)
}

func (d *Desk) ramanStones() (all []string) {
	for _, r := range d.Spectra.Records {
		all = append(all, r.Stone)
	}
	return d.byName(all)
}

func (d *Desk) reflectingStones() (all []string) {
	for _, r := range d.Spectra.Reflected {
		all = append(all, r.Stone)
	}
	return d.byName(all)
}

func keysOf(rows []*spectra.Row) (keys []string) {
	for _, r := range rows {
		keys = append(keys, r.Key())
	}
	return keys
}
