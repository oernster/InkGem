package sources

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/passage"
	"remarkablepro-common/infrastructure/pinned"

	"inkgem/internal/domain/spectra"
)

// top is a peak of a made-up spectrum: where it stands, how high and how wide.
type top struct{ at, high, wide float64 }

const sharp = 5

// spectrumWith is a spectrum of nobody's with some peaks on a slope, a line for each cm⁻¹.
func spectrumWith(tops ...top) (rows []string) {
	for shift := 90.0; shift <= 1700; shift++ {
		light := 100 - shift/100
		for _, p := range tops {
			light += p.high * math.Exp(-(shift-p.at)*(shift-p.at)/(2*p.wide*p.wide))
		}
		rows = append(rows, fmt.Sprintf("%.0f %.4f", shift, light))
	}
	return rows
}

// databaseFile is a file as the Raman Open Database writes them.
func databaseFile(number string, tops ...top) string {
	return "# placed in the public domain\ndata_" + number + `
loop_
_publ_author_name
'First, A.'
'Fran\,cois, B.'
_publ_section_title
;
 A title
;
_journal_year 2019
_chemical_compound_source 'a mine'
_chemical_name_mineral Quartz
_raman_determination_method experimental
_raman_measurement_device.company Maker
_raman_measurement_device.excitation_laser_wavelength 532
_raman_measurement_device.location 'A town'
_raman_measurement.temperature 300
loop_
_raman_spectrum.raman_shift
_raman_spectrum.intensity
` + strings.Join(spectrumWith(tops...), "\n") + "\nloop_\n"
}

// packedAs is an archive of some files.
func packedAs(files map[string]string) string {
	var out bytes.Buffer
	w := zip.NewWriter(&out)
	for name, text := range files {
		f, err := w.Create(name)
		if err == nil {
			_, err = f.Write([]byte(text))
		}
		if err != nil {
			panic(err) // a buffer in memory
		}
	}
	if err := w.Close(); err != nil {
		panic(err)
	}
	return out.String()
}

// inARow is a file with a spectrum in a row, its columns headed by the shifts.
func inARow(key string, tops ...top) (rows [2][]string) {
	rows[0], rows[1] = []string{"id", "says"}, []string{key, "a word"}
	for _, l := range spectrumWith(tops...) {
		shift, light, _ := strings.Cut(l, " ")
		rows[0], rows[1] = append(rows[0], shift), append(rows[1], light)
	}
	return rows
}

// letters are those of a sheet's column.
func letters(at int) (of string) {
	const all = 26
	for at++; at > 0; at = (at - 1) / all {
		of = string(rune('A'+(at-1)%all)) + of
	}
	return of
}

// bookOf is a workbook with a table in it, its words shared as such a file has them.
func bookOf(rows [2][]string) string {
	sheet := "<worksheet><sheetData>"
	for n, row := range rows {
		sheet += "<row>"
		for at, cell := range row {
			kind := ""
			switch cell {
			case "id":
				kind, cell = ` t="s"`, "0"
			case "a word":
				kind, cell = ` t="s"`, "1"
			}
			sheet += fmt.Sprintf(`<c r="%s%d"%s><v>%s</v></c>`, letters(at), n+1, kind, cell)
		}
		sheet += "</row>"
	}
	return packedAs(map[string]string{
		"xl/sharedStrings.xml":     "<sst><si><t>id</t></si><si><r><t>a </t></r><r><t>word</t></r></si></sst>",
		"xl/worksheets/sheet1.xml": "<worksheet><sheetData><row><c r=\"A1\"><v>another</v></c></row></sheetData></worksheet>",
		"xl/worksheets/sheet2.xml": sheet + "</sheetData></worksheet>",
		"xl/worksheets/sheet3.xml": "<worksheet><sheetData></sheetData></worksheet>",
	})
}

// measuredBy is a file of the library of light sent back: a figure for each place.
func measuredBy(record int, figures ...float64) string {
	out := fmt.Sprintf(" splib07a Record=%d: a sample\n", record)
	for _, f := range figures {
		out += fmt.Sprintf(" %.8E\n", f)
	}
	return out
}

const itsFile = `"File":{"Name":"%s"}`

// asking for spectra: a list with one of each kind of file and the files.
type askedSpectra struct {
	in    WrittenSpectra
	files map[string]string
}

func askingSpectra() askedSpectra {
	main, other := top{464, 900, sharp}, top{206, 300, sharp}
	rows := inARow("77", main, other)
	a := askedSpectra{files: map[string]string{
		"one.rod": databaseFile("1", main, other), "two.zip": packedAs(map[string]string{"in/a.txt": "a head\n" + strings.Join(spectrumWith(main), "\n") + "\nthe end"}),
		"three.csv": "\ufeff" + strings.Join(rows[0], ",") + "\n" + strings.Join(rows[1], ",") + "\n", "four.xlsx": bookOf(rows),
		"library.zip": packedAs(map[string]string{
			"waves":                             measuredBy(1, 0.35, 0.39, 0.4, 0.5, 0.6, 0.7, 0.8, 2.4, 2.6),
			"in/splib07a_Jet_A1_BECKb_AREF.txt": measuredBy(12, 0.01, 0.1, 0.1, 0.4, 0.2, 0.1, -1.23e34, 0.5, 0.9),
		}),
	}}
	list := `{"Raman":[
		{"Stone":"quartz","Key":"ROD 1","Kind":"rod",` + fmt.Sprintf(itsFile, "one.rod") + `},
		{"Stone":"quartz","Key":"Z a","Kind":"lines","Entry":"in/a.txt","Named":"Quartz","Archive":"a","Address":"b","Year":"2020","By":["c"],` + fmt.Sprintf(itsFile, "two.zip") + `},
		{"Stone":"quartz","Key":"Z 77","Kind":"rows","Holds":["a word"],"Named":"Quartz","Archive":"a","Address":"b","Year":"2020","By":["c"],` + fmt.Sprintf(itsFile, "three.csv") + `},
		{"Stone":"beryl","Key":"Y 77","Kind":"workbook","Holds":["a word"],"Named":"Beryl","Archive":"a","Address":"b","Year":"2020","By":["c"],` + fmt.Sprintf(itsFile, "four.xlsx") + `}],
	"Kept":4,
	"Library":{"Archive":{"Name":"library.zip"},"Folder":"in/","Waves":{"BECK":{"File":"waves","Device":"Beckman"}},"Samples":[{"Stone":"jet","File":"splib07a_Jet_A1_BECKb_AREF.txt"}]}}`
	if err := json.Unmarshal([]byte(list), &a.in); err != nil {
		panic(err)
	}
	a.in.Rows = []WrittenRow{{Stone: "ruby", Paper: "Corundum", Page: 7, UpTo: 700, Below: 440, Bands: "*680 600-570 (500)", Element: "chromium"}}
	a.in.Why = []spectra.Why{{Stone: "ruby", Passages: []passage.Passage{{Article: "Ruby", Sentences: []string{"It has Cr in it."}}}}}
	a.in.Elements = []spectra.Element{{Name: "chromium", Stones: []string{"ruby"}}}
	a.in.As = map[string][]string{"chromium": {"cr "}}
	a.in.Told = map[string]passage.Passage{"used": {Article: "Raman", Sentences: []string{"It is used."}}}
	return a
}

func (a askedSpectra) made() (spectra.Atlas, map[string]string, error) {
	return Spectra(a.in, func(s pinned.Source) ([]byte, error) {
		if text, is := a.files[s.Name]; is {
			return []byte(text), nil
		}
		return nil, fs.ErrNotExist
	})
}

// FR-080, FR-095, FR-096: the bands are read with their marks, a record with what it states and
// its peaks where they were measured, a sample with the figures of its own instrument.
func TestTheSpectraAreReadAsWritten(t *testing.T) {
	t.Parallel()
	all, left, err := askingSpectra().made()
	if err != nil || len(left) != 0 {
		t.Fatal(err, left)
	}
	want := []spectra.Band{{From: 680, To: 680, Marked: true}, {From: 600, To: 570}, {From: 500, To: 500, Faint: true}}
	if !slices.Equal(all.Rows[0].Bands, want) {
		t.Errorf("bands %v", all.Rows[0].Bands)
	}
	r := all.Record("ROD 1")
	if r.Named != "Quartz" || r.Laser != "532" || r.Temperature != "300" || r.Resolution != "" || r.Place != "A town" || r.Sample != "a mine" ||
		r.Year != "2019" || !slices.Equal(r.By, []string{"First, A.", "François, B."}) || r.Archive != "Raman Open Database, record 1, public domain" {
		t.Errorf("read as %+v", r)
	}
	for _, r := range all.Records {
		if r.Peaks[0] != (spectra.Peak{At: 4640, Share: 1000}) {
			t.Errorf("%s has its strongest peak at %v", r.Key, r.Peaks[0])
		}
		if from, to := r.Line.Ends(); from != 1000 || to != 16000 {
			t.Errorf("%s from %d to %d", r.Key, from, to)
		}
	}
	if r.Peaks[1].At != 2060 {
		t.Errorf("its second peak at %v", r.Peaks[1])
	}
	s := all.ReflectedBy("jet")
	if s.Sample != "Jet A1" || s.Record != "12" || s.Device != "Beckman" || s.Points != 4 || s.Beyond != 1 || !slices.Equal(s.Line.At, []int{3900, 4000, 5000, 6000, 7000, 24000}) {
		t.Errorf("read as %+v", s)
	}
	if n := len(SpectraPassages(askingSpectra().in)); n != 2 {
		t.Errorf("%d passages to check", n)
	}
}

// FR-098: a formula is held to the article as the reader of articles writes it and shown as it
// is written by hand.
func TestAFormulaIsHeldToTheArticle(t *testing.T) {
	t.Parallel()
	a := askingSpectra()
	a.in.Formulas = map[string]string{"S₃⁻": "S⁻ ₃"}
	a.in.Why[0].Passages[0].Sentences = []string{"Cr and S₃⁻ colour it."}
	if held := SpectraPassages(a.in)["ruby 1"].Sentences[0]; held != "Cr and S⁻ ₃ colour it." {
		t.Errorf("held to %q", held)
	}
	all, _, err := a.made()
	if err != nil || all.WhyOf("ruby").Passages[0].Sentences[0] != "Cr and S₃⁻ colour it." {
		t.Errorf("shown as %+v, %v", all.Why, err)
	}
}

// FR-095: the top of a low and broad peak, which thinning alone moves, stays on the curve.
func TestNoPeakIsLostInThinning(t *testing.T) {
	t.Parallel()
	w := askingSpectra().in.Raman[0]
	for at := 800.0; at < 900; at += 7.3 {
		r, _, err := readRaman(w, []byte(databaseFile("1", top{464, 900, sharp}, top{at, 70, 16}, top{at + 300, 90, 14})))
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Peaks) != 3 || len(r.Line.At) > 200 {
			t.Errorf("%d peaks on %d places", len(r.Peaks), len(r.Line.At))
		}
		for _, p := range r.Peaks {
			if !slices.Contains(r.Line.At, p.At) {
				t.Errorf("the peak at %d is lost", p.At)
			}
		}
	}
}

// FR-099: a planted record that two others disagree with is left out with the reason; a count
// of what is kept that is wrong is refused.
func TestAPlantedRecordIsRefused(t *testing.T) {
	t.Parallel()
	a := askingSpectra()
	a.files["one.rod"] = databaseFile("1", top{700, 900, sharp})
	if _, _, err := a.made(); !errors.Is(err, ErrSpectra) {
		t.Errorf("the count is not held to: %v", err)
	}
	a.in.Kept = 3
	all, left, err := a.made()
	if err != nil || all.Record("ROD 1") != nil || left["ROD 1"] == "" || len(left) != 1 {
		t.Errorf("left out: %v, %v", left, err)
	}
}

// FR-080, FR-095, FR-096, FR-098: a file or a line of the list that is not as it should be is
// refused.
func TestBadSpectraAreRefused(t *testing.T) {
	t.Parallel()
	replaced := func(name, old, by string) func(*askedSpectra) {
		return func(a *askedSpectra) {
			if !strings.Contains(a.files[name], old) {
				panic(name + " has no " + old)
			}
			a.files[name] = strings.ReplaceAll(a.files[name], old, by)
		}
	}
	bands := func(b string) func(*askedSpectra) { return func(a *askedSpectra) { a.in.Rows[0].Bands = b } }
	library := func(name, text string) func(*askedSpectra) {
		return func(a *askedSpectra) {
			files := map[string]string{"waves": measuredBy(1, 0.39, 0.7, 2.4), "in/splib07a_Jet_A1_BECKb_AREF.txt": measuredBy(1, 0.39, 0.7, 0.4)}
			files[name] = text
			a.files["library.zip"] = packedAs(files)
		}
	}
	for name, plant := range map[string]func(*askedSpectra){
		"a band that is none":           bands("68O"),
		"half a bracket":                bands("(500"),
		"bands in the wrong order":      bands("500 600"),
		"a formula of another":          func(a *askedSpectra) { a.in.Formulas = map[string]string{"S₃⁻": "S⁻ ₄"} },
		"an element nothing names":      func(a *askedSpectra) { a.in.As = nil },
		"no file":                       func(a *askedSpectra) { delete(a.files, "one.rod") },
		"a file not for the public":     replaced("one.rod", "public domain", "care of X"),
		"a spectrum that is worked out": replaced("one.rod", "experimental", "theoretical"),
		"another record":                replaced("one.rod", "data_1", "data_2"),
		"a record with no spectrum":     replaced("one.rod", "_raman_spectrum.intensity", "_raman_spectrum.other"),
		"a record with no peak":         func(a *askedSpectra) { a.files["one.rod"] = databaseFile("1") },
		"no archive":                    func(a *askedSpectra) { a.files["two.zip"] = "words" },
		"no such file in it":            func(a *askedSpectra) { a.in.Raman[1].Entry = "b.txt" },
		"no such row":                   func(a *askedSpectra) { a.in.Raman[2].Key = "Z 78" },
		"a row of another":              func(a *askedSpectra) { a.in.Raman[2].Holds = []string{"beryl"} },
		"a figure that is none":         replaced("three.csv", "\n77,a word,", "\n77,a word,x"),
		"a workbook that is none":       func(a *askedSpectra) { a.files["four.xlsx"] = "words" },
		"a workbook with no sheets": func(a *askedSpectra) {
			a.files["four.xlsx"] = packedAs(map[string]string{"xl/sharedStrings.xml": "<sst/>"})
		},
		"a kind nobody knows":       func(a *askedSpectra) { a.in.Raman[0].Kind = "x" },
		"no library":                func(a *askedSpectra) { a.files["library.zip"] = "words" },
		"no such sample":            func(a *askedSpectra) { a.in.Library.Folder = "" },
		"a sample of no instrument": func(a *askedSpectra) { a.in.Library.Samples[0].File = "x" },
		"no wavelengths":            func(a *askedSpectra) { a.in.Library.Waves["BECK"] = WrittenWaves{File: "x"} },
		"a file with no number":     library("waves", "words\n1\n"),
		"a file with words in it":   library("waves", measuredBy(1)+"x\n"),
		"too few figures":           library("waves", measuredBy(1, 0.39, 0.7)),
		"no light we see":           library("waves", measuredBy(1, 0.8, 0.9, 2.4)),
	} {
		a := askingSpectra()
		plant(&a)
		if _, _, err := a.made(); err == nil {
			t.Errorf("%s is taken", name)
		}
	}
}

// A workbook whose cells point at words it has not or go back on themselves is refused.
func TestABadWorkbookIsRefused(t *testing.T) {
	t.Parallel()
	for name, cells := range map[string]string{
		"words it has not": `<c r="A1" t="s"><v>7</v></c>`, "a cell with no place": `<c r="1"><v>7</v></c>`,
		"cells that go back": `<c r="B1"><v>7</v></c><c r="A1"><v>7</v></c>`, "a cell too far out": `<c r="ZZZZZZZZ1"><v>7</v></c>`,
	} {
		_, err := workbook([]byte(packedAs(map[string]string{
			"xl/sharedStrings.xml": "<sst/>", "xl/worksheets/sheet1.xml": "<worksheet><sheetData><row>" + cells + "</row></sheetData></worksheet>",
		})))
		if !errors.Is(err, ErrSpectra) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
