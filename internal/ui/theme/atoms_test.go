package theme

import (
	"image/color"
	"slices"
	"testing"

	shared "remarkablepro-common/ui/theme"
)

// NFR-COLOUR-001: an atom is drawn in a hue that the panel shows as it is.
func TestAnAtomsColourIsAPureHue(t *testing.T) {
	t.Parallel()
	pure := []color.RGBA{shared.Red, shared.Orange, shared.Yellow, shared.Green, shared.Cyan, shared.Blue, shared.Purple, shared.Black, shared.White}
	for symbol, col := range atoms {
		if !slices.Contains(pure, col) {
			t.Errorf("%s is %v", symbol, col)
		}
	}
	if _, ok := Atom("Xx"); ok {
		t.Error("an element there is not has a colour")
	}
}
