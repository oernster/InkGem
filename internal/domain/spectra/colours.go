package spectra

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/domain/passage"
)

// Along is the colour of the light that swings along one direction of a crystal, in its
// source's words.
type Along struct{ Axis, Words string }

// Listed is the colours that Wikipedia's list has for the stones of one colour, Name what the
// list calls the stone.
type Listed struct {
	Of, Name, Strength string
	Colours            []string
}

// Turned is the colours a stone shows as it is turned (FR-092). Named are those its sources tell
// of with no direction and Strength how strong its article calls them; Seen are those Herbert
// Smith saw. Placed is one whose article tells of directions in words of its own; Heated is what
// heat changes. Mineral is the stone whose directions are shown where its own are not known.
type Turned struct {
	Stone    string
	Named    []string          `json:",omitempty"`
	Strength string            `json:",omitempty"`
	Axes     []Along           `json:",omitempty"`
	Listed   []Listed          `json:",omitempty"`
	Seen     []string          `json:",omitempty"`
	Says     []passage.Passage `json:",omitempty"`
	Heated   passage.Passage   `json:",omitzero"`
	Placed   bool              `json:",omitempty"`
	Mineral  string            `json:",omitempty"`
}

// MostColours is how many colours a crystal can show, one along each direction.
const MostColours = 3

// strengths are the words a source has for how much a stone changes, the least first; those of
// one row say as much as each other.
var strengths = [][]string{{"very weak", "very low"}, {"weak", "low", "usually weak"}, {"weak to moderate"}, {"medium", "moderate", "definite"}, {"strong"}, {"very strong"}}

// strongIs is where a word stands among them; less than nought for none.
func strongIs(word string) int {
	return slices.IndexFunc(strengths, func(same []string) bool { return slices.Contains(same, word) })
}

// Strongest is the greatest strength the list has for a stone, else its article's, with how it
// ranks and whether it is the list's. It is empty and less than nought where neither says.
func (t Turned) Strongest() (word string, rank int, listed bool) {
	word, rank = t.Strength, strongIs(t.Strength)
	for _, l := range t.Listed {
		if at := strongIs(l.Strength); !listed || at > rank {
			word, rank, listed = l.Strength, at, true
		}
	}
	return word, rank, listed
}

// Colours are those a list shows of the stone: the ones it is told of with, else the first the
// list has, else the first word of each direction, else what Herbert Smith saw.
func (t Turned) Colours() []string {
	switch {
	case len(t.Named) > 0:
		return t.Named
	case len(t.Listed) > 0:
		return t.Listed[0].Colours
	case len(t.Axes) > 0:
		var out []string
		for _, a := range t.Axes {
			first, _, _ := strings.Cut(a.Words, ",")
			out = append(out, first)
		}
		return out
	}
	return t.Seen
}

// Check refuses a stone with no colour or with a strength that is none of the words known.
func (t Turned) Check() error {
	if n := len(t.Colours()); n == 0 || n > MostColours || t.Strength != "" && strongIs(t.Strength) < 0 {
		return fmt.Errorf("%w: the colours of %s, called %q", ErrSpectra, t.Stone, t.Strength)
	}
	for _, l := range t.Listed {
		if strongIs(l.Strength) < 0 || len(l.Colours) == 0 || len(l.Colours) > MostColours {
			return fmt.Errorf("%w: the list has %s as %+v", ErrSpectra, t.Stone, l)
		}
	}
	return nil
}

// TurnedOf is the colours of a stone; nil where none are held.
func (a *Atlas) TurnedOf(stone string) *Turned {
	if i := slices.IndexFunc(a.Turned, func(t Turned) bool { return t.Stone == stone }); i >= 0 {
		return &a.Turned[i]
	}
	return nil
}
