// Package spectra is light sorted by its colours: what a stone takes out of it, what it sends
// back of it, how it shifts a laser's and what gives the stone its colour. Every figure is as
// its source has it.
package spectra

import (
	"errors"
	"fmt"
	"strconv"

	"remarkablepro-common/domain/hues"
)

// ErrSpectra is a spectrum that cannot be one.
var ErrSpectra = errors.New("not a spectrum")

// The light every page of colours shows, in nanometres.
const (
	Violet = 400
	Red    = 720
)

// Part is one colour of the light we see, from where it begins to where it ends in
// nanometres.
type Part struct {
	Name     string
	Hue      hues.Hue
	From, To int
}

// Parts are the colours by the limits D. Malacara gives, as the table of Wikipedia's article
// Spectral color has them, revision 1382249014. They are not those of the shared hues, which
// are another table's.
var Parts = [...]Part{
	{"violet", hues.Purple, 380, 430},
	{"blue", hues.Blue, 430, 500},
	{"cyan", hues.Cyan, 500, 520},
	{"green", hues.Green, 520, 570},
	{"yellow", hues.Yellow, 570, 590},
	{"orange", hues.Orange, 590, 620},
	{"red", hues.Red, 620, 750},
}

// Within are the colours with a share of the light from one wavelength to another, cut off
// there.
func Within(from, to int) (out []Part) {
	for _, p := range Parts {
		if p.From, p.To = max(p.From, from), min(p.To, to); p.From < p.To {
			out = append(out, p)
		}
	}
	return out
}

// PartOf is the name of the colour a wavelength has, empty for none.
func PartOf(nm int) string {
	for _, p := range Parts {
		if nm >= p.From && nm < p.To {
			return p.Name
		}
	}
	return ""
}

// Band is light a stone takes away, From its longer wavelength To its shorter one as the
// paper writes it. The two are one where the paper gives the band's middle alone. Marked is
// one the paper calls especially characteristic.
type Band struct {
	From, To      int
	Faint, Marked bool `json:",omitempty"`
}

// String is the band as the paper writes it but for its marks.
func (b Band) String() string { return b.joined("-") }

// Words are the band as a sentence has it.
func (b Band) Words() string { return b.joined(" to ") }

func (b Band) joined(by string) string {
	if b.From == b.To {
		return strconv.Itoa(b.From)
	}
	return strconv.Itoa(b.From) + by + strconv.Itoa(b.To)
}

// Colour is the table of the paper a stone stands in.
type Colour int

const (
	RedStones Colour = iota
	YellowStones
	GreenStones
	BlueStones
	VioletStones
	Colours
)

func (c Colour) String() string {
	return [...]string{"red, pink or orange", "yellow or brown", "green", "blue", "violet or purple"}[c]
}

// Row is one stone of the paper: it lets light through from UpTo down to Below but for its
// Bands, in nanometres. Below is nought where the paper does not say.
type Row struct {
	Stone string // the atlas's key
	Paper string // its name in the paper
	Colour
	Page        int
	UpTo, Below int
	Bands       []Band `json:",omitempty"`
	// Element is what gives it its bands, where the stone's article says so too.
	Element string `json:",omitempty"`
}

// Key finds a row: a stone may have one in several tables.
func (r *Row) Key() string { return fmt.Sprintf("%s/%d.%d", r.Stone, r.Page, r.Colour) }

// Lowest is the shortest wavelength the paper says anything of.
func (r *Row) Lowest() int {
	switch {
	case r.Below > 0:
		return r.Below
	case len(r.Bands) > 0:
		return r.Bands[len(r.Bands)-1].To
	}
	return r.UpTo
}

// Check refuses a row whose light and bands do not lie in the order the paper has them in.
func (r *Row) Check() error {
	const wrong = "%w: %s"
	if r.Stone == "" || r.Paper == "" || r.Page < 1 || r.Colour < 0 || r.Colour >= Colours {
		return fmt.Errorf("%w: a row of %q called %q", ErrSpectra, r.Stone, r.Paper)
	}
	last := r.UpTo
	if last > Red || r.Below < 0 || r.Below > 0 && (r.Below < Violet || r.Below >= last) {
		return fmt.Errorf(wrong+" lets light through from %d to %d", ErrSpectra, r.Key(), r.UpTo, r.Below)
	}
	for _, b := range r.Bands {
		if b.To > b.From || b.From > last || b.To < max(r.Below, Violet) {
			return fmt.Errorf(wrong+" has a band at %s after %d", ErrSpectra, r.Key(), b, last)
		}
		last = b.To
	}
	return nil
}
