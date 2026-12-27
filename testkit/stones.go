package testkit

import (
	"slices"
	"sync"

	"remarkablepro-common/domain/figures"
	"remarkablepro-common/domain/ink"

	"inkgem/internal/application"
	"inkgem/internal/domain/collection"
	"inkgem/internal/domain/gems"
)

// Stones keeps a reader's own stones in memory and is what copies them too. It fails with the
// errors it is set to.
type Stones struct {
	mu            sync.Mutex
	kept          []collection.Stone
	most, writes  int
	read, written error
	refused       error
	copied        application.Copying
}

// Fail makes reading, writing and copying fail, each with its error when it has one.
func (s *Stones) Fail(read, write, copying error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.read, s.written, s.refused = read, write, copying
}

// Cabinet is what the app keeps its stones in.
func (s *Stones) Cabinet() application.Cabinet { return application.Cabinet{Stones: s, Copier: s} }

// Read answers the stones kept.
func (s *Stones) Read() ([]collection.Stone, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.kept), s.read
}

// Write keeps all unless it is told to fail.
func (s *Stones) Write(all []collection.Stone) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.writes++
	if s.written != nil {
		return s.written
	}
	s.kept = slices.Clone(all)
	for _, of := range all {
		s.most = max(s.most, of.ID)
	}
	return nil
}

// Highest is the highest number kept.
func (s *Stones) Highest() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.most
}

// Writes is how many times it was asked to keep them.
func (s *Stones) Writes() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.writes
}

// CopyPath is where it says its copies are.
const CopyPath = "/home/root/inkgem-collection.html"

// Copy keeps what it was given.
func (s *Stones) Copy(of application.Copying) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.copied = of
	return CopyPath, s.refused
}

// Copied is the last copy made.
func (s *Stones) Copied() application.Copying {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.copied
}

// Emerald is a stone with everything entered: its name by hand and where it came from typed.
func Emerald(number int) collection.Stone {
	d := func(digits int64, places int) collection.Reading {
		return collection.Reading{On: true, Value: figures.Decimal{Digits: digits, Places: places}}
	}
	return collection.Stone{
		ID: number, Name: ink.Words{Strokes: Line(0)}, From: ink.Words{Typed: "a gem fair"}, Kind: collection.Kind{ID: "emerald", Name: "Emerald"},
		Shape: collection.Octagon, Colour: gems.Green,
		Of: [collection.Figures]collection.Reading{collection.Length: d(91, 1), collection.Width: d(72, 1), collection.Depth: d(50, 1), collection.Mass: d(231, 2),
			collection.Index: d(1580, 3), collection.Second: d(1586, 3), collection.Gravity: d(272, 2)},
	}
}

// Line is a line written across a box of a stone, so far down it.
func Line(down float64) []ink.Stroke {
	const left, right, y, wide = 40, 400, 120, 4
	return []ink.Stroke{ink.Drawn(ink.Ballpoint, ink.Black, []ink.Point{{X: left, Y: y + down, W: wide}, {X: right, Y: y + down, W: wide}})}
}
