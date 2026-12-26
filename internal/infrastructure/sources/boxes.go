package sources

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"remarkablepro-common/domain/figures"
	"remarkablepro-common/infrastructure/wikibox"

	"inkgem/internal/domain/gems"
)

// box is what an article's box says of a stone, read.
type box struct {
	page    string
	text    string
	raw     map[string]string
	words   [gems.Words]gems.Said
	figures [gems.Fields]gems.Figure
	raysTold
}

// raysTold is what a box says of the rays in a stone: how many, along how many axes
// they do not part and whether the one that parts is the slower, by its sign.
type raysTold struct {
	rays     gems.Rays
	strained bool
	axes     int
	sign     string
}

// fieldKeys are the names of the figures in a box, wordKeys those of the words.
// Where a box has no specific gravity its density stands for it: in grams to the
// cubic centimetre the two are one number.
var (
	fieldKeys = [gems.Fields][]string{{"mohs"}, {"gravity", "density"}, {"refractive"}, {"birefringence"}, {"dispersion"}}
	wordKeys  = [gems.Words]string{"formula", "system", "symmetry", "category", "habit", "tenacity", "cleavage", "fracture", "color", "luster", "diaphaneity", "streak", "opticalprop", "pleochroism", "fluorescence"}
)

var (
	// slanted are templates that only slant what they are given.
	slanted = regexp.MustCompile(`\{\{(?:mvar|math)\|([^{}|]*)\}\}`)
	// planed is a plane of a crystal.
	planed = regexp.MustCompile(`\{\{mset\|([^{}|]*)\}\}`)
	// linked is where a formula leads in the article.
	linked = regexp.MustCompile(`\|link=[^{}|]*`)
	// ended is the start of a sentence after another.
	ended = regexp.MustCompile(`([a-z]{3}|\d'|\]) ?\. [a-z]`)
	// bracket is the innermost of a formula, worded one that holds words.
	bracket = regexp.MustCompile(`[(\[][^()\[\]]*[)\]]`)
	worded  = regexp.MustCompile(`[a-z]{2}`)
	// serial is a comma that the atlas does not put before these words.
	serial = regexp.MustCompile(`, (and|or|but) `)
	// starred is the mark of a list.
	starred = regexp.MustCompile(`(^|[,;] )\*`)
	lowered = regexp.MustCompile(`\{\{sub\|([^{}|]*)\}\}`)
	barred  = regexp.MustCompile(`\{\{(?:overline|overbar)\|([^{}|]*)\}\}`)
	// charged is the charge of an ion in a template of a formula.
	charged = regexp.MustCompile(`\|(\d[+-])\|`)
	digit   = regexp.MustCompile(`\d`)
)

// eased is a wikitext without the templates that would hide the words round them.
func eased(text string) string {
	text = linked.ReplaceAllString(text, "")
	for before := ""; before != text; {
		before = text
		text = slanted.ReplaceAllString(lowered.ReplaceAllString(text, "<sub>$1</sub>"), "$1")
		text = planed.ReplaceAllString(barred.ReplaceAllString(text, "$1\u0305"), "[$1]")
	}
	return charged.ReplaceAllStringFunc(text, figures.Raise)
}

// readBox reads an article's box. What it holds in a field of figures that is no
// figure is told, so that nothing is passed over unseen; a form that is not known
// is a fault unless a ruling stands in its place.
func readBox(page, text string, ruled rulings) (b box, passed []string, err error) {
	b = box{page: page, text: text, raw: wikibox.Material(eased(text))}
	if b.raw["color"] == "" {
		b.raw["color"] = b.raw["colour"] // either spelling is met
	}
	for w, key := range wordKeys {
		said := starred.ReplaceAllString(wikibox.Unjoined(wikibox.Spaced(b.raw[key])), "$1")
		said = strings.ReplaceAll(said, ";, ", "; ")
		switch gems.Word(w) {
		case gems.Formula:
			said = strings.ReplaceAll(close(said), "*", "\u00b7")
		case gems.SpaceGroup:
			said = wikibox.SpaceGroup(b.raw[key])
		default:
			said = serial.ReplaceAllString(capital(wikibox.Uncapped(said)), " $1 ")
		}
		b.words[w].Text = said
		if r := ruled.of(page, key); r != nil {
			b.words[w] = gems.Said{Text: r.Shows, Left: r.Left}
		}
	}
	b.raysTold = readOptics(b.words[gems.Optics].Text)
	for f, keys := range fieldKeys {
		key := keys[0]
		if len(keys) > 1 && b.raw[key] == "" {
			key = keys[1]
		}
		said, r := b.raw[key], ruled.of(page, keys[0])
		if r != nil {
			said, b.figures[f].Left = r.Shows, r.Left
		}
		if said == "" {
			continue
		}
		if !digit.MatchString(said) && (gems.Field(f) == gems.Birefringence || gems.Field(f) == gems.Dispersion) {
			passed = append(passed, fmt.Sprintf("%s: %s: %s", page, key, said))
			if low := strings.ToLower(said); gems.Field(f) == gems.Birefringence && b.rays == gems.Untold && (low == "none" || strings.HasPrefix(low, "isotropic")) {
				b.rays = gems.One
			}
			continue
		}
		all, fault := ranges(said)
		if fault != nil {
			err = errors.Join(err, fmt.Errorf("%s: %s: %w", page, key, fault))
		}
		b.figures[f].Ranges = all
	}
	b.settle()
	return b, passed, err
}

// settle works out how many rays there are where the box does not say: a stone with
// two indices has two and one whose crystals are cubic has one.
func (b *box) settle() {
	system := b.system()
	index := b.figures[gems.Index]
	if b.rays == gems.Untold {
		switch {
		case index.Two() || b.figures[gems.Birefringence].Known():
			b.rays = gems.Two
		case system == cubic:
			b.rays = gems.One
		}
	}
	if b.rays == gems.One { // the name of a ray means nothing where there is one
		for i := range index.Ranges {
			index.Ranges[i].Ray = gems.AnyRay
		}
	}
}

const cubic = "cubic"

// system is the crystal system the box names.
func (b box) system() string { return (&gems.Stone{Words: b.words}).CrystalSystem() }

// The signs of a stone that splits a ray.
const (
	positive = "+"
	negative = "\u2212"
)

func readOptics(said string) (o raysTold) {
	low := strings.NewReplacer("\u2013", negative, "-", negative, "positive", positive, "negative", negative).Replace(strings.ToLower(said))
	switch {
	case strings.HasPrefix(low, "isotropic"), strings.HasPrefix(low, "single"):
		o.rays = gems.One
		o.strained = strings.Contains(low, "anomalous") || strings.Contains(low, "anisotropic")
		return o
	case strings.Contains(low, "uniaxial"):
		o.axes = 1
	case strings.Contains(low, "biaxial"):
		o.axes = 2
	case !strings.Contains(low, "double") && !strings.Contains(low, "optically"):
		return o
	}
	o.rays = gems.Two
	switch plus, minus := strings.Contains(low, positive), strings.Contains(low, "("+negative) || strings.Contains(low, " "+negative) || strings.Contains(low, "/"+negative); {
	case plus && !minus:
		o.sign = positive
	case minus && !plus:
		o.sign = negative
	}
	return o
}

// close is a formula with no gap after a comma within a bracket of elements.
func close(formula string) string {
	return bracket.ReplaceAllStringFunc(formula, func(in string) string {
		if worded.MatchString(in) {
			return in
		}
		return strings.ReplaceAll(in, ", ", ",")
	})
}

// capital is a field's words with a capital at their head, unless a formula or a
// symbol stands there.
func capital(text string) string {
	text = ended.ReplaceAllStringFunc(text, func(s string) string { return s[:len(s)-1] + strings.ToUpper(s[len(s)-1:]) })
	r, size := utf8.DecodeRuneInString(text)
	if next := text[size:]; r < unicode.MaxASCII && next != "" && next[0] >= 'a' && next[0] <= 'z' {
		return string(unicode.ToUpper(r)) + next
	}
	return text
}
