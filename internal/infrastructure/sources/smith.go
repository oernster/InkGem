package sources

import (
	"fmt"
	"regexp"
	"strings"
)

// Smith is what is read of the tables at the end of G. F. Herbert Smith's
// Gem-Stones and Their Distinctive Characters (third edition, 1919), by the names
// it gives: the indices of Table III and the dispersions of Table IV, between the
// lines B and G.
type Smith struct{ Index, Dispersion map[string]string }

// A line of a table: a name and its figures with their points raised.
var (
	indexLine      = regexp.MustCompile(`(?m)^  ([A-Z][A-Za-z ()]*?) +(\d)\x{b7}(\d+)(?: +(\d)\x{b7}(\d+))?\r?$`)
	dispersionLine = regexp.MustCompile(`(?m)^  ([A-Z][A-Za-z ()]*?) +\x{b7}(\d{3})\r?$`)
)

// The heads of the tables and what follows them.
const (
	smithIndices = "_Refractive Indices of Gem-Stones_"
	smithSpreads = "_Colour-Dispersion of Gem-Stones_"
	tableEnds    = "TABLE "
)

// ReadSmith reads the two tables.
func ReadSmith(book string) (Smith, error) {
	out := Smith{Index: map[string]string{}, Dispersion: map[string]string{}}
	for _, m := range indexLine.FindAllStringSubmatch(table(book, smithIndices), -1) {
		out.Index[m[1]] = m[2] + "." + m[3]
		if m[4] != "" {
			out.Index[m[1]] += " to " + m[4] + "." + m[5]
		}
	}
	for _, m := range dispersionLine.FindAllStringSubmatch(table(book, smithSpreads), -1) {
		if out.Dispersion[m[1]] != "" {
			return Smith{}, fmt.Errorf("%w: %s stands twice in Herbert Smith's table", ErrSource, m[1])
		}
		out.Dispersion[m[1]] = "0." + m[2]
	}
	if len(out.Index) == 0 || len(out.Dispersion) == 0 {
		return Smith{}, fmt.Errorf("%w: Herbert Smith's tables are not there", ErrSource)
	}
	return out, nil
}

func table(book, head string) string {
	_, from, _ := strings.Cut(book, head)
	from, _, _ = strings.Cut(from, tableEnds)
	return from
}
