package sources

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/domain/passage"
	"remarkablepro-common/infrastructure/pinned"

	"inkgem/internal/domain/spectra"
)

// ErrSpectra is a spectrum that is not as its source has it.
var ErrSpectra = errors.New("not a spectrum as its source gives it")

// WrittenRow is a stone of Wherry's paper as it was typed from it: a band in brackets is faint,
// one with a star is in bold type.
type WrittenRow struct {
	Stone, Paper   string
	Colour, Page   int
	UpTo, Below    int
	Bands, Element string
}

// WrittenRaman is a record chosen by hand of what a mineral does to a laser's light. One of the
// Raman Open Database says the rest itself; of another its file has the figures alone.
type WrittenRaman struct {
	Stone, Key string
	File       pinned.Source
	Kind       string // how the file is to be read
	Entry      string `json:",omitempty"` // of the file, where that is an archive
	// Holds are the words its row must have in it, for a file with more than one.
	Holds                  []string `json:",omitempty"`
	Named, Sample          string   `json:",omitempty"`
	Mixture                bool     `json:",omitempty"`
	Archive, Address, Year string   `json:",omitempty"`
	By                     []string `json:",omitempty"`
}

// WrittenLibrary is the library of the light that minerals send back: its archive, the folder
// of the samples in it and the file each instrument's wavelengths are in.
type WrittenLibrary struct {
	Archive pinned.Source
	Folder  string
	Waves   map[string]WrittenWaves
	Samples []struct{ Stone, File string }
}

// WrittenWaves are an instrument's name and the file of its wavelengths.
type WrittenWaves struct{ File, Device string }

// WrittenSpectra is what is kept by hand beside packgem. Kept is how many of the Raman records
// are to be left once those that disagree with the others are out.
type WrittenSpectra struct {
	Rows     []WrittenRow
	Raman    []WrittenRaman
	Kept     int
	Library  WrittenLibrary
	Why      []spectra.Why
	Elements []spectra.Element
	As       map[string][]string // other ways an element is written in the sentences
	Told     map[string]passage.Passage
	// Formulas are those a sentence has as a page is to show them, each with how the reader of
	// articles writes it: a charge over a number comes to it as one after the other.
	Formulas map[string]string
}

// SpectraPassages are all the sentences to be held to their articles, as the reader of those
// has them.
func SpectraPassages(in WrittenSpectra) map[string]passage.Passage {
	out := maps.Clone(in.Told)
	for _, w := range in.Why {
		for i, p := range w.Passages {
			p.Sentences = slices.Clone(p.Sentences)
			for j := range p.Sentences {
				for _, shown := range slices.Sorted(maps.Keys(in.Formulas)) {
					p.Sentences[j] = strings.ReplaceAll(p.Sentences[j], shown, in.Formulas[shown])
				}
			}
			out[fmt.Sprintf("%s %d", w.Stone, i+1)] = p
		}
	}
	return out
}

// sameFormulas refuses a formula that has another sign in it than the article's.
func sameFormulas(in WrittenSpectra) (faults error) {
	signs := func(of string) string {
		all := []rune(strings.NewReplacer(" ", "", "^", "", "(", "", ")", "").Replace(of))
		slices.Sort(all)
		return string(all)
	}
	for shown, read := range in.Formulas {
		if signs(shown) != signs(read) {
			faults = errors.Join(faults, fmt.Errorf("%w: %q is not %q", ErrSpectra, shown, read))
		}
	}
	return faults
}

// Spectra makes the atlas of spectra from the files its list names, which open gives (FR-080,
// FR-095 to FR-099). Left are the Raman records that disagree with the others, each with the
// reason.
func Spectra(in WrittenSpectra, open func(pinned.Source) ([]byte, error)) (out spectra.Atlas, left map[string]string, faults error) {
	out = spectra.Atlas{Why: in.Why, Elements: in.Elements, Told: in.Told}
	for _, w := range in.Rows {
		r, err := readRow(w)
		faults = errors.Join(faults, err)
		out.Rows = append(out.Rows, r)
	}
	faults = errors.Join(faults, saidToColour(in), sameFormulas(in))
	var tried []spectra.Tried
	files := map[string][]byte{}
	for _, w := range in.Raman {
		body, err := files[w.File.Name], error(nil)
		if body == nil {
			body, err = open(w.File)
			files[w.File.Name] = body
		}
		r, device := spectra.Raman{}, ""
		if err == nil {
			r, device, err = readRaman(w, body)
		}
		if err != nil {
			faults = errors.Join(faults, fmt.Errorf("%s: %w", w.Key, err))
			continue
		}
		out.Records = append(out.Records, r)
		tried = append(tried, spectra.Tried{Key: r.Key, Stone: r.Stone, Device: device, Peaks: r.Peaks})
	}
	if faults != nil {
		return out, nil, faults
	}
	left = spectra.Disagreeing(tried)
	out.Records = slices.DeleteFunc(out.Records, func(r spectra.Raman) bool { return left[r.Key] != "" })
	if len(out.Records) != in.Kept {
		faults = fmt.Errorf("%w: %d records are kept and not %d", ErrSpectra, len(out.Records), in.Kept)
	}
	body, err := open(in.Library.Archive)
	if err == nil {
		out.Reflected, err = readLibrary(in.Library, body)
	}
	return out, left, errors.Join(faults, err, out.Check())
}

// writtenBand is a band as the paper has it.
var writtenBand = regexp.MustCompile(`^(\(?)(\*?)(\d+)(?:-(\d+))?(\)?)$`)

func readRow(w WrittenRow) (spectra.Row, error) {
	r := spectra.Row{Stone: w.Stone, Paper: w.Paper, Colour: spectra.Colour(w.Colour), Page: w.Page, UpTo: w.UpTo, Below: w.Below, Element: w.Element}
	for _, b := range strings.Fields(w.Bands) {
		m := writtenBand.FindStringSubmatch(b)
		if m == nil || (m[1] == "") != (m[5] == "") {
			return r, fmt.Errorf("%w: a band of %s written %q", ErrSpectra, w.Stone, b)
		}
		from, _ := strconv.Atoi(m[3]) // three digits, by the pattern
		to := from
		if m[4] != "" {
			to, _ = strconv.Atoi(m[4])
		}
		r.Bands = append(r.Bands, spectra.Band{From: from, To: to, Faint: m[1] != "", Marked: m[2] != ""})
	}
	return r, r.Check()
}

// saidToColour refuses an element that a stone's own sentences do not name (FR-098).
func saidToColour(in WrittenSpectra) (faults error) {
	says := map[string]string{}
	for _, w := range in.Why {
		for _, p := range w.Passages {
			says[w.Stone] += strings.ToLower(p.Text()) + " "
		}
	}
	for _, e := range in.Elements {
		for _, stone := range e.Stones {
			if !slices.ContainsFunc(append(in.As[e.Name], e.Name), func(n string) bool { return strings.Contains(says[stone], n) }) {
				faults = errors.Join(faults, fmt.Errorf("%w: no sentence of %s names %s", ErrSpectra, stone, e.Name))
			}
		}
	}
	return faults
}
