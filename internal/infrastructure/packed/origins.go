package packed

import (
	"bytes"
	_ "embed" // the places, the ways and the map
	"encoding/json"
	"errors"
	"fmt"

	"remarkablepro-common/infrastructure/packing"
	"remarkablepro-common/infrastructure/rings"

	"inkgem/internal/domain/origins"
)

// OriginsFile holds the places and what is told of the gemstones, BordersFile the map; both
// are in the folder data beside this file.
const (
	OriginsFile = "origins.json"
	BordersFile = "countries.bin"
)

//go:embed data/origins.json
var originsBuiltIn []byte

//go:embed data/countries.bin
var bordersBuiltIn []byte

// ErrOrigins is a file that does not hold the origins of this atlas.
var ErrOrigins = errors.New("not the origins of this atlas: go run ./cmd/packgem -only origins makes them")

// bordered starts the file of the map and names its format.
const bordered = "InkGem countries 1\n"

// mostOriginBytes is more than the file of the places has.
const mostOriginBytes = 4 << 20

// written is the file of the places as it is kept.
type written struct {
	Places []origins.Place
	Stones []origins.Stone
}

// Origins are those built in. A failure is a build defect.
func Origins() (*origins.Atlas, error) { return ReadOrigins(originsBuiltIn, bordersBuiltIn) }

// EncodeOrigins writes the two files; what could not be read back is refused.
func EncodeOrigins(places []origins.Place, stones []origins.Stone, on *origins.Map) (raw, borders []byte, err error) {
	var out bytes.Buffer
	to := json.NewEncoder(&out)
	to.SetEscapeHTML(false)
	if err := to.Encode(written{places, stones}); err != nil {
		return nil, nil, err
	}
	var w packing.Writer
	rings.Pack(&w, on.Rings)
	w.Count(len(on.Countries))
	for _, c := range on.Countries {
		w.Text(c.Name)
		w.List(c.Rings)
	}
	if borders, err = w.Packed(bordered); err != nil {
		return nil, nil, err
	}
	_, err = ReadOrigins(out.Bytes(), borders)
	return out.Bytes(), borders, err
}

// ReadOrigins reads what EncodeOrigins wrote. A place with no position is refused.
func ReadOrigins(raw, borders []byte) (*origins.Atlas, error) {
	on, err := readBorders(borders)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrOrigins, err)
	}
	var in written
	if len(raw) > mostOriginBytes {
		return nil, fmt.Errorf("%w: %d bytes", ErrOrigins, len(raw))
	}
	if err := json.Unmarshal(raw, &in); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrOrigins, err)
	}
	if len(in.Places) == 0 || len(in.Stones) == 0 {
		return nil, fmt.Errorf("%w: %d places and %d gemstones", ErrOrigins, len(in.Places), len(in.Stones))
	}
	all, err := origins.New(in.Places, in.Stones, on)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrOrigins, err)
	}
	return all, nil
}

func readBorders(raw []byte) (*origins.Map, error) {
	r, err := packing.Open(raw, bordered)
	if err != nil {
		return nil, err
	}
	on := &origins.Map{Rings: rings.Unpack(r)}
	on.Countries = make([]origins.Country, r.Count(r.Left()))
	for i := range on.Countries {
		on.Countries[i].Name = r.Text()
		on.Countries[i].Land = on.Rings.Land(r.List(len(on.Rings)))
	}
	return on, r.Done()
}
