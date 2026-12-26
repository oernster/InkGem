package sources

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"remarkablepro-common/domain/passage"

	"inkgem/internal/domain/gems"
)

// Written is what is kept by hand of the gemstones and the minerals: which pages at
// which revisions each is read from, its sentences and the rulings.
type Written struct {
	Pages   map[string]int64
	Stones  []WrittenStone
	Rulings []Ruling
	Records []Record
}

// WrittenStone is one of them.
type WrittenStone struct {
	ID, Name, Kind string
	Also           []string `json:",omitempty"`
	// Of is the ID of its mineral, Family what it stands under.
	Of, Family string `json:",omitempty"`
	Gem        bool   `json:",omitempty"`
	Species    bool   `json:",omitempty"`
	// Article is what it is read about in, Box the page whose box is its own.
	Article string
	Box     string `json:",omitempty"`
	// Smith is its name in Herbert Smith's table of dispersions.
	Smith string `json:",omitempty"`

	What, Coloured, Formation, Places, Naming Quote
	// Told are figures, colours and formulas that an article gives in its sentences
	// and not in a box, by the name of the box's field.
	Told    map[string]Told `json:",omitempty"`
	Picture *WrittenPicture `json:",omitempty"`
}

// Told is a figure with the sentences it stands in.
type Told struct {
	Shows string
	Quote
}

// The kinds as they are written.
var kindOf = map[string]gems.Kind{"variety": gems.Variety, "mineral": gems.Mineral, "group": gems.Group, "rock": gems.Rock, "mineraloid": gems.Mineraloid, "organic": gems.Organic, "made": gems.Made}

// The sources of a dispersion that no article's box gives.
const (
	smithSays  = "G. F. Herbert Smith, 1919"
	recordSays = "refractiveindex.info"
)

// ErrGem is a stone that cannot be made as it is written.
var ErrGem = errors.New("the stone is not as written")

// Gems makes the stones from the articles' texts and Herbert Smith's table. passed
// is what the boxes hold in a field of figures that is no figure.
func Gems(in Written, pages map[string]string, smith Smith) (all []gems.Stone, passed []string, err error) {
	fail := func(fault error) { err = errors.Join(err, fault) }
	boxes, plain := map[string]box{}, map[string]box{}
	names := in.boxed()
	for _, page := range names {
		b, over, fault := readBox(page, pages[page], in.Rulings)
		boxes[page], passed = b, append(passed, over...)
		fail(fault)
		plain[page], _, _ = readBox(page, pages[page], nil)
	}
	of := map[string]WrittenStone{}
	for _, w := range in.Stones {
		of[w.ID] = w
	}
	clashes := func(boxes map[string]box) (out []clash) {
		for _, page := range names {
			out = append(append(out, boxes[page].clashes()...), boxes[page].against(in.Records)...)
		}
		for _, w := range in.Stones {
			if up := of[w.Of]; w.Kind == "variety" && w.Box != "" && up.Box != "" {
				out = append(out, boxes[w.Box].within(boxes[up.Box])...)
			}
		}
		return out
	}
	for _, c := range clashes(boxes) {
		if r := rulings(in.Rulings).of(c.page, c.field); r != nil && r.Stands {
			continue
		}
		fail(fmt.Errorf("%w: %s: %s: %s", ErrContradiction, c.page, c.field, c.says))
	}
	unruled := clashes(plain)
	for _, r := range in.Rulings {
		clashing := slices.ContainsFunc(unruled, func(c clash) bool { return c.page == r.Page && c.field == r.Field })
		fail(r.stands(boxes[r.Page], clashing, in.Records, boxes, smith))
	}
	m := gemMaker{in: in, boxes: boxes, smith: smith, of: of, made: map[string]*gems.Stone{}}
	for _, w := range in.Stones {
		s, fault := m.stone(w.ID)
		if fault != nil {
			fail(fmt.Errorf("%s: %w", w.ID, fault))
			continue
		}
		all = append(all, *s)
	}
	return all, passed, err
}

// boxed are the pages whose boxes are read: those of the stones and those that a
// ruling is on or rests on.
func (w Written) boxed() []string {
	of := map[string]bool{}
	for _, s := range w.Stones {
		of[s.Box] = true
	}
	for _, r := range w.Rulings {
		of[r.Page] = true
		if r.Against != nil && r.Against.Field != "" {
			of[r.Against.From] = true
		}
	}
	delete(of, "")
	return slices.Sorted(maps.Keys(of))
}

type gemMaker struct {
	in    Written
	boxes map[string]box
	smith Smith
	of    map[string]WrittenStone
	made  map[string]*gems.Stone
}

// stone makes one after the mineral it is of.
func (m gemMaker) stone(id string) (*gems.Stone, error) {
	if s := m.made[id]; s != nil {
		return s, nil
	}
	w, has := m.of[id]
	kind, known := kindOf[w.Kind]
	if !has || !known {
		return nil, fmt.Errorf("%w: %q of kind %q", ErrGem, id, w.Kind)
	}
	b := m.boxes[w.Box]
	s := &gems.Stone{ID: id, Name: w.Name, Also: w.Also, Kind: kind, Gem: w.Gem, Species: w.Species, Of: w.Of, Family: w.Family,
		Article: w.Article, Revision: m.in.Pages[w.Article], Words: b.words, Figures: b.figures, Rays: b.rays, Strained: b.strained}
	for field, told := range w.Told {
		if err := m.tell(s, field, told); err != nil {
			return nil, err
		}
	}
	if err := m.disperse(s, w); err != nil {
		return nil, err
	}
	if w.Of != "" {
		up, err := m.stone(w.Of)
		if err != nil {
			return nil, err
		}
		if kind == gems.Variety || kind == gems.Made {
			inherit(s, up)
		}
	}
	s.Colours = gems.Named(s.Words[gems.Colouring].Text)
	s.What, s.Coloured, s.Formation, s.Places, s.Naming = m.said(w, w.What), m.said(w, w.Coloured), m.said(w, w.Formation), m.said(w, w.Places), m.said(w, w.Naming)
	if w.Picture != nil {
		s.Picture = &gems.Picture{File: w.Picture.File, Page: w.Picture.Page, Maker: w.Picture.Maker, Licence: w.Picture.Licence}
	}
	if s.Revision == 0 || len(s.What.Sentences) == 0 || s.Gem && s.Family == "" {
		return nil, fmt.Errorf("%w: it lacks its article, its words or its family", ErrGem)
	}
	m.made[id] = s
	return s, nil
}

// tell gives a stone a figure, a colour or a formula that its article tells in a
// sentence.
func (m gemMaker) tell(s *gems.Stone, field string, told Told) error {
	says := strings.Join(told.Says, " ")
	for _, n := range numbers.FindAllString(onLine(told.Shows), -1) {
		if !strings.Contains(onLine(says), n) {
			return fmt.Errorf("%w: its sentence does not say %s", ErrGem, n)
		}
	}
	for _, c := range gems.Named(told.Shows) {
		if !slices.Contains(gems.Named(says), c) {
			return fmt.Errorf("%w: its sentence does not say %s", ErrGem, c)
		}
	}
	if w := slices.Index(wordKeys[:], field); w >= 0 {
		s.Words[w] = gems.Said{Text: told.Shows}
		return nil
	}
	at := slices.IndexFunc(fieldKeys[:], func(keys []string) bool { return keys[0] == field })
	if at < 0 {
		return fmt.Errorf("%w: a figure called %q", ErrGem, field)
	}
	all, err := ranges(told.Shows)
	s.Figures[at] = gems.Figure{Ranges: all}
	return err
}

// disperse gives a stone the dispersion of Herbert Smith's table or of a record,
// where its article has none.
func (m gemMaker) disperse(s *gems.Stone, w WrittenStone) (err error) {
	held := &s.Figures[gems.Dispersion]
	if held.Known() {
		return nil
	}
	if w.Smith != "" {
		if m.smith.Dispersion[w.Smith] == "" {
			return fmt.Errorf("%w: no %s in Herbert Smith's table", ErrGem, w.Smith)
		}
		held.From = smithSays
		if name := gems.Within(w.Smith); !strings.Contains(name, gems.Within(w.Name)) {
			held.Of = name
		}
		held.Ranges, err = ranges(m.smith.Dispersion[w.Smith])
		return err
	}
	for _, r := range m.in.Records {
		if r.Page == w.Box && r.Dispersion != "" {
			held.From = recordSays
			held.Ranges, err = ranges(r.Dispersion)
		}
	}
	return err
}

// inherit gives a variety what is held of its mineral alone, under the mineral's
// name (FR-025). Its colour is its own.
func inherit(s, up *gems.Stone) {
	name := gems.Within(up.Name)
	for i, said := range up.Words {
		if s.Words[i] == (gems.Said{}) && said.Text != "" && gems.Word(i) != gems.Colouring {
			s.Words[i] = gems.Said{Text: said.Text, Of: cmp.Or(said.Of, name)}
		}
	}
	for i, held := range up.Figures {
		if !s.Figures[i].Known() && s.Figures[i].Left == "" && held.Known() {
			held.Of = cmp.Or(held.Of, name)
			s.Figures[i] = held
		}
	}
	if s.Rays == gems.Untold {
		s.Rays, s.Strained = up.Rays, up.Strained
	}
}

// said is a passage of the stone's article or of the page it names.
func (m gemMaker) said(w WrittenStone, q Quote) passage.Passage {
	if len(q.Says) == 0 {
		return passage.Passage{}
	}
	from := cmp.Or(q.From, w.Article)
	return passage.Passage{Article: from, Revision: m.in.Pages[from], Sentences: q.Says}
}

// GemPassages are every sentence quoted, by what each is about: those shown and
// those that figures, colours and rulings rest on. All of them are held to their
// articles.
func GemPassages(in Written) map[string]passage.Passage {
	out := map[string]passage.Passage{}
	m := gemMaker{in: in}
	for _, w := range in.Stones {
		add := func(what string, q Quote) {
			if len(q.Says) > 0 {
				out[w.ID+", "+what] = m.said(w, q)
			}
		}
		add("what it is", w.What)
		add("its colour", w.Coloured)
		add("how it forms", w.Formation)
		add("where it is found", w.Places)
		add("its name", w.Naming)
		for field, t := range w.Told {
			add(field, t.Quote)
		}
	}
	for _, r := range in.Rulings {
		if q := r.Against; q != nil && len(q.Says) > 0 && q.Field == "" {
			out["the ruling on "+r.Page+", "+r.Field] = m.said(WrittenStone{Article: r.Page}, *q)
		}
	}
	return out
}
