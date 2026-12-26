package packed

import (
	"encoding/json"
	"errors"
	"image"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"inkgem/internal/domain/gems"
	"inkgem/internal/infrastructure/sources"
)

func atlas(t *testing.T) *gems.Atlas {
	t.Helper()
	a, err := Gems()
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func names(all []*gems.Stone) (out []string) {
	for _, s := range all {
		out = append(out, s.Name)
	}
	return out
}

// There are 60 gemstones at least, ruby and sapphire are in one family, no family
// has one stone alone and the last three hold what is no mineral (FR-020).
func TestTheFamilies(t *testing.T) {
	t.Parallel()
	const fewest = 60
	a := atlas(t)
	if n := len(a.Gemstones()); n < fewest {
		t.Errorf("%d gemstones", n)
	}
	var called []string
	for _, f := range a.Families() {
		called = append(called, f.Name)
		if len(f.Stones) < 2 {
			t.Errorf("%s holds %v alone", f.Name, names(f.Stones))
		}
	}
	if last := called[len(called)-3:]; !slices.Equal(last, []string{"Rocks and mineraloids", "Organic gems", "Stones made by people"}) {
		t.Errorf("the last families are %q", last)
	}
	if ruby, sapphire := a.Stone("ruby"), a.Stone("sapphire-blue"); ruby.Family != sapphire.Family {
		t.Errorf("ruby is under %s and sapphire under %s", ruby.Family, sapphire.Family)
	}
}

// The rare and the collectors' stones are gemstones like any other; red beryl
// says why it is no longer called bixbite (FR-020 and FR-014).
func TestTheRareStones(t *testing.T) {
	t.Parallel()
	a := atlas(t)
	for _, id := range []string{"red-beryl", "pezzottaite", "musgravite", "painite", "grandidierite", "jeremejevite", "poudretteite", "hibonite", "tugtupite", "phosphophyllite", "ekanite", "maw-sit-sit"} {
		s := a.Stone(id)
		if s == nil || !slices.Contains(a.Gemstones(), s) || s.Family == "" || s.What.Text() == "" {
			t.Errorf("%s is not among the gemstones: %+v", id, s)
		}
	}
	red, bixbyite := a.Stone("red-beryl"), a.Stone("bixbyite")
	if red.Of != "beryl" || !slices.Contains(red.Also, "Bixbite") || !strings.Contains(red.Naming.Text(), "bixbyite") {
		t.Errorf("red beryl is of %s, also %q, named %q", red.Of, red.Also, red.Naming.Text())
	}
	if !slices.Contains(a.Minerals(), bixbyite) || slices.Contains(a.Gemstones(), bixbyite) || bixbyite.CrystalSystem() != a.Stone("diamond").CrystalSystem() {
		t.Errorf("bixbyite is %+v", bixbyite)
	}
}

// Every stone has a photograph in its two sizes or else a crystal system or the word
// that says what it is (FR-021); no photograph is without its stone.
func TestThePhotographs(t *testing.T) {
	t.Parallel()
	a := atlas(t)
	files, err := fs.ReadDir(gemFiles, "data/gems")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, s := range a.Stones {
		if s.Picture == nil {
			if s.CrystalSystem() == "" && a.Described(&s) == "" {
				t.Errorf("%s has nothing to show", s.ID)
			}
			continue
		}
		n++
		if s.Picture.Maker == "" || s.Picture.Licence == "" || !strings.HasPrefix(s.Picture.Page, "http") {
			t.Errorf("%s is credited %+v", s.ID, s.Picture)
		}
		for small, room := range map[bool]image.Point{false: sources.WholeRoom, true: sources.SmallRoom} {
			img, err := GemPicture(s.ID, small)
			if err != nil {
				t.Errorf("%s: %v", s.ID, err)
				continue
			}
			if at := img.Bounds().Size(); at.X > room.X || at.Y > room.Y {
				t.Errorf("%s is %v, more than its room %v", s.ID, at, room)
			}
		}
	}
	const sizes = 2
	if len(files) != sizes*n {
		t.Errorf("%d files for %d photographs", len(files), n)
	}
	if _, err := GemPicture("none", true); err == nil {
		t.Error("there is a photograph of nothing")
	}
}

// Emerald is a variety of beryl; opal a mineraloid of no crystal system (FR-022).
func TestWhatEachIs(t *testing.T) {
	t.Parallel()
	a := atlas(t)
	if got := a.Described(a.Stone("emerald")); got != "A variety of beryl" && got != "a variety of beryl" {
		t.Errorf("emerald is %q", got)
	}
	opal := a.Stone("opal")
	if got := a.Described(opal); !strings.EqualFold(got, "a mineraloid") || opal.CrystalSystem() != "" {
		t.Errorf("opal is %q, %q", got, opal.CrystalSystem())
	}
}

// Every figure and word held of a stone stands in its sheet and none that is not
// (FR-023).
func TestTheSheetHoldsEveryFigure(t *testing.T) {
	t.Parallel()
	for _, s := range atlas(t).Stones {
		held, told := 0, 0
		for _, w := range s.Words {
			if w.Text != "" || w.Left != "" {
				held++
			}
		}
		for _, f := range s.Figures {
			if f.Known() || f.Left != "" {
				held++
			}
		}
		for _, part := range s.Sheet() {
			told += len(part.Rows)
		}
		if held != told {
			t.Errorf("%s: %d told of %d held", s.ID, told, held)
		}
	}
}

// The figures of the acceptance lines, as the pages give them (FR-024, FR-025 and
// FR-029).
func TestTheFiguresShown(t *testing.T) {
	t.Parallel()
	a := atlas(t)
	for _, c := range []struct {
		id       string
		field    gems.Field
		text, of string
	}{
		{"beryl", gems.Hardness, "7.5 to 8.0", ""},
		{"emerald", gems.Index, "1.564 to 1.595; 1.568 to 1.602", ""},
		{"emerald", gems.Dispersion, "0.014", "beryl"},
		{"moissanite", gems.Index, "ordinary ray 2.654", ""},
		{"moissanite", gems.Birefringence, "", ""},
		{"jasper", gems.Index, "1.54", ""},
		{"taaffeite", gems.Birefringence, "", ""},
	} {
		held := a.Stone(c.id).Figures[c.field]
		if held.String() != c.text || held.Of != c.of {
			t.Errorf("%s: %s is %q of %q, not %q of %q", c.id, c.field, held, held.Of, c.text, c.of)
		}
	}
	if left := a.Stone("moissanite").Figures[gems.Index].Left; !strings.Contains(left, "2.967") || !strings.Contains(left, "2.69") {
		t.Errorf("of moissanite's index is said %q", left)
	}
}

// Diamond is the hardest; every gemstone is in the ranking by each figure, those
// without it at its foot (FR-027).
func TestTheRanking(t *testing.T) {
	t.Parallel()
	a := atlas(t)
	for f := range gems.Fields {
		r := a.Rank(f)
		if n := len(r.Rows) + len(r.None) + len(r.NotKnown); n != len(a.Gemstones()) {
			t.Errorf("%s ranks %d of %d", f, n, len(a.Gemstones()))
		}
	}
	if first := a.Rank(gems.Hardness).Rows[0]; !strings.Contains(first.Stone.Name, "iamond") {
		t.Errorf("the hardest is %s", first.Stone.Name)
	}
}

// Four stones side by side; none has an empty place (FR-026).
func TestTheComparison(t *testing.T) {
	t.Parallel()
	for _, row := range atlas(t).Compare("emerald", "ruby", "diamond", "tanzanite") {
		if len(row.Cells) != gems.MostBeside || slices.ContainsFunc(row.Cells, func(s gems.Said) bool { return s.Text == "" }) {
			t.Errorf("%s: %v", row.Name, row.Cells)
		}
	}
}

// Beryl's row names its gemstones; diamond and graphite are both carbon; every
// gemstone that is of a mineral leads to one in the list (FR-030).
func TestTheMinerals(t *testing.T) {
	t.Parallel()
	a := atlas(t)
	if got := names(a.GemstonesOf("beryl")); !slices.Contains(got, "Emerald") || !slices.Contains(got, "Aquamarine") {
		t.Errorf("beryl's gemstones are %q", got)
	}
	if d, g := a.Stone("diamond"), a.Stone("graphite"); d.Words[gems.Formula].Text != "C" || g.Words[gems.Formula].Text != "C" {
		t.Error("diamond and graphite are not both carbon")
	}
	listed := a.Minerals()
	for _, s := range a.Gemstones() {
		top := s
		for a.Stone(top.Of) != nil && !top.Species {
			top = a.Stone(top.Of)
		}
		if s.Kind <= gems.Group && !slices.Contains(listed, top) {
			t.Errorf("%s leads to no mineral", s.Name)
		}
	}
	for _, m := range listed {
		if m.CrystalSystem() == "" {
			t.Errorf("%s has no crystal system", m.Name)
		}
	}
}

// What is typed finds a stone by its name, another name, its formula or the
// American spelling (FR-014, FR-015 and FR-032).
func TestFindingAStone(t *testing.T) {
	t.Parallel()
	a := atlas(t)
	first := func(typed, want string) {
		if got := names(a.Find(typed)); len(got) == 0 || got[0] != want {
			t.Errorf("%q finds %q, not %q first", typed, got, want)
		}
	}
	first("beryl", "Beryl")
	first("al2o3", "Corundum")
	first("bixbite", "Red beryl")
	first("bixbyite", "Bixbyite")
	for typed, want := range map[string][]string{"beryl": {"Emerald", "Aquamarine"}, "olivine": {"Peridot"}, "jade": {"Jadeite", "Nephrite"}, "colorless": {"Colourless sapphire"}} {
		got := names(a.Find(typed))
		for _, w := range want {
			if !slices.Contains(got, w) {
				t.Errorf("%q finds %q without %s", typed, got, w)
			}
		}
	}
	if got := a.Find("zzz"); len(got) != 0 {
		t.Errorf("zzz finds %q", names(got))
	}
}

// Every sentence shown stands in an article at a revision (FR-022).
func TestEverySentenceHasItsArticle(t *testing.T) {
	t.Parallel()
	for _, s := range atlas(t).Stones {
		if len(s.What.Sentences) == 0 {
			t.Errorf("%s has no words", s.ID)
		}
		for _, p := range []struct {
			article  string
			revision int64
			says     []string
		}{{s.What.Article, s.What.Revision, s.What.Sentences}, {s.Coloured.Article, s.Coloured.Revision, s.Coloured.Sentences}, {s.Formation.Article, s.Formation.Revision, s.Formation.Sentences},
			{s.Places.Article, s.Places.Revision, s.Places.Sentences}, {s.Naming.Article, s.Naming.Revision, s.Naming.Sentences}} {
			if len(p.says) > 0 && (p.article == "" || p.revision == 0) {
				t.Errorf("%s: %q stands nowhere", s.ID, p.says)
			}
		}
	}
}

// A file that is not there, that is no list, that is empty or whose stone is of
// nothing is refused.
func TestReadingWhatIsNotTheAtlas(t *testing.T) {
	t.Parallel()
	for name, raw := range map[string]string{"none": "", "no list": "{", "empty": "[]", "of nothing": `[{"ID":"a","Kind":1,"Of":"b"}]`, "of no mineral": `[{"ID":"a","Kind":0}]`, "no kind": `[{"ID":"a","Kind":99}]`} {
		in := fstest.MapFS{}
		if raw != "" {
			in[GemsFile] = &fstest.MapFile{Data: []byte(raw)}
		}
		if _, err := ReadGems(in); !errors.Is(err, ErrGems) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// What is written is read again; a photograph of an earlier list is gone; a folder
// that cannot be is reported.
func TestWritingTheStones(t *testing.T) {
	t.Parallel()
	data := t.TempDir()
	old := filepath.Join(data, gemsFolder, "old.jpg")
	if err := errors.Join(os.MkdirAll(filepath.Dir(old), 0o755), os.WriteFile(old, []byte("x"), 0o644)); err != nil {
		t.Fatal(err)
	}
	stones := []gems.Stone{{ID: "a", Name: "A", Kind: gems.Mineral}}
	if err := WriteGems(data, stones, map[string]Photographed{"a": {Whole: []byte("w"), Small: []byte("s")}}); err != nil {
		t.Fatal(err)
	}
	a, err := ReadGems(os.DirFS(data))
	if err != nil || a.Stone("a") == nil {
		t.Fatal(err)
	}
	got, _ := filepath.Glob(filepath.Join(data, gemsFolder, "*"))
	if len(got) != 2 {
		t.Errorf("the folder holds %q", got)
	}
	if raw, _ := os.ReadFile(filepath.Join(data, GemsFile)); !json.Valid(raw) {
		t.Error("what is written is no JSON")
	}
	file := filepath.Join(data, "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := WriteGems(file, stones, nil); err == nil {
		t.Error("a folder inside a file is made")
	}
	if err := WriteGems(data, stones, map[string]Photographed{"no/such": {}}); err == nil {
		t.Error("a photograph is written into no folder")
	}
}
