package application

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"

	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/photo"
	"inkgem/internal/domain/spectra"
)

// TurnOrder is how the list of the stones that change colour as they are turned goes; NoChange
// lists those that do not.
type TurnOrder int

const (
	TurnedByName TurnOrder = iota
	StrongestFirst
	NoChange
	turnOrders
)

// TurnedPage is the list of the stones whose colour changes as they are turned (FR-092).
type TurnedPage struct {
	Says   string
	Order  TurnOrder
	Rows   []TurnedRow
	Chosen int // the one last looked at
}

// TurnedRow is one of them; on a stone's page it is its colours in stones of one colour. Note
// stands under its name.
type TurnedRow struct {
	Name, Note string
	Colours    []Swatch
	At         int // the stone's place among the atlas's
}

// ColoursPage is the colours of one stone. Those along a direction are in Along, with a sketch
// of the directions where Block is true; the others are in Shown under ShownOf.
type ColoursPage struct {
	Likeness
	At       int
	First    string   // over the rest, empty where Said is beside the photograph
	Said     []string // whole passages, the first of them the most wanted
	ShownOf  string
	Shown    []Swatch
	NotKnown string // which direction has which
	Heated   string
	Title    string
	Along    []AlongRow
	Block    bool
	Others   []TurnedRow // of stones of another colour, in the list
	Rows     []atlas.Row
	Foot     string
	Splits   bool // there is a page of its two rays
	Why      bool // there is one of why it has its colour
}

// Way is where a direction of the sketched block points.
type Way int

const (
	Rightward Way = iota
	Aslant
	Upward
)

// AlongRow is the colour of the light that swings along one direction.
type AlongRow struct {
	Axis string
	Way  Way
	Swatch
}

// ways are the names of the directions: by the indices, by the two rays and by Greek letters.
var ways = map[string]Way{"X": Rightward, "O": Rightward, "\u03b1": Rightward, "Y": Aslant, "\u03b2": Aslant, "Z": Upward, "E": Upward, "\u03b3": Upward}

// MostTurned is how many colours a row of the list has at most.
const MostTurned = spectra.MostColours

const (
	turnedShown = "iolite" // the stone with a photograph of its two colours
	ordinaryIs  = "O"      // what the ordinary ray is called where the directions are the rays'
	alongEach   = "Light swinging along each direction comes out in its own colour"
	bothRays    = "Light that swings across the axis of the crystal is its ordinary ray, O; light that swings along it is its extraordinary ray, E."
	nearest     = "The swatches are the nearest colours the panel has; the words are the source's own."
	listName    = "Wikipedia's list"
	smithSaw    = "Seen by Herbert Smith"
	smithYear   = "1919"
)

// SortTurned lists them in another order; OpenTurned shows the colours of the stone in place i
// of the atlas's and TwoRaysOf its two rays.
func (d *Desk) SortTurned(by TurnOrder) {
	d.SeeSpectra(TurnedStones)
	d.page.Spectra.Turns = by
}

func (d *Desk) OpenTurned(i int) {
	d.SeeSpectra(OneTurned)
	d.page.Spectra.Turned = d.Stones.Stones[i].ID
}

func (d *Desk) TwoRaysOf(i int) {
	d.takeTwo(d.Stones.Stones[i].ID)
	d.page.Subject = Light
	d.SeeLight(TwoRays)
}

func (d *Desk) turnedStone() *gems.Stone { return d.Stones.Stone(d.page.Spectra.Turned) }

// turnedStones are they in the order chosen.
func (d *Desk) turnedStones() (all []string) {
	for _, t := range d.Spectra.Turned {
		all = append(all, t.Stone)
	}
	all = d.byName(all)
	if d.page.Spectra.Turns == StrongestFirst {
		rank := func(key string) int { _, rank, _ := d.Spectra.TurnedOf(key).Strongest(); return rank }
		slices.SortStableFunc(all, func(a, b string) int { return cmp.Compare(rank(b), rank(a)) })
	}
	return all
}

// unturned are the gemstones that show no change: their articles say so. Where those say
// nothing of it they say that the stone does not split light.
func (d *Desk) unturned() (all []string) {
	starts := func(words string, with ...string) bool {
		return slices.ContainsFunc(with, func(w string) bool { return strings.HasPrefix(words, w) })
	}
	for i := range d.Stones.Stones {
		s := &d.Stones.Stones[i]
		says, light := s.Words[gems.Pleochroism].Text, s.Words[gems.Optics].Text
		if s.Gem && d.Spectra.TurnedOf(s.ID) == nil && (starts(says, "None", "Absent") || says == "" && starts(light, "Isotropic", "Single refractive")) {
			all = append(all, s.ID)
		}
	}
	return d.byName(all)
}

// TheTurned is the list.
func (d *Desk) TheTurned() TurnedPage {
	at, keys := d.page.Spectra, d.turnedStones()
	page := TurnedPage{Order: at.Turns, Chosen: max(0, slices.Index(keys, at.Turned)),
		Says: fmt.Sprintf("Turn one of these stones and its colour changes. Colours are named for %d gemstones; %d show none.", len(keys), len(d.unturned()))}
	for _, key := range keys {
		s, of := d.Stones.Stone(key), d.Spectra.TurnedOf(key)
		row := TurnedRow{Name: s.Name, Colours: swatches(of.Colours()), At: d.numbered(s)}
		if at.Turns == StrongestFirst {
			word, _, _ := of.Strongest()
			row.Note = cmp.Or(word, gems.NotKnown)
		}
		page.Rows = append(page.Rows, row)
	}
	return page
}

// TheUnturned are those that show no change.
func (d *Desk) TheUnturned() HeldPage {
	all := d.unturned()
	return d.held(fmt.Sprintf("%d gemstones show none: their articles say so or say that they do not split light.", len(all)), all, "")
}

// TheColours is the page of one stone.
func (d *Desk) TheColours() ColoursPage {
	s := d.turnedStone()
	of := d.Spectra.TurnedOf(s.ID)
	page := ColoursPage{Likeness: d.spectrumShown(s), At: d.numbered(s), Heated: of.Heated.Text(), Foot: nearest,
		Splits: d.twoOf(s.ID) != "", Why: d.Spectra.WhyOf(s.ID) != nil}
	told := func(key string) string { return d.Spectra.Told[key].Text() }
	if len(of.Axes) > 0 {
		page.Title, page.Block, page.Foot = alongEach, true, "The block is a sketch. "+nearest
		page.Along = alongOf(of.Axes)
		page.Said = []string{told(spectra.Pleochroic)}
		if own := d.turnedPicture(s); own != (photo.Picture{}) {
			page.Likeness = Likeness{Key: LightPictures + own.Key, Photographed: true}
			page.Said = append(page.Said, own.Words+".")
		}
		for _, p := range of.Says {
			page.Said = append(page.Said, p.Text())
		}
		switch {
		case of.Axes[0].Axis == ordinaryIs:
			page.Said = append(page.Said, bothRays)
		case len(of.Axes) == spectra.MostColours:
			page.Said = append(page.Said, told(spectra.Trichroic))
		}
	} else {
		d.unplaced(&page, s, of)
	}
	page.Rows = d.turnedFigures(s, of, page.Block || of.Mineral != "", page.ShownOf == smithSaw+", "+smithYear)
	return page
}

// unplaced fills the page of a stone whose directions are not known.
func (d *Desk) unplaced(page *ColoursPage, s *gems.Stone, of *spectra.Turned) {
	page.Shown = swatches(of.Colours())
	switch {
	case len(of.Named) > 0:
	case len(of.Listed) > 0:
		page.ShownOf = listedOf(of.Listed[0]) + ", in " + listName
	default:
		page.ShownOf = smithSaw + ", " + smithYear
	}
	if !of.Placed {
		page.NotKnown = "Which direction each belongs to is not known."
	}
	if len(of.Says) > 0 {
		page.First = of.Says[0].Text()
	} else {
		page.First = itsArticle(s.Words[gems.Pleochroism])
	}
	if of.Mineral != "" {
		m := d.Stones.Stone(of.Mineral)
		page.Title = "Its mineral, " + gems.Within(m.Name) + ", direction by direction"
		page.Along = alongOf(axesIn(m.Words[gems.Pleochroism].Text))
		return
	}
	page.Said = []string{d.Spectra.Told[spectra.Pleochroic].Text()}
	if len(of.Listed) > 1 {
		page.Title = "In the list, by the colour of the stone"
		for _, l := range of.Listed[1:] {
			page.Others = append(page.Others, TurnedRow{Name: l.Of, Note: l.Strength, Colours: swatches(l.Colours)})
		}
	}
}

// itsArticle quotes what an article says of the change in a table, if anything.
func itsArticle(said gems.Said) string {
	if said.Text == "" {
		return "Its article does not say how its colour changes; the list does."
	}
	whose := "Its article"
	if said.Of != "" {
		whose = "The article on " + said.Of
	}
	return whose + ": \u201c" + said.Text + "\u201d."
}

// axesIn reads directions as an article has them: X = pale; Y = blue.
func axesIn(words string) (out []spectra.Along) {
	for part := range strings.SplitSeq(words, "; ") {
		axis, colour, _ := strings.Cut(part, " = ")
		out = append(out, spectra.Along{Axis: axis, Words: colour})
	}
	return out
}

func alongOf(axes []spectra.Along) (out []AlongRow) {
	for _, a := range axes {
		out = append(out, AlongRow{Axis: a.Axis, Way: ways[a.Axis], Swatch: swatchOf(a.Words)})
	}
	return out
}

// listedOf is which stones a part of the list is of.
func listedOf(l spectra.Listed) string { return l.Of + " stones" }

// turnedFigures are what else is told of the colours: the parts of the list where lists says
// that they are not drawn; what Herbert Smith saw where seen does not say that it is.
func (d *Desk) turnedFigures(s *gems.Stone, of *spectra.Turned, lists, seen bool) (rows []atlas.Row) {
	add := func(label, note, value string) {
		rows = append(rows, atlas.Row{Label: label, Note: note, Value: value, Short: value})
	}
	if word, _, listed := of.Strongest(); listed {
		add("How strong", listName, word)
	} else if word != "" {
		add("How strong", "its article", word)
	}
	if lists {
		for i := 0; i < len(of.Listed); {
			first, note, stones := of.Listed[i], "", []string{}
			if first.Name != s.Name {
				note = gems.Within(first.Name)
			}
			for ; i < len(of.Listed) && slices.Equal(of.Listed[i].Colours, first.Colours); i++ { // those alike are told once
				stones = append(stones, strings.Split(gems.Within(of.Listed[i].Of), " and ")...)
			}
			add("In the list of "+atlas.InARow(stones)+" stones", note, strings.Join(first.Colours, ", "))
		}
	}
	if len(of.Seen) > 0 && !seen {
		add(smithSaw, smithYear, atlas.InARow(of.Seen))
	}
	add("Crystal", "", gems.Within(d.systemNamed(s)))
	return rows
}

// turnedPicture is the photograph of a stone's two colours; one of nothing where there is none.
func (d *Desk) turnedPicture(s *gems.Stone) photo.Picture {
	if s.ID != turnedShown {
		return photo.Picture{}
	}
	return d.Photos.Of(IolitePicture)
}

// turnedCredit is the page's line of sources.
func (d *Desk) turnedCredit() string {
	s := d.turnedStone()
	shown := pictureCredit(s, d.spectrumShown(s))
	if own := d.turnedPicture(s); own != (photo.Picture{}) {
		shown = "Photograph: " + own.Credit() + "."
	}
	credit := "Words: " + wikipedia + ". " + shown
	if len(d.Spectra.TurnedOf(s.ID).Seen) > 0 {
		credit += " Smith: Gem-Stones, 1919."
	}
	return credit
}

// behindColours is every sentence that a stone's page is made from.
func (d *Desk) behindColours() (words []string) {
	of := d.Spectra.TurnedOf(d.page.Spectra.Turned)
	from := []string{spectra.Pleochroic, spectra.Trichroic}
	for _, key := range from {
		words = append(words, saidIn(d.Spectra.Told[key]))
	}
	for _, p := range of.Says {
		words = append(words, saidIn(p))
	}
	if len(of.Heated.Sentences) > 0 {
		words = append(words, saidIn(of.Heated))
	}
	for _, l := range of.Listed {
		words = append(words, fmt.Sprintf("The list in Pleochroism has %s among the %s as %s: %s.", gems.Within(l.Name), gems.Within(listedOf(l)), l.Strength, strings.Join(l.Colours, ", ")))
	}
	if len(of.Seen) > 0 {
		words = append(words, "G. F. Herbert Smith saw "+atlas.InARow(of.Seen)+" (Gem-Stones, 1919).")
	}
	return words
}
