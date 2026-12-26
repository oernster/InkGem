package theme

import (
	"slices"
	"testing"

	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/identify"
)

// NFR-COLOUR-001: a colour of a stone is shown as a pure hue of its own or by its name
// alone; each answer has the colour it is drawn in on the front page.
func TestTheColoursOfWhatFits(t *testing.T) {
	t.Parallel()
	seen := map[any]bool{}
	for c := range gems.Colours {
		look, ok := Look(c)
		if !ok {
			continue
		}
		if seen[look] || look != Black && !slices.Contains(Hues, look) {
			t.Errorf("%s is %v", c, look)
		}
		seen[look] = true
	}
	if _, ok := Look(gems.Pink); ok || len(seen) != len(looks) {
		t.Errorf("%d hues are shown", len(seen))
	}
	if Says[identify.Fits] != Fits || Says[identify.Conflicts] != Conflicts || Says[identify.NotKnown] != Unknown {
		t.Errorf("the answers are drawn in %v", Says)
	}
}
