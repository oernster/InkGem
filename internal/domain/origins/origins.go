// Package origins is where the sources say gemstones are found and how they form: the places
// with their positions, the countries, the ways and what each of them rests on. It imports
// the standard library and the shared map alone.
package origins

import (
	"errors"
	"fmt"
	"slices"

	"remarkablepro-common/domain/geography"
)

// ErrOrigins is something the atlas may not say: a place with no position, for one.
var ErrOrigins = errors.New("not to be put on a map")

// Told is what a source says in one sentence: that of an article at a revision or a fact of an
// Item of Wikidata by its Property, of which Value is the other end.
type Told struct {
	Text     string
	Article  string `json:",omitzero"`
	Revision int64  `json:",omitzero"`
	Item     string `json:",omitzero"`
	Property string `json:",omitzero"`
	Value    string `json:",omitzero"`
	// Formed is one that says how the stone formed at the place it is told of.
	Formed bool `json:",omitzero"`
}

// Fact says that it is Wikidata's.
func (t Told) Fact() bool { return t.Item != "" }

// Who gives a place its position.
const (
	Wikipedia = "Wikipedia"
	Wikidata  = "Wikidata"
)

// Place is a named place on the map. Key stays what it is, for the pages kept.
type Place struct {
	Key, Name, Country string
	// At is nil where no source gives a position; New refuses such a place.
	At *geography.Place
	// By gives the position: Wikipedia on the page Page or Wikidata in Item.
	By         string
	Page, Item string `json:",omitzero"`
}

// Found is a place a stone is named for with what says so.
type Found struct {
	Place string // its key
	Told  []Told
}

// Land is a country a stone is named for, as Told says.
type Land struct {
	Country string
	Told    Told
}

// Formed is a sentence on how a stone forms with the signs of the Ways it names.
type Formed struct {
	Told
	Ways string
}

// Stone is what is told of one gemstone, by its ID among them. FormsOf is the ID of the
// mineral it is of where only the article on that says how it forms.
type Stone struct {
	ID      string
	Found   []Found  `json:",omitempty"`
	Lands   []Land   `json:",omitempty"`
	Forms   []Formed `json:",omitempty"`
	FormsOf string   `json:",omitzero"`
}

// Any says whether anything is told of it: a place, a country or how it forms.
func (s *Stone) Any() bool { return len(s.Found) > 0 || len(s.Lands) > 0 || len(s.Forms) > 0 }

// Country is one on the map by its name.
type Country struct {
	Name string
	geography.Land
}

// Map is the borders of every country.
type Map struct {
	Rings     geography.Rings
	Countries []Country
}

// Country is the one with a name; nil for none.
func (m *Map) Country(name string) *Country {
	i := slices.IndexFunc(m.Countries, func(c Country) bool { return c.Name == name })
	if i < 0 {
		return nil
	}
	return &m.Countries[i]
}

// Atlas is every place, every gemstone and the map they are shown on.
type Atlas struct {
	Places []Place
	Stones []Stone
	Map    *Map

	place, stone map[string]int
	at           [][]int // the stones named for each place, by its number
}

// New is the atlas of some places in the order of their names and of some stones in theirs. It
// refuses a place that has no position, that lies outside its country or that nothing is told
// of and whatever rests on no source.
func New(places []Place, stones []Stone, on *Map) (*Atlas, error) {
	a := &Atlas{Places: places, Stones: stones, Map: on, place: map[string]int{}, stone: map[string]int{}, at: make([][]int, len(places))}
	for i, p := range places {
		if err := on.holds(p); err != nil {
			return nil, err
		}
		if _, twice := a.place[p.Key]; twice {
			return nil, fmt.Errorf("%w: two places are %q", ErrOrigins, p.Key)
		}
		a.place[p.Key] = i
	}
	for i, s := range stones {
		a.stone[s.ID] = i
		if err := a.told(i, s); err != nil {
			return nil, fmt.Errorf("%s: %w", s.ID, err)
		}
	}
	for i, of := range a.at {
		if len(of) == 0 {
			return nil, fmt.Errorf("%w: nothing is told of %s", ErrOrigins, places[i].Name)
		}
	}
	return a, nil
}

const (
	farEast, farNorth = 180, 90
	// coast is how many degrees outside the border drawn a place may lie: an island too small
	// for the map does, as does a gulf between two countries.
	coast = 0.7
)

// holds refuses a place that may not stand on the map.
func (m *Map) holds(p Place) error {
	switch {
	case p.At == nil:
		return fmt.Errorf("%w: no source gives %s a position", ErrOrigins, p.Name)
	case p.At.Lon < -farEast || p.At.Lon > farEast || p.At.Lat < -farNorth || p.At.Lat > farNorth || *p.At == geography.Place{}:
		return fmt.Errorf("%w: %s at %v", ErrOrigins, p.Name, *p.At)
	case p.By == Wikipedia && p.Page == "" || p.By == Wikidata && p.Item == "" || p.By != Wikipedia && p.By != Wikidata:
		return fmt.Errorf("%w: who says where %s is", ErrOrigins, p.Name)
	}
	c := m.Country(p.Country)
	if c == nil {
		return fmt.Errorf("%w: %s is in %q", ErrOrigins, p.Name, p.Country)
	}
	x, y := p.At.Units()
	const reach = coast * geography.UnitsPerDegree
	if !m.Rings.Meets(c.Land, geography.Box{West: x - reach, South: y - reach, East: x + reach, North: y + reach}) {
		return fmt.Errorf("%w: %s lies outside %s", ErrOrigins, p.Name, p.Country)
	}
	return nil
}

// told refuses what is told of the stone in place i and rests on nothing; it notes the places.
func (a *Atlas) told(i int, s Stone) error {
	for _, f := range s.Found {
		at, has := a.place[f.Place]
		if !has || len(f.Told) == 0 {
			return fmt.Errorf("%w: %q has %d sources", ErrOrigins, f.Place, len(f.Told))
		}
		for _, t := range f.Told {
			if err := t.rests(); err != nil {
				return err
			}
		}
		a.at[at] = append(a.at[at], i)
	}
	for _, l := range s.Lands {
		if a.Map.Country(l.Country) == nil {
			return fmt.Errorf("%w: no country is %q", ErrOrigins, l.Country)
		}
		if err := l.Told.rests(); err != nil {
			return err
		}
	}
	for _, f := range s.Forms {
		if len(waysOf(f.Ways)) != len(f.Ways) || f.Ways == "" {
			return fmt.Errorf("%w: %q are no ways", ErrOrigins, f.Ways)
		}
		if err := f.rests(); err != nil {
			return err
		}
	}
	return nil
}

func (t Told) rests() error {
	if t.Text == "" || (t.Article == "" || t.Revision == 0) == (t.Item == "" || t.Property == "") {
		return fmt.Errorf("%w: %q rests on no source or on two", ErrOrigins, t.Text)
	}
	return nil
}

// Place is the one with a key; Stone what is told of the one with an ID. Each is nil for none.
func (a *Atlas) Place(key string) *Place {
	if i, has := a.place[key]; has {
		return &a.Places[i]
	}
	return nil
}

func (a *Atlas) Stone(id string) *Stone {
	if i, has := a.stone[id]; has {
		return &a.Stones[i]
	}
	return nil
}
