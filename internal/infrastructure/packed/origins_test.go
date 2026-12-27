package packed

import (
	"bytes"
	"errors"
	"testing"

	"inkgem/internal/domain/origins"
)

// FR-081: every place built in has a position within the country it is said to be in; every
// gemstone is one of the origins.
func TestTheOriginsBuiltIn(t *testing.T) {
	t.Parallel()
	all, err := Origins()
	if err != nil {
		t.Fatal(err)
	}
	stones, err := Gems()
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range stones.Gemstones() {
		if all.Stone(s.ID) == nil {
			t.Errorf("nothing is held of %s", s.ID)
		}
	}
	if len(all.Stones) != len(stones.Gemstones()) {
		t.Errorf("%d gemstones, not %d", len(all.Stones), len(stones.Gemstones()))
	}
	for i := range all.Places {
		if all.Places[i].At == nil {
			t.Errorf("%s has no position", all.Places[i].Name)
		}
	}
}

// FR-081: what is written is what is read; a place whose source gives no position is never
// written and never read.
func TestOriginsAreWrittenAndRead(t *testing.T) {
	t.Parallel()
	all, err := Origins()
	if err != nil {
		t.Fatal(err)
	}
	raw, borders, err := EncodeOrigins(all.Places, all.Stones, all.Map)
	if err != nil || !bytes.Equal(raw, originsBuiltIn) || !bytes.Equal(borders, bordersBuiltIn) {
		t.Errorf("written otherwise than it was read: %v", err)
	}
	unplaced := append([]origins.Place{}, all.Places...)
	unplaced[0].At = nil
	if _, _, err := EncodeOrigins(unplaced, all.Stones, all.Map); !errors.Is(err, origins.ErrOrigins) {
		t.Errorf("a place without a position: %v", err)
	}
	at := bytes.Replace(raw, []byte(`"At":{`), []byte(`"Was":{`), 1)
	for name, of := range map[string][2][]byte{
		"a place without a position": {at, borders},
		"no words":                   {[]byte("{"), borders},
		"no places":                  {[]byte("{}"), borders},
		"too many":                   {make([]byte, mostOriginBytes+1), borders},
		"no map":                     {raw, nil},
		"half a map":                 {raw, borders[:len(borders)/2]},
	} {
		if got, err := ReadOrigins(of[0], of[1]); !errors.Is(err, ErrOrigins) || got != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
