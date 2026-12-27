package application

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"remarkablepro-common/application/atlas"

	"inkgem/internal/domain/optics"
)

// called is how a stone of the indices is named: alone and within a sentence.
type called struct{ name, within string }

// litNames are the stones whose index was measured over the colours, by their keys.
var litNames = map[string]called{
	"diamond":             {"Diamond", "a diamond"},
	"lab-diamond":         {"Lab-grown diamond", "a lab-grown diamond"},
	"corundum":            {"Corundum", "corundum"},
	"sapphire-colourless": {"Colourless sapphire", "a colourless sapphire"},
	"lab-corundum":        {"Lab-grown corundum", "lab-grown corundum"},
	"ruby":                {"Ruby", "a ruby"},
	"sapphire-blue":       {"Blue sapphire", "a blue sapphire"},
	"sapphire-pink":       {"Pink sapphire", "a pink sapphire"},
	"quartz":              {"Quartz", "quartz"},
	"rock-crystal":        {"Rock crystal", "rock crystal"},
	"amethyst":            {"Amethyst", "an amethyst"},
	"citrine":             {"Citrine", "a citrine"},
	"smoky-quartz":        {"Smoky quartz", "smoky quartz"},
	"alexandrite":         {"Alexandrite", "an alexandrite"},
	"chrysoberyl":         {"Chrysoberyl", "chrysoberyl"},
	"cymophane":           {"Cat's-eye chrysoberyl", "cat's-eye chrysoberyl"},
	"spinel":              {"Spinel", "a spinel"},
	"fluorite":            {"Fluorite", "fluorite"},
	"cubic-zirconia":      {"Cubic zirconia", "cubic zirconia"},
	"moissanite":          {"Moissanite", "moissanite"},
	"rutile":              {"Rutile", "rutile"},
	"strontium-titanate":  {"Strontium titanate", "strontium titanate"},
	"yag":                 {"YAG", "YAG"},
	"sphalerite":          {"Sphalerite", "sphalerite"},
	"calcite":             {"Calcite", "calcite"},
	"scheelite":           {"Scheelite", "scheelite"},
	"glass":               {"Glass", "glass"},
	"plastic":             {"Plastic", "plastic"},
}

// opensOn is the stone the pages of light and of the cut stones open on.
const opensOn = "diamond"

// NotMeasured is said of a wavelength that a record does not reach (FR-044).
const NotMeasured = "not measured there"

// lit is a stone with the record its light is followed by, the first of those held of it.
type lit struct {
	called
	key    string
	record *optics.Record
	stands string // what was measured where that is not the stone itself
}

// lit is the stone of a key, which is one of the indices'.
func (d *Desk) lit(key string) lit {
	of, stands := d.Optics.Of(key)
	return lit{called: litNames[key], key: key, record: of[0], stands: stands}
}

// isLit says that an index of a stone was measured over the colours.
func (d *Desk) isLit(key string) bool {
	of, _ := d.Optics.Of(key)
	return len(of) > 0
}

// whom is the material that was measured with its temperature (FR-045).
func (l lit) whom() string {
	switch t := l.record.Temperature; t {
	case "":
		return l.record.Material
	default:
		return l.record.Material + " at " + t
	}
}

// measuredOn tells whose the index is: a coloured stone may stand on another's.
func (l lit) measuredOn() string {
	switch {
	case l.stands == "":
		return "measured on " + l.whom()
	case strings.HasSuffix(l.stands, " "+l.record.Material):
		return strings.TrimSuffix(l.stands, l.record.Material) + l.whom()
	}
	return l.stands + " (" + l.whom() + ")"
}

// ray names the index a record is, empty for the only one (FR-045).
func (l lit) ray() string {
	switch l.record.Ray {
	case optics.Ordinary:
		return "ordinary"
	case optics.Extraordinary:
		return "extraordinary"
	case optics.OneOfThree:
		return "axis " + l.record.Axis
	}
	return ""
}

// followed says which index a ray is followed by and whose it is; where a stone has more
// than one, that a real ray splits (FR-045 and FR-046).
func (l lit) followed() string {
	const splits = "; a real ray splits in two."
	switch l.record.Ray {
	case optics.Only:
		return "The index was " + l.measuredOn() + "."
	case optics.OneOfThree:
		return "The index is the one of three along " + l.ray() + ", " + l.measuredOn() + splits
	}
	return "The index used is the " + l.ray() + " one, " + l.measuredOn() + splits
}

// The wavelengths the arrows go through: every ten from one end of what is seen to the
// other, a lamp or a line of the Sun taking the place of the one nearest to it.
const (
	shortest optics.Nanometres = 400
	longest  optics.Nanometres = 700
	apart    optics.Nanometres = 10
)

var waves = func() (all []optics.Nanometres) {
	for w := shortest; w <= longest; w += apart {
		at := w
		for _, line := range []optics.Nanometres{optics.LineG, optics.Sodium, optics.LineB} {
			if line > w-apart/2 && line <= w+apart/2 {
				at = line
			}
		}
		all = append(all, at)
	}
	return all
}()

// Stepper is a figure with an arrow at each end that changes it. Less and More say which
// of the two has somewhere to go.
type Stepper struct {
	Label, Value string
	Less, More   bool
}

// waved is the wavelength so many steps on from one of waves.
func waved(at optics.Nanometres, steps int) optics.Nanometres {
	i := slices.Index(waves, at) + steps
	return waves[max(0, min(i, len(waves)-1))]
}

func waveStepper(at optics.Nanometres) Stepper {
	return Stepper{Label: "Light", Value: inNanometres(at), Less: at > shortest, More: at < longest}
}

func inNanometres(at optics.Nanometres) string { return bare(float64(at)) + " nm" }

// bare is a figure that was set, with no nought it does not need.
func bare(v float64) string {
	return strings.Replace(strconv.FormatFloat(v, 'f', -1, 64), "-", "−", 1)
}

// The digits behind the point of what is worked out (NFR-DIGITS-001).
func fourPlaces(v float64) string       { return fmt.Sprintf("%.4f", v) }
func inDegrees(v optics.Degrees) string { return fmt.Sprintf("%.2f°", float64(v)) }
func shortDegrees(v optics.Degrees) string {
	return strings.TrimSuffix(fmt.Sprintf("%.1f", float64(v)), ".0") + "°"
}

const hundred = 100

func inHundredths(share float64) string { return fmt.Sprintf("%.1f%%", hundred*share) }

// wholly is a share with no digit behind the point. A test holds that none of the stones
// has one that reads as none or as all without being so.
func wholly(share float64) string { return fmt.Sprintf("%.0f%%", hundred*share) }

// Stones is the page a stone is chosen on. At is each one's place in it.
type Stones struct {
	Title, Words string
	Rows         []StoneChoice
}

// StoneChoice is one of its buttons; On says that the stone is showing.
type StoneChoice struct {
	Name string
	On   bool
}

func (d *Desk) stones(title, words string, on ...string) Stones {
	page := Stones{Title: title, Words: words}
	for _, s := range d.Optics.Stones {
		page.Rows = append(page.Rows, StoneChoice{litNames[s.Key].name, slices.Contains(on, s.Key)})
	}
	return page
}

// chooseAStone heads the page where one is chosen.
const (
	chooseAStone = "Choose a stone"
	thoseHeld    = "Those whose index was measured over the colours."
)

// onStone is what a page of light about one stone is about: its notebook is the same on
// each of them.
func (l lit) onStone() atlas.Thing {
	return atlas.Thing{Key: "light/" + l.key, Name: l.name, Sort: "Light in a stone"}
}

// ofStone is the key in that of a notebook; false for one of another thing.
func (d *Desk) ofStone(key string) (string, bool) {
	stone, ok := strings.CutPrefix(key, "light/")
	return stone, ok && d.isLit(stone)
}

// The database the indices are from.
const (
	indexDatabase = "refractiveindex.info, CC0"
	release       = "The refractive indices are from the refractiveindex.info database, release v2026-05-24, given to the public domain (CC0 1.0). Each is the equation or the table of one paper."
)

// creditRoom is how many letters a credit may have to fit on its line in portrait.
const creditRoom = 96

// credit names the papers behind some stones' indices with what is said after them. Where
// that is too long for its line it leaves out the authors' first letters, then the years;
// About these figures has both (FR-003).
func credit(after string, of ...lit) string { return credited("Index: ", after, of...) }

// credited is credit with other words before the papers.
func credited(before, after string, of ...lit) (words string) {
	for _, paper := range []func(l lit) string{
		func(l lit) string { return fmt.Sprintf("%s, %d", l.record.Paper.By, l.record.Paper.Year) },
		func(l lit) string { return fmt.Sprintf("%s, %d", surnames(l.record.Paper.By), l.record.Paper.Year) },
		func(l lit) string { return surnames(l.record.Paper.By) },
	} {
		var papers []string
		for _, l := range of {
			if said := paper(l); !slices.Contains(papers, said) {
				papers = append(papers, said)
			}
		}
		words = before + strings.Join(papers, "; ") + ", from " + indexDatabase + "." + after
		if utf8.RuneCountInString(words) <= creditRoom {
			break
		}
	}
	return words
}

// surnames is who wrote a paper without the first letters of their other names.
func surnames(by string) string {
	return strings.Join(slices.DeleteFunc(strings.Fields(by), func(w string) bool { return len(w) == 1 || strings.HasSuffix(w, ".") }), " ")
}

// behindTheIndex is what About these figures says of the records (FR-004).
func (d *Desk) behindTheIndex() []string {
	words := []string{release}
	var said []string
	for _, s := range d.Optics.Stones {
		r := d.lit(s.Key).record
		if slices.Contains(said, r.Key) {
			continue
		}
		said = append(said, r.Key)
		l := lit{record: r}
		of := upper(l.whom())
		if l.ray() != "" {
			of += ", " + l.ray()
		}
		line := fmt.Sprintf("%s: %s, %d; measured from %s to %s.", of, r.Paper.By, r.Paper.Year, r.Low.Shift(toNanometres).String()+" nm", r.High.Shift(toNanometres).String()+" nm")
		if r.Note != "" {
			line += " " + upper(r.Note) + "."
		}
		words = append(words, line)
	}
	return append(words, "A coloured stone stands on the record of its mineral, which leaves out what its colour does. A stone with no record over the colours is not among these. No line is drawn past the ends of a record.")
}

// toNanometres is the power of ten from a micrometre, which the records are written in.
const toNanometres = 3

// upper is words with a capital at their start.
func upper(words string) string { return strings.ToUpper(words[:1]) + words[1:] }
