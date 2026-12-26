package gems

import (
	"slices"
	"strings"
)

// Colour is one a stone may have, as the reader sees it.
type Colour uint8

// The colours; Unset where the reader names none.
const (
	Unset Colour = iota
	Red
	Orange
	Yellow
	Green
	Blue
	Violet
	Pink
	Brown
	Black
	White
	Colourless
	Colours
)

var colours = [Colours]string{"not set", "red", "orange", "yellow", "green", "blue", "violet", "pink", "brown", "black", "white", "colourless"}

// String is the colour's name.
func (c Colour) String() string { return colours[c] }

// called are the other words for a colour that sources use.
var called = map[string]Colour{
	"bluish": Blue, "whitish": White, "orangish": Orange, "purplish": Violet, "reddish": Red,
	"purple": Violet, "lilac": Violet, "lavender": Violet, "mauve": Violet, "indigo": Blue, "azure": Blue, "azurite": Unset,
	"rose": Pink, "peach": Pink, "salmon": Pink, "raspberry": Red, "cherry": Red, "ruby": Red, "gold": Yellow, "golden": Yellow, "honey": Yellow, "lemon": Yellow,
	"emerald": Green, "olive": Green, "lime": Green, "copper": Brown, "cinnamon": Brown, "colorless": Colourless, "colourless": Colourless, "tan": Brown, "clear": Colourless,
}

// ending are what a source adds to a colour: reddish, greeny, pinks.
var ending = []string{"dish", "nish", "ish", "y", "s"}

// thin are the words for a slice or light passed through one, whose colour is not
// the stone's.
var thin = []string{"thin section", "transmitted light", "incandescent light"}

// Named are the colours some words name, in the order of the list. What is said of
// a thin slice of the stone is passed over.
func Named(text string) (out []Colour) {
	for _, part := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return r == ';' || r == '.' }) {
		cut := len(part)
		for _, t := range thin {
			if at := strings.Index(part, t); at >= 0 {
				cut = min(cut, max(0, strings.LastIndexAny(part[:at], ",:")))
			}
		}
		for _, w := range strings.FieldsFunc(part[:cut], func(r rune) bool { return r < 'a' || r > 'z' }) {
			if c := colourOf(w); c != Unset && !slices.Contains(out, c) {
				out = append(out, c)
			}
		}
	}
	slices.Sort(out)
	return out
}

func colourOf(word string) Colour {
	if c, has := called[word]; has {
		return c
	}
	for _, end := range append([]string{""}, ending...) {
		if c := slices.Index(colours[:], strings.TrimSuffix(word, end)); c > 0 {
			return Colour(c)
		}
	}
	return Unset
}
