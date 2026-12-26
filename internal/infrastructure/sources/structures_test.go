package sources

import (
	"errors"
	"strings"
	"testing"

	"remarkablepro-common/infrastructure/pinned"

	"inkgem/internal/domain/crystals"
)

const (
	weightsPage = "Weights"
	mineral     = "Diamond"
	saysWeight  = "| C  = [{{val|12.0096}},&nbsp;{{val|12.0116}}]\n| O = {{val|15.999 |0.0000003}}\n| Xx = none\n"
	saysMineral = "its edge is 3.567 long\n| density = {{val|3.5|-|3.53}}\n| gravity = 3.51 (+.02 −.01)\n"
	free        = "#$Date$\n# This file is available in the Crystallography Open Database (COD).\n# All data on this site have been placed in the public domain by the\n# contributors.\n"
	record      = free + `data_7
loop_
_publ_author_name
'Someone, A.'
_journal_year 2000
_cod_database_code 7
_symmetry_space_group_name_H-M 'F d -3 m'
_cell_length_a 3.567
_cell_length_b 3.567
_cell_length_c 3.567
_cell_angle_alpha 90
_cell_angle_beta 90
_cell_angle_gamma 90
loop_
_symmetry_equiv_pos_as_xyz
x,y,z
x+1/2,y+1/2,z
x+1/2,y,z+1/2
x,y+1/2,z+1/2
loop_
_atom_site_label
_atom_site_fract_x
_atom_site_fract_y
_atom_site_fract_z
C1 0 0 0
C2 0.25 0.25 0.25
`
)

// laidOut is diamond twice, laid from its edge and read from a record, with a third left out.
func laidOut() (in WrittenStructures, pages map[string]string, files map[string][]byte) {
	in.Weights = Piece{Page: weightsPage, Revision: 1}
	in.Structures = []WrittenStructure{{
		Key: "laid", Name: "Laid", System: "Cubic", Pages: []string{"One"},
		Laid:    &WrittenCell{Element: "C", Group: "F d -3 m", Basis: [][3]float64{{}, {.25, .25, .25}}, Edge: "3.567", Piece: Piece{mineral, 2, "edge is 3.567"}},
		Density: WrittenRange{Least: "3.5", Most: "3.53", Piece: Piece{mineral, 2, "density = {{val|3.5|-|3.53"}},
		Pairs:   []WrittenPair{{"C", "C", 160, [2]int{4, 4}}}, Several: [3]int{2, 2, 1},
	}, {
		Key: "read", Name: "Read", System: "Isometric", Pages: []string{"Two"}, File: "7.cif", Sum: pinned.Sum([]byte(record)), Beyond: .01,
		Density: WrittenRange{Of: "3.51", Over: ".02", Under: ".01", Piece: Piece{mineral, 2, "3.51 (+.02 −.01)"}},
		Pairs:   []WrittenPair{{"C", "C", 160, [2]int{4, 4}}},
	}}
	in.Left = []struct{ Name, File, Why string }{{"Another", "8.cif", "too light"}}
	return in, map[string]string{weightsPage: saysWeight, mineral: saysMineral}, map[string][]byte{"7.cif": []byte(record)}
}

// FR-062, FR-063: a structure is made from what its sources say, its density worked out.
func TestStructuresAreMadeFromTheirSources(t *testing.T) {
	t.Parallel()
	in, pages, files := laidOut()
	all, err := Structures(in, pages, files)
	if err != nil {
		t.Fatal(err)
	}
	laid, read := all.Structures[0], all.Structures[1]
	if laid.Density.String() != read.Density.String() || laid.Density.String() != "3,516" {
		t.Errorf("%s and %s kg/m³", laid.Density, read.Density)
	}
	if read.Least.String() != "3,500" || read.Most.String() != "3,530" || laid.Least.Float() != 3500 {
		t.Errorf("%s to %s and from %s", read.Least, read.Most, laid.Least)
	}
	if read.Record != "7" || read.Year != "2000" || len(read.Authors) != 1 || read.Cell.Beyond != .01 || laid.Record != "" {
		t.Errorf("%+v", read)
	}
	if of := in.Revisions(); len(of) != 2 || of[weightsPage] != 1 || of[mineral] != 2 {
		t.Errorf("reads %v", of)
	}
}

// FR-063, C-7: what its source does not say is refused, whatever it is.
func TestABadSourceIsRefused(t *testing.T) {
	t.Parallel()
	again := func(in *WrittenStructures, files map[string][]byte, body string) {
		files["7.cif"], in.Structures[1].Sum = []byte(body), pinned.Sum([]byte(body))
	}
	for name, c := range map[string]struct {
		plant func(in *WrittenStructures, pages map[string]string, files map[string][]byte)
		want  error
	}{
		"another version of the file": {func(_ *WrittenStructures, _ map[string]string, files map[string][]byte) {
			files["7.cif"] = []byte(record + "\n")
		}, pinned.ErrChanged},
		"no file": {func(_ *WrittenStructures, _ map[string]string, files map[string][]byte) { delete(files, "7.cif") }, pinned.ErrChanged},
		"a file that is not free": {func(in *WrittenStructures, _ map[string]string, files map[string][]byte) {
			again(in, files, strings.TrimPrefix(record, free))
		}, nil},
		"a file of another number": {func(in *WrittenStructures, _ map[string]string, files map[string][]byte) {
			again(in, files, strings.Replace(record, "code 7", "code 9", 1))
		}, ErrStructure},
		"a wrong cell": {func(in *WrittenStructures, _ map[string]string, files map[string][]byte) {
			again(in, files, strings.ReplaceAll(record, "3.567", "3.6"))
		}, crystals.ErrStructure},
		"a wrong place": {func(in *WrittenStructures, _ map[string]string, files map[string][]byte) {
			again(in, files, strings.Replace(record, "C2 0.25 0.25 0.25", "C2 0.5 0 0", 1))
		}, ErrStructure},
		"an atom of an unknown weight": {func(in *WrittenStructures, _ map[string]string, files map[string][]byte) {
			again(in, files, strings.Replace(record, "C2", "Xx2", 1))
		}, nil},
		"a system there is not": {func(in *WrittenStructures, _ map[string]string, _ map[string][]byte) {
			in.Structures[0].System = "Amorphous"
		}, ErrStructure},
		"an edge not in its page": {func(in *WrittenStructures, _ map[string]string, _ map[string][]byte) {
			in.Structures[0].Laid.Edge = "3.568"
		}, ErrStructure},
		"words not in their page": {func(_ *WrittenStructures, pages map[string]string, _ map[string][]byte) { pages[mineral] = "" }, ErrStructure},
		"a density not in its words": {func(in *WrittenStructures, _ map[string]string, _ map[string][]byte) {
			in.Structures[0].Density.Most = "3.54"
		}, ErrStructure},
		"no weights": {func(_ *WrittenStructures, pages map[string]string, _ map[string][]byte) { delete(pages, weightsPage) }, ErrStructure},
		"too few neighbours": {func(in *WrittenStructures, _ map[string]string, _ map[string][]byte) {
			in.Structures[0].Pairs[0].Has = [2]int{6, 6}
		}, ErrStructure},
		"atoms that crowd":       {func(in *WrittenStructures, _ map[string]string, _ map[string][]byte) { in.Structures[0].Pairs = nil }, ErrStructure},
		"left out for no reason": {func(in *WrittenStructures, _ map[string]string, _ map[string][]byte) { in.Left[0].Why = "" }, ErrStructure},
		"left out and used":      {func(in *WrittenStructures, _ map[string]string, _ map[string][]byte) { in.Left[0].File = "7.cif" }, ErrStructure},
		"one page of two minerals": {func(in *WrittenStructures, _ map[string]string, _ map[string][]byte) {
			in.Structures[0].Pages = []string{"Two"}
		}, crystals.ErrStructure},
	} {
		in, pages, files := laidOut()
		c.plant(&in, pages, files)
		if _, err := Structures(in, pages, files); err == nil || c.want != nil && !errors.Is(err, c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
