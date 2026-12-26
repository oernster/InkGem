package theme

import (
	"image/color"
	"slices"
	"testing"

	"remarkablepro-common/domain/hues"
)

// NFR-COLOUR-001: the light of one drawing is in pure hues, each its own; every colour seen
// has the hue of its name.
func TestTheColoursOfLight(t *testing.T) {
	t.Parallel()
	for what, of := range map[string][]color.RGBA{"polarised": {Black, InPage, AcrossPage}, "each colour": {Lit, GreenLight, VioletLight}, "a few rays": {Lit, Ray}} {
		for i, c := range of {
			if slices.Contains(of[:i], c) || c != Black && !slices.Contains(Hues, c) {
				t.Errorf("%s: %v is no pure hue of its own", what, c)
			}
		}
	}
	for _, b := range hues.Bands() {
		if Hue(b.Hue) != map[hues.Hue]color.RGBA{hues.Red: Hues[0], hues.Orange: Hues[1], hues.Yellow: Hues[2], hues.Green: Hues[3], hues.Cyan: Hues[4], hues.Blue: Hues[5], hues.Purple: Hues[6]}[b.Hue] {
			t.Errorf("hue %d is %v", b.Hue, Hue(b.Hue))
		}
	}
}
