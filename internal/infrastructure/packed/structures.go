package packed

import (
	_ "embed" // the structures
	"encoding/json"
	"errors"
	"fmt"

	"inkgem/internal/domain/crystals"
)

// StructuresFile holds the structures, in the folder data beside this file.
const StructuresFile = "structures.json"

//go:embed data/structures.json
var structuresBuiltIn []byte

// ErrStructures is a file that does not hold the structures of this atlas.
var ErrStructures = errors.New("not the structures of this atlas")

// More than there is of anything in the file, which is read as if it were not built in.
const (
	mostStructureBytes = 1 << 20
	mostStructures     = 200
	mostAtoms          = 500 // of a cell
	mostCells          = 8   // drawn at once
	mostJoined         = 20  // pairs of elements
)

// Structures are the structures built in. A failure is a build defect.
func Structures() (crystals.Atlas, error) { return ReadStructures(structuresBuiltIn) }

// EncodeStructures writes them; what could not be read back is refused.
func EncodeStructures(all crystals.Atlas) ([]byte, error) {
	raw, err := json.Marshal(all)
	if err != nil {
		return nil, err
	}
	raw = append(raw, '\n')
	_, err = ReadStructures(raw)
	return raw, err
}

// ReadStructures reads what EncodeStructures wrote.
func ReadStructures(raw []byte) (all crystals.Atlas, err error) {
	if len(raw) > mostStructureBytes {
		return all, fmt.Errorf("%w: %d bytes", ErrStructures, len(raw))
	}
	if err := json.Unmarshal(raw, &all); err != nil {
		return crystals.Atlas{}, fmt.Errorf("%w: %w", ErrStructures, err)
	}
	if n := len(all.Structures); n == 0 || n > mostStructures {
		return crystals.Atlas{}, fmt.Errorf("%w: %d structures", ErrStructures, n)
	}
	for _, s := range all.Structures {
		cells := 1
		for _, n := range s.Several {
			cells *= min(max(n, 0), mostCells+1)
		}
		if len(s.Cell.Atoms) > mostAtoms || len(s.Pairs) > mostJoined || cells < 1 || cells > mostCells+1 {
			return crystals.Atlas{}, fmt.Errorf("%w: %s has %d atoms, %d pairs and %v cells", ErrStructures, s.Name, len(s.Cell.Atoms), len(s.Pairs), s.Several)
		}
	}
	if err := all.Check(); err != nil {
		return crystals.Atlas{}, fmt.Errorf("%w: %w", ErrStructures, err)
	}
	return all, nil
}
