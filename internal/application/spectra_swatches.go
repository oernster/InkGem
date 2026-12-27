package application

import (
	"slices"
	"strings"
	"unicode"

	"remarkablepro-common/domain/hues"
)

// Swatch is a colour in its source's words with the nearest the panel has to it, side by side
// where the words name more than one.
type Swatch struct {
	Words string
	Tints []Tint
}

// Tint is one pure hue, neither White nor Grey; Pale is one with little of it and Dark one with
// black in it.
type Tint struct {
	Hue                     hues.Hue
	White, Grey, Pale, Dark bool
}

// huesNamed are the words for a colour, each with the hue nearest to it.
var huesNamed = map[string]hues.Hue{
	"red": hues.Red, "reddish": hues.Red, "burgundy": hues.Red, "pink": hues.Red, "rose": hues.Red,
	"orange": hues.Orange, "brown": hues.Orange, "brownish": hues.Orange, "amber": hues.Orange, "tan": hues.Orange,
	"yellow": hues.Yellow, "yellowish": hues.Yellow, "green": hues.Green, "greenish": hues.Green,
	"blue": hues.Blue, "bluish": hues.Blue, "indigo": hues.Blue,
	"violet": hues.Purple, "purple": hues.Purple, "purplish": hues.Purple, "lavender": hues.Purple,
}

// The words for none or for grey and those that make a colour pale or dark: said of it, else
// meant by its name.
var (
	noColour  = []string{"colourless", "colorless", "clear", "white"}
	greyNamed = []string{"grey", "gray", "greyish"}
	saidPale  = []string{"pale", "light", "nearly"}
	saidDark  = []string{"dark", "deep", "smoky"}
	meantPale = []string{"pink", "rose", "lavender"}
	meantDark = []string{"brown", "brownish", "burgundy", "indigo", "tan"}
)

// swatchOf is a colour as it is drawn. Words parted by a comma, a stroke, "to" or "or" are pale
// or dark apart from each other.
func swatchOf(words string) Swatch {
	out := Swatch{Words: words}
	add := func(t Tint) {
		if !slices.Contains(out.Tints, t) {
			out.Tints = append(out.Tints, t)
		}
	}
	for _, part := range partsOf(words) {
		has := func(any []string) bool {
			return slices.ContainsFunc(part, func(w string) bool { return slices.Contains(any, w) })
		}
		pale, dark := has(saidPale), has(saidDark)
		if !pale && !dark {
			pale, dark = has(meantPale), has(meantDark)
		}
		whitish := len(part) > 1 && slices.Contains(part, "white") // yellowish white is a pale yellow
		for _, w := range part {
			hue, coloured := huesNamed[w]
			switch {
			case coloured:
				add(Tint{Hue: hue, Pale: pale || whitish, Dark: dark && !pale})
			case slices.Contains(greyNamed, w):
				add(Tint{Grey: true, Pale: pale, Dark: dark && !pale})
			case slices.Contains(noColour, w) && !whitish:
				add(Tint{White: true})
			}
		}
	}
	return out
}

func partsOf(words string) [][]string {
	parts := [][]string{nil}
	for _, w := range strings.FieldsFunc(strings.NewReplacer(",", " or ", "/", " or ").Replace(strings.ToLower(words)), func(r rune) bool { return !unicode.IsLetter(r) }) {
		if w == "or" || w == "to" {
			parts = append(parts, nil)
			continue
		}
		parts[len(parts)-1] = append(parts[len(parts)-1], w)
	}
	return parts
}

func swatches(of []string) (out []Swatch) {
	for _, words := range of {
		out = append(out, swatchOf(words))
	}
	return out
}
