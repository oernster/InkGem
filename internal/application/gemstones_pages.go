package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"

	"inkgem/internal/domain/gems"
)

// FamilyPart is as many gemstones of one family as stand side by side; FamilyRow those of
// one or of several families that share a row.
type (
	FamilyPart struct {
		Title string
		Of    []GemstoneTile
	}
	FamilyRow []FamilyPart
)

func (r FamilyRow) long() (n int) {
	for _, p := range r {
		n += len(p.Of)
	}
	return n
}

// FamiliesPage is every gemstone by its family (FR-020). Chosen is the row of the one last
// looked at; Picking that one is being picked for those side by side.
type FamiliesPage struct {
	Rows    []FamilyRow
	Chosen  int
	Picking bool
}

// acrossARow is how many gemstones stand side by side in both layouts.
const acrossARow = 4

// TheFamilies is that page. A family that has room beside the one before it shares its row.
func (d *Desk) TheFamilies() FamiliesPage {
	at := d.page.Gemstones
	return d.families(at.View == PickGemstone, at.Stone, at.beside()...)
}

// families is that page with near as the one last looked at. While one is picked, those of on
// are marked.
func (d *Desk) families(picking bool, near string, on ...string) (page FamiliesPage) {
	page.Picking = picking
	for _, f := range d.Stones.Families() {
		rows := slices.Collect(slices.Chunk(f.Stones, acrossARow))
		for i, some := range rows {
			part := FamilyPart{Title: f.Name}
			if i > 0 {
				part.Title = fmt.Sprintf("%s: %d of %d", f.Name, i+1, len(rows))
			}
			if last := len(page.Rows) - 1; last < 0 || page.Rows[last].long()+len(some) > acrossARow {
				page.Rows = append(page.Rows, nil)
			}
			at := len(page.Rows) - 1
			for _, s := range some {
				tile := d.gemstoneTile(s)
				tile.On = picking && slices.Contains(on, s.ID)
				if s.ID == near {
					page.Chosen = at
				}
				part.Of = append(part.Of, tile)
			}
			page.Rows[at] = append(page.Rows[at], part)
		}
	}
	return page
}

// GemstonePage is one gemstone (FR-022).
type GemstonePage struct {
	Likeness
	Name, Credit string
	// What is what it is; Look its colours and its lustre, Brief those in fewer words.
	What, Look, Brief string
	Formula           atlas.Row
	Rows              []atlas.Row
	// Words are whole passages, the first that must stand on the page before those that
	// do where there is room. All are among its figures.
	Words []string
	Must  int
	Note  string
	// Mineral is the button to what it is made of; empty for what is made of none. Light
	// says that its index was measured over the colours.
	Mineral string
	Light   bool
	Links   []StoneLink
}

// trueColour is said on each gemstone's page.
const trueColour = "The panel cannot show a stone's true colour."

// TheGemstone is that page.
func (d *Desk) TheGemstone() GemstonePage {
	s := d.gemstone()
	page := GemstonePage{
		Likeness: d.gemstoneShown(s), Name: s.Name, What: sentence(d.Stones.Described(s)), Formula: d.worded(s, gems.Formula),
		Words: passagesOf(s), Must: len(passages(s.What, s.Coloured)), Note: trueColour, Light: d.isLit(lightOf(s)),
		Links: d.linksOf(s),
	}
	page.Credit = pictureCredit(s, page.Likeness)
	page.Look, page.Brief = looks(s)
	if len(s.Coloured.Sentences) == 0 && !colourless(s) {
		page.Note += " What gives it its own: " + gems.NotKnown + "."
	}
	if row, shown := d.systemRow(s); shown {
		page.Rows = append(page.Rows, row)
	}
	for f := range gems.Fields {
		page.Rows = append(page.Rows, d.figured(s, f))
	}
	if of := d.mineralOf(s); of != nil {
		page.Mineral = of.Name
	}
	return page
}

// looks are a stone's colours and its lustre as its source has them, then in fewer words.
func looks(s *gems.Stone) (whole, brief string) {
	colour, lustre := s.Words[gems.Colouring], s.Words[gems.Lustre]
	said := func(w gems.Said) string {
		if w.Of == "" {
			return w.Text
		}
		return w.Text + " (" + ofMineral(w.Of) + ")"
	}
	if colour.Text != "" && len(gems.Named(colour.Text)) == 0 { // as "various" is
		colour.Text = "colours: " + gems.Within(colour.Text)
	}
	shine := ""
	switch {
	case lustre.Text == "":
	case strings.ContainsAny(lustre.Text, ",;"):
		shine = "lustre " + gems.Within(said(lustre))
	default:
		shine = gems.Within(lustre.Text) + " lustre"
		if of := ofMineral(lustre.Of); of != "" {
			shine += " (" + of + ")"
		}
	}
	var named []string
	for _, c := range s.Colours {
		named = append(named, c.String())
	}
	join := func(parts ...string) string {
		return sentence(strings.Join(slices.DeleteFunc(parts, func(p string) bool { return p == "" }), "; "))
	}
	return join(said(colour), shine), join(atlas.InARow(named), shine)
}

// mineralOf is what a stone is made of: itself where it is a mineral; nil where there is none.
func (d *Desk) mineralOf(s *gems.Stone) *gems.Stone {
	for up := s; up != nil; up = d.Stones.Stone(up.Of) {
		if up.Species {
			return up
		}
	}
	return nil
}

// ItsMineral goes to what the gemstone showing is made of, ItsLight to a ray in it. Each is
// a button only where there is one.
func (d *Desk) ItsMineral() {
	if of := d.mineralOf(d.gemstone()); of != nil {
		d.SeeMineral(of.ID)
	}
}

func (d *Desk) ItsLight() { d.LightIn(lightOf(d.gemstone())) }

// BesideOthers sets the gemstone showing side by side with those that stand there: it
// takes the last place where all are taken.
func (d *Desk) BesideOthers() {
	at := &d.page.Gemstones
	if ids := at.beside(); !slices.Contains(ids, at.Stone) {
		at.setBeside(append(ids[:min(len(ids), gems.MostBeside-1)], at.Stone))
	}
	at.View = SideBySide
}
