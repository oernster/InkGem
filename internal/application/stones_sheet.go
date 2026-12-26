package application

import (
	"fmt"
	"net/url"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"

	"inkgem/internal/domain/gems"
)

// SheetPage is every figure and word held of a stone (FR-023). Back is the button to its own
// page and Mineral that to what it is made of; empty where that is the page behind it.
type SheetPage struct {
	Groups        []atlas.Group
	Back, Mineral string
	// Light says that its index was measured over the colours.
	Light bool
}

// TheGemstoneFigures and TheMineralFigures are that page for the gemstone showing and for
// the mineral.
func (d *Desk) TheGemstoneFigures() SheetPage {
	s := d.gemstone()
	page := SheetPage{Groups: d.sheet(s), Back: s.Name, Light: d.isLit(lightOf(s))}
	if of := d.mineralOf(s); of != nil && of != s {
		page.Mineral = of.Name
	}
	return page
}

func (d *Desk) TheMineralFigures() SheetPage {
	s := d.mineral()
	return SheetPage{Groups: d.sheet(s), Back: s.Name, Light: d.isLit(lightOf(s))}
}

// sheet is what is held of a stone as the page has it: each figure with the condition it
// holds for, whose it is, where it is from if that is not its article and what was left out
// of it (FR-023, FR-025, FR-029).
func (d *Desk) sheet(s *gems.Stone) (out []atlas.Group) {
	for _, sec := range s.Sheet() {
		group := atlas.Group{Title: sec.Name}
		for _, r := range sec.Rows {
			told := r.Cells[0]
			row := atlas.Row{Label: r.Name, Note: ofMineral(told.Of), Value: told.Text}
			for f := range gems.Fields {
				if f.String() == r.Name {
					row.Note = noted(conditions[f], row.Note)
					if source := s.Figures[f].From; source != "" {
						row.Value += ". From " + from(source)
					}
				}
			}
			if r.Under != "" {
				row.Value += ". Left out: " + r.Under
			}
			group.Rows = append(group.Rows, row)
		}
		out = append(out, group)
	}
	return append(withRays(out, raysInside(s)), inWords(s)...)
}

// lightPart is the part of the page that how many a ray becomes belongs to.
const lightPart = "Light"

// withRays puts that after the indices and the gap between them.
func withRays(of []atlas.Group, rays []atlas.Row) []atlas.Group {
	if len(rays) == 0 {
		return of
	}
	i := slices.IndexFunc(of, func(g atlas.Group) bool { return g.Title == lightPart })
	if i < 0 {
		return append(of, atlas.Group{Title: lightPart, Rows: rays})
	}
	at := 0
	for j, r := range of[i].Rows {
		if r.Label == gems.Index.String() || r.Label == gems.Birefringence.String() {
			at = j + 1
		}
	}
	of[i].Rows = slices.Insert(of[i].Rows, at, rays...)
	return of
}

// raysInside says how many a ray becomes, where a source tells.
func raysInside(s *gems.Stone) []atlas.Row {
	switch {
	case s.Rays == gems.Untold:
		return nil
	case s.Strained:
		return []atlas.Row{atlas.Plain("Rays inside", s.Rays.String()+"; strain in it often makes two")}
	}
	return []atlas.Row{atlas.Plain("Rays inside", s.Rays.String())}
}

// inWords is what its article says at length: all of it, since a stone's page has room for
// some alone.
func inWords(s *gems.Stone) []atlas.Group {
	group := atlas.Group{Title: "In words"}
	for _, p := range []struct {
		label string
		words []string
	}{
		{"What it is", s.What.Sentences}, {"What gives it its colour", s.Coloured.Sentences}, {"How it forms", s.Formation.Sentences},
		{"Where it is found", s.Places.Sentences}, {"Its name", s.Naming.Sentences},
	} {
		if len(p.words) > 0 {
			group.Rows = append(group.Rows, atlas.Plain(p.label, strings.Join(p.words, " ")))
		}
	}
	if len(group.Rows) == 0 {
		return nil
	}
	return []atlas.Group{group}
}

// commons is where most of the photographs are kept.
const commons = "commons.wikimedia.org"

// behindStones is what About these figures says of some stones: the sources, the conditions
// and what was left out, then each stone's article and photograph (FR-004).
func (d *Desk) behindStones(all []*gems.Stone) []string {
	words := []string{
		"The figures and the words are from the articles of Wikipedia named below, each as it stood at its revision, under CC BY-SA 4.0. The words are whole sentences, unchanged. A figure that an article does not have is not known.",
		"The dispersions marked with his name are from G. F. Herbert Smith, Gem-Stones, 1919: the gap between the index for the Sun's line G and that for its line B. A few are worked out from " + indexDatabase + ".",
		"Hardness is on Mohs' scale, whose steps are an order and not equal: it says what scratches what and nothing of a blow. Specific gravity is the weight of a stone against that of the same room of water. An index is for yellow light unless its source says otherwise.",
		"A figure marked as of a mineral was measured on that mineral, since the article on the gemstone has none of its own. A range is given as its source gives it.",
		"Where a source contradicts itself or a measured record, the part that agrees is shown. What was left out is told here and among all the figures of the stone.",
	}
	for _, s := range all {
		words = append(words, behindStone(s))
	}
	return words
}

func behindStone(s *gems.Stone) string {
	words := fmt.Sprintf("%s: %s, revision %d.", s.Name, s.Article, s.Revision)
	said := map[string]bool{s.Article: true}
	for _, p := range []struct {
		article  string
		revision int64
	}{
		{s.What.Article, s.What.Revision}, {s.Coloured.Article, s.Coloured.Revision}, {s.Formation.Article, s.Formation.Revision},
		{s.Places.Article, s.Places.Revision}, {s.Naming.Article, s.Naming.Revision},
	} {
		if p.article != "" && !said[p.article] {
			said[p.article] = true
			words += fmt.Sprintf(" Some words: %s, revision %d.", p.article, p.revision)
		}
	}
	for f, held := range s.Figures {
		if held.Left != "" {
			words += " Left out of its " + gems.Within(gems.Field(f).String()) + ": " + held.Left + "."
		}
	}
	for w, held := range s.Words {
		if held.Left != "" {
			words += " Left out of its " + gems.Within(gems.Word(w).String()) + ": " + held.Left + "."
		}
	}
	if p := s.Picture; p != nil {
		words += " Photograph: " + p.File + ", " + keptAt(p.Page) + ", by " + p.Maker + ", " + p.Licence + "."
	}
	return words
}

// keptAt is where a photograph's page is: Wikimedia Commons finds it by its file's name;
// elsewhere its address does.
func keptAt(page string) string {
	at, err := url.Parse(page)
	if err != nil || at.Host == commons {
		return "Wikimedia Commons"
	}
	return at.Host + at.Path
}
