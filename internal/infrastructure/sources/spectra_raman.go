package sources

import (
	"bytes"
	"cmp"
	"encoding/csv"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"inkgem/internal/domain/spectra"
)

// The kinds of file a Raman record may be read from: one of the Raman Open Database, one with
// a place and a count on each line, a table with a spectrum in each row as text or as a
// workbook.
const (
	ofDatabase = "rod"
	inLines    = "lines"
	inRows     = "rows"
	inWorkbook = "workbook"
)

// The part of a spectrum that is kept, in cm⁻¹.
const (
	ramanFrom = 100
	ramanTo   = 1600
	// ramanWithin is how far a curve may be from one that was measured: about a dot of the
	// panel, in ten-thousandths of its own range.
	ramanWithin = 15
)

// counted is a spectrum as it was measured: the light counted at each shift.
type counted struct{ shift, light []float64 }

// readRaman reads a record; device is the instrument it was measured with, empty where nothing
// says so.
func readRaman(w WrittenRaman, body []byte) (r spectra.Raman, device string, err error) {
	r = spectra.Raman{Stone: w.Stone, Key: w.Key, Named: w.Named, Sample: w.Sample, Mixture: w.Mixture, Archive: w.Archive, Address: w.Address, By: w.By, Year: w.Year}
	var c counted
	switch w.Kind {
	case ofDatabase:
		device, err = readDatabase(&r, string(body))
		if err == nil {
			c, err = countedIn(databaseLines(string(body)))
		}
	case inLines:
		if body, err = entryOf(body, w.Entry); err == nil {
			c, err = countedIn(lines(string(body)))
		}
	case inRows:
		var rows [][]string
		if rows, err = csv.NewReader(bytes.NewReader(bytes.TrimPrefix(body, []byte("\ufeff")))).ReadAll(); err == nil {
			c, err = rowOf(rows, w)
		}
	case inWorkbook:
		var sheets [][][]string
		if sheets, err = workbook(body); err == nil {
			c, err = rowOf(sheets[0], w)
			for i := 1; err != nil && i < len(sheets); i++ {
				c, err = rowOf(sheets[i], w)
			}
		}
	default:
		err = fmt.Errorf("%w: a file of the kind %q", ErrSpectra, w.Kind)
	}
	if err == nil {
		c = c.within(ramanFrom, ramanTo)
		r.Peaks = c.peaks()
		if len(r.Peaks) == 0 {
			err = fmt.Errorf("%w: a spectrum of %d places with no peak", ErrSpectra, len(c.shift))
		}
	}
	if err != nil {
		return r, device, err
	}
	r.Line = c.curve(r.Peaks)
	return r, device, r.Check()
}

// lines are the numbers of each line of a file.
func lines(text string) (rows [][]string) {
	for l := range strings.Lines(text) {
		rows = append(rows, strings.FieldsFunc(l, func(c rune) bool { return c == ',' || c == ' ' || c == '\t' || c == '\r' || c == '\n' }))
	}
	return rows
}

// countedIn reads the place and the count of each row that starts with two numbers; what stands
// round them is no part of the spectrum.
func countedIn(rows [][]string) (c counted, err error) {
	for _, row := range rows {
		if len(row) < 2 {
			continue
		}
		shift, one := strconv.ParseFloat(row[0], 64)
		light, other := strconv.ParseFloat(row[1], 64)
		if one != nil || other != nil {
			if len(c.shift) > 1 {
				break
			}
			c = counted{} // a line of numbers over the table is no part of it
			continue
		}
		c.shift, c.light = append(c.shift, shift), append(c.light, light)
	}
	if len(c.shift) < 2 {
		return c, fmt.Errorf("%w: a file with %d places", ErrSpectra, len(c.shift))
	}
	return c, nil
}

// rowOf reads the spectrum in the row whose first cell is a record's key: each column headed by
// a number has the light counted there.
func rowOf(rows [][]string, w WrittenRaman) (c counted, err error) {
	key := w.Key[strings.LastIndex(w.Key, " ")+1:]
	i := slices.IndexFunc(rows, func(row []string) bool { return len(row) > 0 && row[0] == key })
	if i < 0 {
		return c, fmt.Errorf("%w: no row called %s", ErrSpectra, key)
	}
	for _, words := range w.Holds {
		if !slices.Contains(rows[i], words) {
			return c, fmt.Errorf("%w: the row %s does not say %q", ErrSpectra, key, words)
		}
	}
	for at, head := range rows[0] {
		shift, fault := strconv.ParseFloat(head, 64)
		if fault != nil {
			continue
		}
		if at >= len(rows[i]) {
			return c, fmt.Errorf("%w: the row %s ends before %s", ErrSpectra, key, head)
		}
		light, fault := strconv.ParseFloat(rows[i][at], 64)
		if fault != nil {
			return c, fmt.Errorf("%w: the row %s has %q at %s", ErrSpectra, key, rows[i][at], head)
		}
		c.shift, c.light = append(c.shift, shift), append(c.light, light)
	}
	return c, nil
}

// within is the part of a spectrum from one shift to another, from the least shift on.
func (c counted) within(from, to float64) (out counted) {
	order := make([]int, len(c.shift))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int {
		if c.shift[a] < c.shift[b] {
			return -1
		}
		return 1
	})
	for _, i := range order {
		if c.shift[i] >= from && c.shift[i] <= to {
			out.shift, out.light = append(out.shift, c.shift[i]), append(out.light, c.light[i])
		}
	}
	return out
}

// inTenths is a shift as the atlas keeps it.
func inTenths(v float64) int { return int(math.Round(v * spectra.Tenth)) }

// curve is a spectrum as the atlas keeps it, with every peak on it.
func (c counted) curve(peaks []spectra.Peak) spectra.Curve {
	low, high := slices.Min(c.light), slices.Max(c.light)
	var line spectra.Curve
	for i, shift := range c.shift {
		line.At = append(line.At, inTenths(shift))
		line.Up = append(line.Up, int(math.Round((c.light[i]-low)/(high-low)*spectra.Whole)))
	}
	keep := make([]int, len(peaks))
	for i, p := range peaks {
		keep[i] = p.At
	}
	return line.Thinned(ramanWithin, keep...)
}

// What a file of the Raman Open Database says beside its spectrum.
const (
	database     = "Raman Open Database"
	atDatabase   = "https://solsa.crystallography.net/rod/"
	publicDomain = "public domain"
	experimental = "experimental"
	column       = "_raman_spectrum."
)

// databaseSaid finds what a file of the database says under a name, on the line itself or on
// the one after it.
func databaseSaid(text, name string) string {
	m := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(name) + `(?:[ \t]+|\s*\n)([^_;\n].*)$`).FindStringSubmatch(text)
	if m == nil {
		return ""
	}
	said, _, _ := strings.Cut(m[1], "'_") // two files have the next name on the same line
	return strings.Trim(said, `"' `)
}

// databaseAuthors are the names in a file, one on a line.
var databaseAuthors = regexp.MustCompile(`(?m)^'(.+)'\r?$`)

// readDatabase reads who measured what with which laser. A file that is not given to the public
// or that is worked out and not measured is refused.
func readDatabase(r *spectra.Raman, text string) (device string, err error) {
	head, rest, whole := strings.Cut(text, "data_")
	switch {
	case !whole || !strings.Contains(head, publicDomain):
		return "", fmt.Errorf("%w: a file not in the public domain", ErrSpectra)
	case databaseSaid(rest, "_raman_determination_method") != experimental:
		return "", fmt.Errorf("%w: a spectrum that was not measured", ErrSpectra)
	}
	number, _, _ := strings.Cut(rest, "\n")
	number = strings.TrimSpace(number)
	if !strings.HasSuffix(r.Key, " "+number) {
		return "", fmt.Errorf("%w: it is the record %s", ErrSpectra, number)
	}
	authors, _, _ := strings.Cut(rest, "_publ_section_title")
	for _, m := range databaseAuthors.FindAllStringSubmatch(authors, -1) {
		r.By = append(r.By, strings.ReplaceAll(m[1], `\,c`, "ç"))
	}
	r.Archive, r.Address = database+", record "+number+", "+publicDomain, atDatabase+number+".html"
	r.Named = cmp.Or(databaseSaid(rest, "_chemical_name_mineral"), databaseSaid(rest, "_chemical_name_common"))
	r.Year = databaseSaid(rest, "_journal_year")
	r.Sample = databaseSaid(rest, "_chemical_compound_source")
	r.Laser = databaseSaid(rest, "_raman_measurement_device.excitation_laser_wavelength")
	r.Resolution = databaseSaid(rest, "_raman_measurement_device.resolution")
	r.Temperature = databaseSaid(rest, "_raman_measurement.temperature")
	r.Turned = databaseSaid(rest, "_raman_measurement_device.direction_polarization")
	r.Place = databaseSaid(rest, "_raman_measurement_device.location")
	company, model := databaseSaid(rest, "_raman_measurement_device.company"), databaseSaid(rest, "_raman_measurement_device.model")
	return r.Place + ": " + strings.TrimSpace(company+" "+model), nil
}

// databaseLines are the rows of a file's spectrum with the shift and the light after its
// corrections alone.
func databaseLines(text string) (rows [][]string) {
	var names []string
	for _, row := range lines(text) {
		if len(row) == 1 && strings.HasPrefix(row[0], column) {
			names = append(names, strings.TrimPrefix(row[0], column))
			continue
		}
		shift, light := slices.Index(names, "raman_shift"), slices.Index(names, "intensity")
		if shift < 0 || light < 0 {
			continue
		}
		if len(row) != len(names) {
			break
		}
		rows = append(rows, []string{row[shift], row[light]})
	}
	return rows
}
