package origins

import "strings"

// Way is one of the nine ways gemstones form.
type Way uint8

// The ways from the deepest up, with the one that is made last (FR-103). Pages kept have their
// numbers.
const (
	InMantle Way = iota
	InIgneous
	InPegmatite
	FromHotWater
	InMetamorphic
	ByWeather
	ByLife
	ByMeteorite
	ByPeople
	Ways
)

// ways have the sign the sources' list gives each and its name.
var ways = [Ways]struct {
	sign byte
	name string
}{
	InMantle: {'N', "In the mantle"}, InIgneous: {'M', "In igneous rock"}, InPegmatite: {'P', "In pegmatite"},
	FromHotWater: {'H', "From hot water"}, InMetamorphic: {'T', "In metamorphic rock"}, ByWeather: {'W', "By weather and sediment"},
	ByLife: {'O', "By living things"}, ByMeteorite: {'I', "By meteorite"}, ByPeople: {'L', "Made by people"},
}

func (w Way) String() string { return ways[w].name }

// waysOf are the ways that signs stand for, each once, in their own order.
func waysOf(signs string) (out []Way) {
	for w := range Ways {
		if strings.IndexByte(signs, ways[w].sign) >= 0 {
			out = append(out, w)
		}
	}
	return out
}

// Ways are those a stone forms in; none where no source says.
func (s *Stone) Ways() []Way {
	var signs strings.Builder
	for _, f := range s.Forms {
		signs.WriteString(f.Ways)
	}
	return waysOf(signs.String())
}

// By are the sentences that put a stone in a way.
func (s *Stone) By(w Way) (out []Told) {
	for _, f := range s.Forms {
		if strings.IndexByte(f.Ways, ways[w].sign) >= 0 {
			out = append(out, f.Told)
		}
	}
	return out
}

// Formed are the gemstones of a way, in the atlas's order.
func (a *Atlas) Formed(w Way) (out []*Stone) {
	for i := range a.Stones {
		if s := &a.Stones[i]; len(s.By(w)) > 0 {
			out = append(out, s)
		}
	}
	return out
}
