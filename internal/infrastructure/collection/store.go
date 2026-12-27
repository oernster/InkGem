// Package collection keeps the reader's own stones in one file with what was written on them
// by hand and copies them as one web page (FR-083 to FR-089, FR-093, FR-094).
package collection

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"remarkablepro-common/domain/figures"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/infrastructure/statefile"
	"remarkablepro-common/infrastructure/strokes"

	"inkgem/internal/domain/collection"
	"inkgem/internal/domain/gems"
)

// format versions the file and the data within a copy.
const format = 1

var (
	// ErrDamaged refuses stones that could not have been entered.
	ErrDamaged = errors.New("not a collection")
	// ErrInTheWay refuses to write over a file that could be neither read nor moved aside.
	ErrInTheWay = errors.New("a file that could not be read is in the way")
)

// Store keeps the stones. Only the run loop uses it.
type Store struct {
	path    string
	kept    statefile.File[wire]
	highest int
	unread  bool // the file there could not be read and is there still
}

// At keeps them at path.
func At(path string) *Store { return &Store{path: path, kept: statefile.New[wire](path, format)} }

// Read answers the stones kept, none when there is no file. A file that cannot be read is
// moved aside.
func (s *Store) Read() ([]collection.Stone, error) {
	w, err := s.kept.Read()
	if err != nil {
		_, there := os.Lstat(s.path)
		s.unread = !errors.Is(there, fs.ErrNotExist)
		return nil, err
	}
	s.highest = w.Highest
	return w.stones(), nil
}

// Write keeps all in place of those before. A file that could not be read is moved aside first
// where it is there still, whether or not it could be read by now: it is never written over.
func (s *Store) Write(all []collection.Stone) error {
	if s.unread {
		if err := s.kept.SetAside(); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("%w: %w", ErrInTheWay, err)
		}
		s.unread = false
	}
	w := wired(all, s.highest)
	if err := s.kept.Write(w); err != nil {
		return err
	}
	s.highest = w.Highest
	return nil
}

// Highest is the highest number a stone was ever kept with.
func (s *Store) Highest() int { return s.highest }

// The stones as a file has them.
type (
	wire struct {
		Highest int
		Stones  []wireStone
	}
	wireStone struct {
		Number     int
		Name, From wireWords
		Kind, Said string `json:",omitempty"` // the gemstone's ID and its name
		Shape      collection.Shape
		// Each of these is left out where it was not given.
		Length, Width, Depth, Mass, Index, Second, Gravity *figures.Decimal `json:",omitempty"`
		Colour                                             gems.Colour
	}
	wireWords struct {
		Typed   string          `json:",omitempty"`
		Strokes strokes.Strokes `json:",omitempty"`
	}
)

// figures are where the figures of a stone go, in their order.
func (s *wireStone) figures() [collection.Figures]**figures.Decimal {
	return [...]**figures.Decimal{&s.Length, &s.Width, &s.Depth, &s.Mass, &s.Index, &s.Second, &s.Gravity}
}

func wired(all []collection.Stone, highest int) wire {
	w := wire{Highest: highest}
	for _, s := range all {
		one := wireStone{Number: s.ID, Name: wireWords{s.Name.Typed, s.Name.Strokes}, From: wireWords{s.From.Typed, s.From.Strokes},
			Kind: s.Kind.ID, Said: s.Kind.Name, Shape: s.Shape, Colour: s.Colour}
		for f, to := range one.figures() {
			if r := s.Of[f]; r.On {
				*to = &r.Value
			}
		}
		w.Highest = max(w.Highest, s.ID)
		w.Stones = append(w.Stones, one)
	}
	return w
}

func (w wire) stones() (all []collection.Stone) {
	for _, s := range w.Stones {
		all = append(all, s.stone())
	}
	return all
}

func (s wireStone) stone() collection.Stone {
	out := collection.Stone{ID: s.Number, Name: ink.Words{Typed: s.Name.Typed, Strokes: s.Name.Strokes}, From: ink.Words{Typed: s.From.Typed, Strokes: s.From.Strokes},
		Kind: collection.Kind{ID: s.Kind, Name: s.Said}, Shape: s.Shape, Colour: s.Colour}
	for f, of := range s.figures() {
		if d := *of; d != nil {
			out.Of[f] = collection.Reading{On: true, Value: *d}
		}
	}
	return out
}

// UnmarshalJSON reads stones, refusing any that could not have been entered and two of one
// number, so that the file they are from is set aside and not written over.
func (w *wire) UnmarshalJSON(raw []byte) error {
	type plain wire
	if err := json.Unmarshal(raw, (*plain)(w)); err != nil {
		return err
	}
	seen := map[int]bool{}
	for _, s := range w.stones() {
		if !s.Valid() || seen[s.ID] || s.ID > w.Highest {
			return fmt.Errorf("%w: stone %d", ErrDamaged, s.ID)
		}
		seen[s.ID] = true
	}
	return nil
}
