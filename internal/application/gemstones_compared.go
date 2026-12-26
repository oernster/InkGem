package application

import (
	"slices"
	"strings"

	"inkgem/internal/domain/gems"
)

// BesideCell is what is told of one stone in a row; Short is that in fewer words. Under it
// stands that there are two of the figure and whose it is where that is not the stone
// (FR-025).
type BesideCell struct{ Text, Short, Under string }

// BesideRow is one figure of each stone side by side. Note is the condition it holds under.
type BesideRow struct {
	Name, Note string
	Cells      []BesideCell
}

// BesidePage is two to four gemstones side by side (FR-026).
type BesidePage struct {
	Of   []GemstoneTile
	Rows []BesideRow
	// Asks is the question that a tap on one of them answers; empty where it opens the
	// stone. More and Fewer say that one can be added and one taken away.
	Asks        string
	More, Fewer bool
}

// TheBeside is that page.
func (d *Desk) TheBeside() BesidePage {
	at := &d.page.Gemstones
	ids := at.beside()
	page := BesidePage{More: len(ids) < gems.MostBeside, Fewer: len(ids) > gems.FewestBeside}
	switch at.View {
	case WhichChanges:
		page.Asks = "Which one gives way? Tap it."
	case WhichGoes:
		page.Asks = "Which one goes? Tap it."
	}
	for _, id := range ids {
		page.Of = append(page.Of, d.gemstoneTile(d.Stones.Stone(id)))
	}
	for _, r := range d.Stones.Compare(ids...) {
		row := BesideRow{Name: r.Name}
		for f, note := range conditions {
			if f.String() == r.Name {
				row.Note = note
			}
		}
		for _, told := range r.Cells {
			text, several := strings.CutPrefix(told.Text, severalIndices+", ")
			cell := BesideCell{Text: text, Short: inShort(text), Under: ofMineral(told.Of)}
			switch {
			case several && cell.Under != "":
				cell.Under = "two, " + cell.Under
			case several:
				cell.Under = severalIndices
			}
			row.Cells = append(row.Cells, cell)
		}
		page.Rows = append(page.Rows, row)
	}
	return page
}

// TapBeside answers a tap on the one in place i: it goes, gives way to one to be picked or
// opens its own page.
func (d *Desk) TapBeside(i int) {
	at := &d.page.Gemstones
	ids := at.beside()
	switch at.View {
	case WhichChanges:
		at.Place, at.View = i, PickGemstone
	case WhichGoes:
		at.setBeside(slices.Delete(ids, i, i+1))
		at.View = SideBySide
	default:
		d.OpenGemstone(ids[i])
	}
}

// AddBeside asks for one more; Pick puts the gemstone in place i of the atlas's stones where
// one was asked for.
func (d *Desk) AddBeside() {
	at := &d.page.Gemstones
	at.Place, at.View = len(at.beside()), PickGemstone
}

func (d *Desk) Pick(i int) {
	at := &d.page.Gemstones
	at.Beside[min(at.Place, gems.MostBeside-1)], at.View = d.Stones.Stones[i].ID, SideBySide
}
