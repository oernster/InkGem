package sources

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"

	"remarkablepro-common/infrastructure/wikibox"

	"inkgem/internal/domain/gems"
)

// What stops the gemstones being made (FR-029).
var (
	// ErrContradiction is a figure that another contradicts, with no ruling on it.
	ErrContradiction = errors.New("a contradiction with no ruling")
	// ErrRuling is a ruling that nothing asks for or that shows what no source says.
	ErrRuling = errors.New("a ruling that does not stand")
)

// Ruling says what is shown of a field of a box that contradicts itself or another
// source or that is written as no reader could take it.
type Ruling struct {
	Page, Field string
	// Shows is what is shown in its place, in the box's own way of writing; nothing
	// where nothing settles it.
	Shows string `json:",omitempty"`
	// Left says what was left out and why, for the reader of the atlas; Why is for
	// the reader of the ruling.
	Left string `json:",omitempty"`
	Why  string
	// Against is the evidence where the box alone does not show the contradiction.
	Against *Quote `json:",omitempty"`
	// Stands is set where both are right and Why says how: what is shown is left as
	// its box has it.
	Stands bool `json:",omitempty"`
	// Wording is set where the box says the same in other words.
	Wording bool `json:",omitempty"`
}

// Quote is what a page says in some sentences or in a field of its box, what a
// measured record gives or the index of a stone in Herbert Smith's table.
type Quote struct {
	From   string   `json:",omitempty"`
	Field  string   `json:",omitempty"`
	Record string   `json:",omitempty"`
	Smith  string   `json:",omitempty"`
	Says   []string `json:",omitempty"`
}

type rulings []Ruling

func (all rulings) of(page, field string) *Ruling {
	for i := range all {
		if all[i].Page == page && all[i].Field == field {
			return &all[i]
		}
	}
	return nil
}

// How far a figure may be from another before the two contradict one another.
const (
	// rounded is what the rounding of two indices can add to the gap between them.
	rounded = 0.0021
	// indexApart and gravityApart are how far a variety may lie outside its mineral,
	// the second as a share of it.
	indexApart   = 0.03
	gravityApart = 0.04
	// recordApart is how far an index may be from a measured one.
	recordApart = 0.03
	// both is a stone's indices where it has two.
	both = 2
	// indexSpread is the most that one index may range over.
	indexSpread = 0.3
)

// clash is a contradiction in a field of a page.
type clash struct{ page, field, says string }

// clashes are the contradictions within one box.
func (b box) clashes() (out []clash) {
	found := func(field, says string, more ...any) {
		out = append(out, clash{b.page, field, fmt.Sprintf(says, more...)})
	}
	index, gap := b.figures[gems.Index], b.figures[gems.Birefringence]
	of := map[gems.Ray]gems.Range{}
	for _, r := range index.Ranges {
		if of[r.Ray] == (gems.Range{}) {
			of[r.Ray] = r
		}
		if r.High.Float()-r.Low.Float() > indexSpread {
			found("refractive", "one index ranges over %s", r)
		}
	}
	o, isO := of[gems.Ordinary]
	e, isE := of[gems.Extraordinary]
	if isO && isE {
		slower := positive
		if o.Low.Float()+o.High.Float() > e.Low.Float()+e.High.Float() {
			slower = negative
		}
		if b.axes == 1 && b.sign != "" && b.sign != slower {
			found("refractive", "the ordinary index %s and the extraordinary %s against the sign %s", o, e, b.sign)
		}
	}
	_, three := of[gems.Greatest]
	if b.axes == 2 && (isO || isE) || b.axes == 1 && three {
		found("refractive", "the names of the rays are not those of a stone with %d axes", b.axes)
	}
	if span, known := gap.Span(); known {
		least, most, two := apart(index)
		if two && (span.Low.Float() > most+rounded || span.High.Float() < least-rounded) {
			found("birefringence", "%s, where the indices lie %.3f to %.3f apart", span, least, most)
		}
	}
	system := b.system()
	if m := listedIn.FindAllStringSubmatch(b.text, -1); len(m) == 1 {
		if n := numbered.FindAllStringSubmatch(b.words[gems.SpaceGroup].Text, -1); len(n) == 1 && n[0][1] != m[0][1] {
			found("symmetry", "No. %s, where its article is listed under %s", n[0][1], m[0][1])
		}
	}
	if axes, is := axesOf[system]; is && b.rays != gems.Untold && (b.rays == gems.One) != (axes == 0) || is && b.axes > 0 && b.axes != axes {
		found("opticalprop", "%q in a %s crystal", b.words[gems.Optics].Text, system)
	}
	return out
}

// listedIn is the list of the minerals in a space group that an article stands in,
// numbered the number a box gives for it.
var (
	listedIn = regexp.MustCompile(`\[\[Category:Minerals in space group (\d+)`)
	numbered = regexp.MustCompile(`(?i)no\. (\d+)`)
)

// axesOf are how many optic axes a crystal of each system has.
var axesOf = map[string]int{cubic: 0, "tetragonal": 1, "trigonal": 1, "hexagonal": 1, "orthorhombic": 2, "monoclinic": 2, "triclinic": 2}

// apart is how near and how far the outermost of a stone's indices may lie, where
// there is more than one: they may have no names.
func apart(index gems.Figure) (least, most float64, two bool) {
	all := slices.DeleteFunc(slices.Clone(index.Ranges), func(r gems.Range) bool { return r.Ray == gems.AnyRay && r.Note != "" })
	if len(all) < both {
		return 0, 0, false
	}
	middle := func(r gems.Range) float64 { return r.Low.Float() + r.High.Float() }
	slices.SortFunc(all, func(a, b gems.Range) int { return cmp.Compare(middle(a), middle(b)) })
	low, high := all[0], all[len(all)-1]
	return max(0, high.Low.Float()-low.High.Float()), high.High.Float() - low.Low.Float(), true
}

// within are the contradictions between a variety and its mineral.
func (b box) within(of box) (out []clash) {
	for _, t := range []struct {
		field string
		of    gems.Field
		apart func(end float64) float64
	}{{"refractive", gems.Index, func(float64) float64 { return indexApart }}, {"gravity", gems.Gravity, func(end float64) float64 { return end * gravityApart }}} {
		own, has := b.figures[t.of].Span()
		low, high := math.Inf(1), math.Inf(-1)
		for _, c := range of.figures[t.of].Cases() {
			low, high = min(low, c.Low.Float()), max(high, c.High.Float())
		}
		if has && low <= high && (own.Low.Float() < low-t.apart(low) || own.High.Float() > high+t.apart(high)) {
			out = append(out, clash{b.page, t.field, fmt.Sprintf("%s, where %s has %g to %g", own, of.page, low, high)})
		}
	}
	if own, up := b.system(), of.system(); own != "" && up != "" && own != up && !strings.Contains(strings.ToLower(of.words[gems.System].Text), own) {
		out = append(out, clash{b.page, "system", fmt.Sprintf("%s, where %s is %s", own, of.page, up)})
	}
	return out
}

// Record is an index of a stone measured at the wavelength of sodium's light, from
// a file of the refractiveindex.info database.
type Record struct {
	Page, File string
	Ray        string `json:",omitempty"`
	Index      float64
	// Dispersion is the gap between its indices at the lines B and G, where it is
	// taken for the stone's.
	Dispersion string `json:",omitempty"`
}

var rayOf = map[string]gems.Ray{"o": gems.Ordinary, "e": gems.Extraordinary}

// against are the contradictions between a box and what was measured.
func (b box) against(all []Record) (out []clash) {
	for _, r := range all {
		index := b.figures[gems.Index]
		if r.Page != b.page {
			continue
		}
		for _, held := range index.Ranges {
			if held.Ray != rayOf[r.Ray] && held.Ray != gems.AnyRay {
				continue
			}
			if held.Low.Float() > r.Index+recordApart || held.High.Float() < r.Index-recordApart {
				out = append(out, clash{b.page, "refractive", fmt.Sprintf("%s, where %s measures %g", held, r.File, r.Index)})
			}
		}
	}
	return out
}

var numbers = regexp.MustCompile(`\d*\.?\d+`)

// stands says whether a ruling is asked for and shows nothing its sources do not
// have. The evidence quoted from an article is held to it with its other passages.
func (r Ruling) stands(b box, clashing bool, records []Record, boxes map[string]box, smith Smith) error {
	bad := func(why string) error { return fmt.Errorf("%w: %s: %s: %s", ErrRuling, r.Page, r.Field, why) }
	raw, known := b.raw[r.Field]
	if !known {
		return bad("the box has no such field")
	}
	if r.Why == "" {
		return bad("no reason is given")
	}
	have := raw
	for _, m := range listedIn.FindAllStringSubmatch(b.text, -1) {
		have += " " + m[1]
	}
	if q := r.Against; q != nil {
		have += " " + strings.Join(q.Says, " ")
		switch {
		case q.Field != "" && !strings.Contains(boxes[q.From].raw[q.Field], strings.Join(q.Says, " ")):
			return bad("the box of " + q.From + " does not say so")
		case q.Record != "" && !slices.ContainsFunc(records, func(m Record) bool { return m.File == q.Record && m.Page == r.Page }):
			return bad("no such record")
		case q.Smith != "" && smith.Index[q.Smith] == "":
			return bad("no such stone in Herbert Smith's table")
		}
	}
	if r.Against != nil {
		have += " " + smith.Index[r.Against.Smith]
	}
	if !clashing && r.Against == nil && !r.Wording {
		return bad("nothing contradicts it")
	}
	for _, n := range numbers.FindAllString(onLine(r.Shows), -1) {
		if !strings.Contains(onLine(have), n) && !strings.Contains(onLine(have), strings.TrimPrefix(n, "0")) {
			return bad("no source says " + n)
		}
	}
	return nil
}

func onLine(s string) string {
	return strings.Map(func(r rune) rune {
		if at := strings.IndexRune(lowerFigures, r); at >= 0 {
			return rune('0' + at/len("₀"))
		}
		return r
	}, wikibox.Spaced(s))
}

const lowerFigures = "₀₁₂₃₄₅₆₇₈₉"
