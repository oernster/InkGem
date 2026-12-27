package sources

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"io/fs"
	"math"
	"regexp"
	"strconv"
	"strings"

	"inkgem/internal/domain/spectra"
)

// mostUnpacked is more than any file read out of an archive holds.
const mostUnpacked = 64 << 20

// entryOf is a file out of an archive; the body itself where none is named.
func entryOf(body []byte, entry string) ([]byte, error) {
	if entry == "" {
		return body, nil
	}
	archive, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return nil, err
	}
	return unpacked(archive, entry)
}

func unpacked(archive *zip.Reader, name string) ([]byte, error) {
	f, err := archive.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	body, err := io.ReadAll(io.LimitReader(f, mostUnpacked+1))
	if err == nil && len(body) > mostUnpacked {
		err = fmt.Errorf("%w: %s is too long", ErrSpectra, name)
	}
	return body, err
}

// The parts of a workbook that its cells are read from: a cell has its column's letters, its
// kind and its value, which for words is their place among those shared.
type (
	sharedWords struct {
		Of []struct {
			Text string   `xml:"t"`
			Runs []string `xml:"r>t"`
		} `xml:"si"`
	}
	sheetOf struct {
		Rows []struct {
			Cells []struct {
				Ref   string `xml:"r,attr"`
				Kind  string `xml:"t,attr"`
				Value string `xml:"v"`
			} `xml:"c"`
		} `xml:"sheetData>row"`
	}
)

// workbook is the rows of every sheet of a workbook that has any, in the order of their files'
// names.
func workbook(body []byte) (sheets [][][]string, err error) {
	archive, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return nil, err
	}
	var words sharedWords
	if err := part(archive, "xl/sharedStrings.xml", &words); err != nil {
		return nil, err
	}
	names, err := fs.Glob(archive, "xl/worksheets/*.xml")
	if err != nil {
		return nil, err
	}
	for _, name := range names {
		var sheet sheetOf
		if err := part(archive, name, &sheet); err != nil {
			return nil, err
		}
		var rows [][]string
		for _, r := range sheet.Rows {
			var row []string
			for _, c := range r.Cells {
				value := c.Value
				if c.Kind == "s" {
					at, err := strconv.Atoi(c.Value)
					if err != nil || at < 0 || at >= len(words.Of) {
						return nil, fmt.Errorf("%w: the cell %s has the words %q", ErrSpectra, c.Ref, c.Value)
					}
					value = words.Of[at].Text + strings.Join(words.Of[at].Runs, "")
				}
				at := columnOf(c.Ref)
				if at < len(row) || at > mostColumns {
					return nil, fmt.Errorf("%w: a cell at %q", ErrSpectra, c.Ref)
				}
				row = append(append(row, make([]string, at-len(row))...), value)
			}
			rows = append(rows, row)
		}
		if len(rows) > 0 {
			sheets = append(sheets, rows)
		}
	}
	if len(sheets) == 0 {
		return nil, fmt.Errorf("%w: a workbook with nothing in it", ErrSpectra)
	}
	return sheets, nil
}

// mostColumns is as many as a sheet may have.
const mostColumns = 16384

// columnOf is the place of a cell's column, whose letters count on from A.
func columnOf(ref string) int {
	const letters = 26
	at := 0
	for _, l := range ref {
		if l < 'A' || l > 'Z' || at > mostColumns {
			break
		}
		at = at*letters + int(l-'A') + 1
	}
	return at - 1
}

func part(archive *zip.Reader, name string, into any) error {
	body, err := unpacked(archive, name)
	if err != nil {
		return err
	}
	return xml.Unmarshal(body, into)
}

// Of the library of the light sent back: what stands for no figure and how many dots of the
// panel its curve is tall at most, one of which it may be off by.
const (
	noFigure     = -1e30
	libraryDots  = 700
	inNanometres = 1000 // from the micrometres of the files
)

var (
	libraryHead   = regexp.MustCompile(`^ splib07a Record=(\d+): `)
	libraryDevice = regexp.MustCompile(`_(BECK|ASDFR)[a-z]_AREF\.txt$`)
)

// readLibrary reads the samples out of the archive of the library, each against the wavelengths
// of its own instrument.
func readLibrary(in WrittenLibrary, body []byte) (out []spectra.Reflected, err error) {
	archive, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return nil, err
	}
	waves := map[string][]float64{}
	for kind, w := range in.Waves {
		if _, waves[kind], err = libraryFile(archive, w.File); err != nil {
			return nil, err
		}
	}
	for _, s := range in.Samples {
		m := libraryDevice.FindStringSubmatchIndex(s.File)
		if m == nil {
			return nil, fmt.Errorf("%w: %s is of no instrument known", ErrSpectra, s.File)
		}
		kind := s.File[m[2]:m[3]]
		record, share, err := libraryFile(archive, in.Folder+s.File)
		if err != nil {
			return nil, err
		}
		if len(share) != len(waves[kind]) {
			return nil, fmt.Errorf("%w: %s has %d figures for %d wavelengths", ErrSpectra, s.File, len(share), len(waves[kind]))
		}
		r := spectra.Reflected{Stone: s.Stone, Record: record, Device: in.Waves[kind].Device,
			Sample: strings.ReplaceAll(strings.TrimPrefix(s.File[:m[0]], "splib07a_"), "_", " ")}
		reflectedIn(&r, waves[kind], share)
		if err := r.Check(); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, nil
}

// reflectedIn is a sample's curve from the first violet that is seen to the last infrared that
// is shown, its highest and lowest places in each of the two kept.
func reflectedIn(r *spectra.Reflected, waves, share []float64) {
	line := spectra.Curve{}
	for i, w := range waves {
		at := int(math.Round(w * inNanometres * spectra.Tenth))
		// a place before what is seen is kept, so that the curve reaches its edge
		if share[i] < noFigure || w < 0 || at > spectra.Infrared*spectra.Tenth || at < (spectra.Violet-spectra.Tenth)*spectra.Tenth {
			continue
		}
		if at >= spectra.Violet*spectra.Tenth && at <= spectra.Red*spectra.Tenth {
			r.Points++
		}
		if at >= spectra.Red*spectra.Tenth {
			r.Beyond++
		}
		line.At, line.Up = append(line.At, at), append(line.Up, int(math.Round(share[i]*spectra.All)))
	}
	var keep []int
	within := spectra.All
	for _, part := range [][]spectra.Point{line.Between(spectra.Violet*spectra.Tenth, spectra.Red*spectra.Tenth), line.Between(spectra.Red*spectra.Tenth, spectra.Infrared*spectra.Tenth)} {
		if len(part) > 0 {
			high := spectra.Highest(part)
			keep = append(keep, high.At, spectra.Lowest(part).At)
			within = min(within, high.Up/libraryDots)
		}
	}
	if line.Check() == nil {
		line = line.Thinned(within, keep...)
	}
	r.Line = line
}

// libraryFile is a file of the library: the number of its record and the figure on each line.
func libraryFile(archive *zip.Reader, name string) (record string, of []float64, err error) {
	body, err := unpacked(archive, name)
	if err != nil {
		return "", nil, err
	}
	head, rest, _ := strings.Cut(string(body), "\n")
	m := libraryHead.FindStringSubmatch(head)
	if m == nil {
		return "", nil, fmt.Errorf("%w: %s has no record's number", ErrSpectra, name)
	}
	for _, f := range strings.Fields(rest) {
		v, err := strconv.ParseFloat(f, 64)
		if err != nil {
			return "", nil, fmt.Errorf("%s: %w", name, err)
		}
		of = append(of, v)
	}
	return m[1], of, nil
}
