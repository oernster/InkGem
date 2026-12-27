package theme

import (
	"fmt"
	"image/color"
	"slices"
	"testing"

	"inkgem/internal/domain/faceted"
)

// NFR-COLOUR-001: whatever the atlas draws is black, white, a grey or one of the
// seven pure hues; no two parts of one drawing share one.
func TestOnlyPureHuesAndGreys(t *testing.T) {
	t.Parallel()
	pure := []string{"ff0000", "ff8000", "ffff00", "00ff00", "00ffff", "0000ff", "8000ff"}
	for what, of := range map[string][]color.RGBA{
		"the page": {White, Black, Line}, "a spectrum": Hues, "a brilliant": facets[:faceted.Step], "light in a face": append([]color.RGBA{White, Black}, Fire...), "where light is from": Fates[:], "a ranking": {Known, Reach, Line}, "a stone": {Stone, Ray}, "two rays": {Stone, Black, Ordinary, Extraordinary}, "seen twice": {Seen(0, 0), Seen(1, 0), Seen(1, 1)}, "between two polarisers": {Share(0), Share(0.5), Share(1), Ordinary, Extraordinary}, "a cell": {CornerPoint, MiddlePoint}, "what fits": {Fits, Conflicts, Unknown},
	} {
		var seen []string
		for _, c := range of {
			n := fmt.Sprintf("%02x%02x%02x", c.R, c.G, c.B)
			if grey := c.R == c.G && c.G == c.B; !grey && !slices.Contains(pure, n) || slices.Contains(seen, n) {
				t.Errorf("%s: %s is no pure hue of its own", what, n)
			}
			seen = append(seen, n)
		}
	}
	if len(Hues) != len(pure) {
		t.Errorf("a spectrum has %d hues", len(Hues))
	}
}
