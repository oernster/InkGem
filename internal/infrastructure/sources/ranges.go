// Package sources reads what the atlas is made from, each source at a recorded
// version. A form it does not know is refused rather than guessed at and a figure
// that contradicts another needs a ruling (FR-029).
package sources

import (
	"fmt"
	"regexp"
	"strings"

	"remarkablepro-common/domain/figures"
	"remarkablepro-common/infrastructure/wikibox"

	"inkgem/internal/domain/gems"
)

// ErrSource is a source that does not hold what is looked for in it.
var ErrSource = wikibox.ErrSource

var (
	// raysNamed are the ways a box names the ray of an index.
	raysNamed = regexp.MustCompile(`(?:\b[nN] ?([ωεαβγoeOE])|\bn) ?=`)
	// gapNamed is the name of a birefringence.
	gapNamed = regexp.MustCompile(`δ ?=`)
	half     = regexp.MustCompile(`(\d) (?:1/2|½)`)
	// pointed is a figure with no nought ahead of its point.
	pointed = regexp.MustCompile(`(^|[^\d.])\.(\d)`)
	// spanned is a dash between two figures.
	spanned = regexp.MustCompile(`(\d) ?(?:\x{2013}|-| to ) ?(\d)`)
	// off is a dash that means less, after what may be added.
	off = regexp.MustCompile(`(\+[\d.]+) ?\x{2013}`)
	// signed is the sign of a birefringence, which the optic sign tells as well.
	signed = regexp.MustCompile(`(^| to )[+\x{2212}]`)
	// another is a figure within the remark on one.
	another = regexp.MustCompile(`\d\.\d`)
	// inWords is a figure given in passing after another.
	inWords = regexp.MustCompile(`, (?:to )?(\d+\.\d)`)
	// clause is one figure: a name, a mark, its digits and the end of a range, how
	// far off it may be either way and what is said beside it.
	clause = regexp.MustCompile(`^(?:([A-Z][a-z]+(?: [a-z]+)*): ?)?((?i:about|average|c\.|~|roughly|variable|up to))? ?` +
		`(\d+(?:\.\d+)?)(?: to (\d+(?:\.\d+)?))? ?` +
		`(?:\(?± ?(\d+(?:\.\d+)?)\)?|\(?\+(\d+(?:\.\d+)?)(?:[/, ]*[−-](\d+(?:\.\d+)?))?\)?)?(?:$|([ ,(].*)$)`)
	// passedBy are the words beside a figure that add nothing to it.
	passedBy = regexp.MustCompile(`(?:^|, )(?:measured|constant|g/cm³)`)
)

// The parts of clause.
const (
	named = iota + 1
	marked
	low
	high
	either
	over
	under
	beside
)

var named4Ray = map[string]gems.Ray{
	"ω": gems.Ordinary, "o": gems.Ordinary, "O": gems.Ordinary, "ε": gems.Extraordinary, "e": gems.Extraordinary, "E": gems.Extraordinary,
	"α": gems.Least, "β": gems.Middle, "γ": gems.Greatest,
}

var markOf = map[string]gems.Mark{"": gems.Exact, "variable": gems.Exact, "up to": gems.UpTo}

// ranges reads a field of a box: every figure in it with its ray and what is said
// beside it. A figure worked out rather than measured is left out where one that
// was measured stands beside it.
func ranges(text string) (out []gems.Range, err error) {
	text = strings.NewReplacer("\u2212 ", "\u2212", "\u00a0", " ", "*", "").Replace(text)
	text = pointed.ReplaceAllString(half.ReplaceAllString(text, "$1.5"), "${1}0.$2")
	text = raysNamed.ReplaceAllString(gapNamed.ReplaceAllString(text, ""), "\n$0")
	text = inWords.ReplaceAllString(text, "\n$1")
	var worked []gems.Range
	for _, line := range strings.FieldsFunc(text, func(r rune) bool { return r == '\n' || r == ';' }) {
		if line = strings.Trim(line, " ,"); line == "" {
			continue
		}
		ray := gems.AnyRay
		if m := raysNamed.FindStringSubmatchIndex(line); m != nil && m[0] == 0 {
			if m[2] >= 0 {
				ray = named4Ray[line[m[2]:m[3]]]
			}
			line = strings.TrimSpace(line[m[1]:])
		}
		r, err := oneRange(line)
		if err != nil {
			return nil, err
		}
		r.Ray = ray
		if strings.Contains(r.Note, "calculated") {
			worked = append(worked, r)
			continue
		}
		out = append(out, r)
	}
	if len(out) == 0 {
		out = worked
	}
	return out, nil
}

func oneRange(line string) (gems.Range, error) {
	line = signed.ReplaceAllString(off.ReplaceAllString(line, "$1"+figures.Minus), "$1")
	line = spanned.ReplaceAllString(line, "$1"+gems.Over+"$2")
	m := clause.FindStringSubmatch(line)
	if m == nil || another.MatchString(m[beside]) {
		return gems.Range{}, fmt.Errorf("%w: %q", ErrSource, line)
	}
	of := func(i int) figures.Decimal {
		d, _ := figures.Parse(m[i]) // digits, as the pattern has them
		return d
	}
	r := gems.Range{Low: of(low), High: of(low), Mark: gems.About}
	if mark, is := markOf[strings.ToLower(m[marked])]; is {
		r.Mark = mark
	}
	if m[high] != "" {
		r.High = of(high)
	}
	given := ""
	switch {
	case m[either] != "":
		r.Low, r.High = r.Low.Less(of(either)), r.High.Plus(of(either))
	case m[over] != "":
		given = "given as " + m[low] + wikibox.UpTo + m[high] + " +" + m[over]
		if m[high] == "" {
			given = "given as " + m[low] + " +" + m[over]
		}
		r.High = r.High.Plus(of(over))
		if m[under] != "" {
			given += " " + figures.Minus + m[under]
			r.Low = r.Low.Less(of(under))
		}
	}
	if r.Mark == gems.UpTo {
		r.Low = figures.Decimal{}
	}
	note := passedBy.ReplaceAllString(wikibox.Remarks(m[beside]), "")
	r.Note = wikibox.Remarks(wikibox.Uncapped(m[named]), given, note)
	return r, nil
}
