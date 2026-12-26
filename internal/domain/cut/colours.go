package cut

import "inkgem/internal/domain/optics"

// Green is the light between the lines B and G that a ray is shown in beside them.
const Green optics.Nanometres = 530

// Coloured is a ray in light of one colour. Held is false where the stone's record does not
// reach that colour: nothing is then drawn of it. Leaves is the angle from straight up at
// which it goes out where Fan compares the colours.
type Coloured struct {
	At     optics.Nanometres
	Held   bool
	Index  float64
	Path   Path
	Leaves optics.Degrees
}

// Fan is one ray in red, green and violet light, each at its own index (FR-054). Meeting is
// the one where the most light goes out of those at which every colour held goes out after
// the same sides; it is 0 where there is none, as the colours then part inside the stone.
type Fan struct {
	Of      []Coloured
	Meeting int
}

// Colours follows a ray in each colour through a stone of a record.
func (s Settings) Colours(of *optics.Record, across float64) (fan Fan) {
	var goes [][]Piece // by the times they met the inside; power 0 where nothing goes out
	for _, at := range []optics.Nanometres{optics.LineB, Green, optics.LineG} {
		one := Coloured{At: at}
		if one.Index, one.Held = of.Index(at); one.Held {
			one.Path = s.Path(one.Index, across)
			goes = append(goes, one.Path.out())
		}
		fan.Of = append(fan.Of, one)
	}
	if len(goes) == 0 {
		return fan
	}
	most := 0.0
	for i, first := range goes[0] {
		least := first.Power
		for _, other := range goes[1:] {
			if i >= len(other) || other[i].Side != first.Side {
				least = -1
				break
			}
			least = min(least, other[i].Power)
		}
		if least < 0 {
			break // the colours have met different sides and are no longer one ray
		}
		if least > most {
			most, fan.Meeting = least, i+1
		}
	}
	if fan.Meeting == 0 {
		return fan
	}
	next := 0
	for i := range fan.Of {
		if fan.Of[i].Held {
			fan.Of[i].Leaves = goes[next][fan.Meeting-1].Angle()
			next++
		}
	}
	return fan
}

// out is the piece that leaves at each meeting with the inside; one with the side alone
// and no power where all of the light is thrown back.
func (p *Path) out() (at []Piece) {
	for _, piece := range p.Pieces {
		switch piece.Kind {
		case Inside:
			at = append(at, Piece{Side: piece.Side})
		case Leaving:
			at[len(at)-1] = piece
		}
	}
	return at
}
