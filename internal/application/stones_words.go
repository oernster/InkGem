package application

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/passage"

	"inkgem/internal/domain/crystals"
	"inkgem/internal/domain/gems"
)

// Likeness is what shows a stone: its photograph, which its Key finds; else how it is
// built or the word for what it is (FR-021).
type Likeness struct {
	Key          string
	Photographed bool
	Crystal      crystals.Drawing
	Word         string
}

// gemstoneShown is a gemstone's photograph or the shape of its crystal system.
func (d *Desk) gemstoneShown(s *gems.Stone) Likeness {
	system, word := d.Stones.Drawn(s)
	return Likeness{Key: s.ID, Photographed: s.Picture != nil, Crystal: d.Structures.For("", system), Word: word}
}

// mineralShown is a mineral's photograph or how its atoms stand; its crystal is known either way.
func (d *Desk) mineralShown(s *gems.Stone) Likeness {
	l := d.gemstoneShown(s)
	l.Crystal = d.Structures.For(s.Article, s.CrystalSystem())
	return l
}

// pictureCredit names a photograph's maker and its licence (FR-003); else it says what
// stands in its place.
func pictureCredit(s *gems.Stone, l Likeness) string {
	const none = "No photograph of it is held. This is "
	switch {
	case s.Picture != nil:
		return "Photograph: " + s.Picture.Maker + ", " + s.Picture.Licence + "."
	case l.Crystal.Structure != nil:
		return none + "how its atoms stand."
	case l.Crystal.Crystal:
		return none + "a cell of its crystal system."
	}
	return none + "what it is."
}

// GemstoneTile is a gemstone's likeness over its name. At is its place among the atlas's
// stones; On says that it stands side by side with others already.
type GemstoneTile struct {
	Likeness
	Name string
	At   int
	On   bool
}

func (d *Desk) gemstoneTile(s *gems.Stone) GemstoneTile {
	return GemstoneTile{Likeness: d.gemstoneShown(s), Name: s.Name, At: d.numbered(s)}
}

const (
	wikipedia = "Wikipedia, CC BY-SA 4.0"
	more      = " …" // said for the rest of what is told in full elsewhere
	inFull    = "see All its figures"
)

// from is a source as a credit names it.
func from(source string) string {
	if source == indexSource {
		return indexDatabase
	}
	return cmp.Or(source, wikipedia)
}

// indexSource is what a figure worked out from a record of an index is said to be from.
const indexSource = "refractiveindex.info"

// figuresCredit names what a stone's figures and words are from.
func figuresCredit(s *gems.Stone) string {
	words := "Figures and words: " + wikipedia + "."
	for f := range gems.Fields {
		if held := s.Figures[f]; held.From != "" {
			words += " " + f.String() + ": " + from(held.From) + "."
		}
	}
	return words
}

// sentence is words with a capital where they start; none stays none.
func sentence(words string) string {
	for i, r := range words {
		return strings.ToUpper(string(r)) + words[i+len(string(r)):]
	}
	return ""
}

// inShort is the first part of what a source says at length with a sign that there is
// more; where even that is long, where the whole of it stands.
func inShort(words string) string {
	const most = 30 // letters
	if at := strings.IndexAny(words, ",;.("); at > 0 && at <= most {
		return strings.TrimSpace(words[:at]) + more
	}
	return inFull
}

// ofMineral says whose a figure is where that is not the stone (FR-025).
func ofMineral(of string) string {
	if of == "" {
		return ""
	}
	return "of " + gems.Within(of)
}

// noted are the notes beside a figure's name that say something.
func noted(notes ...string) string {
	return strings.Join(slices.DeleteFunc(notes, func(n string) bool { return n == "" }), ", ")
}

// conditions stand beside the names of the figures they hold for.
var conditions = map[gems.Field]string{gems.Hardness: "Mohs", gems.Dispersion: "B to G"}

// severalIndices starts what is told of a stone with more than one index.
const severalIndices = "two of them"

// figured is a stone's figure in one line (FR-022, FR-024, FR-025).
func (d *Desk) figured(s *gems.Stone, f gems.Field) atlas.Row {
	var told gems.Said
	for _, row := range d.Stones.Compare(s.ID) {
		if row.Name == f.String() {
			told = row.Cells[0]
		}
	}
	value, several := strings.CutPrefix(told.Text, severalIndices+", ")
	note := ""
	if several {
		note = severalIndices
	}
	return atlas.Row{Label: f.String(), Note: noted(conditions[f], note, ofMineral(told.Of)), Value: value, Short: value}
}

// worded is what a source says of a stone in words.
func (d *Desk) worded(s *gems.Stone, w gems.Word) atlas.Row {
	said := s.Words[w]
	text := cmp.Or(said.Text, gems.NotKnown)
	return atlas.Row{Label: w.String(), Note: ofMineral(said.Of), Value: text, Short: inShort(text)}
}

// systemRow is a stone's crystal system; false for a thing that is no crystal and of which
// no source says so.
func (d *Desk) systemRow(s *gems.Stone) (row atlas.Row, shown bool) {
	row = d.worded(s, gems.System)
	switch name, crystalline := s.CrystalSystem(), s.Kind == gems.Variety || s.Kind == gems.Mineral || s.Kind == gems.Group; {
	case name == "" && s.Words[gems.System].Text != "":
		row.Value = "none: " + gems.Within(row.Value)
		row.Short = row.Value
	case name == "":
		return row, crystalline
	case !strings.Contains(row.Value, " "):
		row.Value = sentence(name)
		row.Short = row.Value
	default:
		row.Short = sentence(name) + more
	}
	return row, true
}

// lightOf is the key a stone's index stands under among those of light. A stone has the same
// name in both, which a test holds; one that does not is to be told here.
func lightOf(s *gems.Stone) string { return s.ID }

// passages are what an article says of a stone, a sentence that is in two of them once.
func passages(of ...passage.Passage) (out []string) {
	var said []string
	for _, p := range of {
		var fresh []string
		for _, one := range p.Sentences {
			if !slices.Contains(said, one) {
				said, fresh = append(said, one), append(fresh, one)
			}
		}
		if len(fresh) > 0 {
			out = append(out, strings.Join(fresh, " "))
		}
	}
	return out
}

// passagesOf are all of a stone's: what it is first, then what gives it its colour.
func passagesOf(s *gems.Stone) []string {
	return passages(s.What, s.Coloured, s.Formation, s.Places, s.Naming)
}

// colourless says that a stone has no colour for anything to give it.
func colourless(s *gems.Stone) bool {
	return len(s.Colours) == 1 && s.Colours[0] == gems.Colourless
}

// howMany is a number of things, which has a word of its own for one.
func howMany(n int, one, several string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + several
}
