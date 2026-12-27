package application

import (
	"cmp"
	"fmt"
	"slices"

	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/treatments"
)

// TreatedTo is what a button on a stone's page leads to.
type TreatedTo int

const (
	ToTreatment TreatedTo = iota
	ToInclusion
	ToWay
	ToStandIns // At is the stone itself
)

// TreatedLink is one of those buttons: the thing in place At of its list.
type TreatedLink struct {
	Name string
	To   TreatedTo
	At   int
}

// TreatedRow is what is said of the stone with the names of what it is said of; none for what
// has no page of its own.
type TreatedRow struct {
	Of    []TreatedLink
	Words string
}

// TreatedGroup is one of the four parts of the page.
type TreatedGroup struct {
	Title string
	Rows  []TreatedRow
}

// TreatedPage is all that is told of one stone: how it is changed, what lies inside it, how it
// is grown and what stands in for it, in that order.
type TreatedPage struct {
	Name string
	Likeness
	Groups [4]TreatedGroup
}

// made stands for a sentence that says what to mix, which is not passed on (FR-104).
const made = "Its article tells of it being made. InkGem gives no mixture."

// TheTreated is that page.
func (d *Desk) TheTreated() TreatedPage {
	s := d.Stones.Stone(d.page.Treatments.Stone)
	of := d.Treated.Of(s.ID)
	page := TreatedPage{Name: s.Name, Likeness: d.gemstoneShown(s), Groups: [4]TreatedGroup{
		{"Treatments", treatedRows(of.Treatments, d.Treated.Treatments, ToTreatment)},
		{"Inside it", treatedRows(of.Inclusions, d.Treated.Inclusions, ToInclusion)},
		{"Grown by", treatedRows(of.Ways, d.Treated.Ways, ToWay)},
		{"Stands in for it", nil},
	}}
	grown, copies := &page.Groups[2], &page.Groups[3]
	switch {
	case of.Never != nil:
		grown.Title, grown.Rows = "Never grown", []TreatedRow{{Words: of.Never.Says.Text}}
	case of.Otherwise != nil:
		grown.Rows = append(grown.Rows, TreatedRow{Words: cmp.Or(of.Otherwise.Says.Text, made)})
	}
	for _, l := range pairLines(of.Pairs) {
		row := TreatedRow{Words: l.words}
		for _, name := range l.names {
			row.Of = append(row.Of, TreatedLink{name, ToStandIns, d.numbered(s)})
		}
		copies.Rows = append(copies.Rows, row)
	}
	for i := range page.Groups {
		if g := &page.Groups[i]; len(g.Rows) == 0 {
			g.Rows = []TreatedRow{{Words: notSaid}}
		}
	}
	return page
}

// treatedRows are what is said of a stone, the kinds of which the same is said together.
func treatedRows(of []treatments.Said, among []treatments.Kind, to TreatedTo) (out []TreatedRow) {
	for _, one := range of {
		link := TreatedLink{one.Kind.Name, to, treatments.Find(among, one.Kind.ID)}
		if at := slices.IndexFunc(out, func(r TreatedRow) bool { return r.Words == one.Says.Text }); at >= 0 {
			out[at].Of = append(out[at].Of, link)
			continue
		}
		out = append(out, TreatedRow{[]TreatedLink{link}, one.Says.Text})
	}
	return out
}

// The lines that credit the pages (FR-003); noTest stands on every one that could be taken
// for a test of a stone (FR-108).
const (
	noTest    = " No test of a stone."
	sentences = "Sentences: " + wikipedia + "."
	namesFrom = "Names: " + wikipedia + "."
)

func (t treatmentsTopic) Credits() string {
	at := t.page.Treatments
	switch at.View {
	case AllTreatments:
		return "The stones of each treatment: " + wikipedia + ". Photographs are credited on their own pages."
	case OneTreatment:
		if len(t.kind().Pictures) > 0 {
			return sentences + " Each photograph is credited beneath it."
		}
		return sentences + " Photographs of the stones: on their own pages."
	case AllWays:
		return "Drawings: ours, of the principle alone. " + sentences
	case OneWay:
		return "Drawing: ours, of the principle alone. " + sentences + noTest
	case StandIns:
		return t.standInsCredit()
	case ArticlesSay:
		return sentences + noTest
	case GrownOrImitated:
		return sentences + " Each photograph is credited beneath it."
	case AllInclusions:
		return namesFrom + " Each photograph is credited on its own page."
	case MoreInclusions:
		return sentences + " The stone is shown where no free photograph was found."
	case OneInclusion:
		if len(t.kind().Pictures) > 0 {
			return sentences + " Photographs: credited beside." + noTest
		}
		return sentences + " Photograph: on the stone's own page." + noTest
	case OneTreated:
		return sentences + " Photograph: on the stone's own page." + noTest
	case ByStone, ImitatedStones, TreatmentStones, WayStones, InclusionStones:
		return namesCredit
	}
	return "Names and sentences: " + wikipedia + ". Each photograph is credited on its own page."
}

// Behind tells what the figures and the drawings are, then every article and photograph with
// its maker and its licence (FR-004).
func (t treatmentsTopic) Behind() (heading string, words []string) {
	words = []string{
		"The words on these pages are whole sentences from the articles of Wikipedia named below, each as it stood at its revision, under CC BY-SA 4.0. They are unchanged. What no article says is not known.",
		"Nothing here is a test of a stone. What an article says of a kind of stone does not tell of the one in your hand.",
		"InkGem gives no temperature, pressure, time or mixture for treating or growing a stone. Where an article's sentence is about what to mix, the page says that there is one and leaves it out.",
		"The seven drawings of ways of growing a stone are ours. They show the principle alone and are to no scale.",
		"The indices and specific gravities of imitations are those of the stone of that name in InkGem, so those of a grown mineral are the natural one's. Three are from the sentence about the material itself.",
	}
	revisions := map[string][]int64{}
	var articles []string
	t.Treated.Sayings(func(_ string, s treatments.Saying) {
		if revisions[s.Article] == nil {
			articles = append(articles, s.Article)
		}
		if !slices.Contains(revisions[s.Article], s.Revision) {
			revisions[s.Article] = append(revisions[s.Article], s.Revision)
		}
	})
	slices.Sort(articles)
	for _, a := range articles {
		one := a + ", revision "
		for i, r := range revisions[a] {
			if i > 0 {
				one += " and "
			}
			one += fmt.Sprint(r)
		}
		words = append(words, one+".")
	}
	for _, p := range t.Treated.Pictures {
		words = append(words, fmt.Sprintf("Photograph: %s: %s, %s, by %s, %s.", gems.Within(p.Words), p.File, keptAt(p.Page), cmp.Or(p.Shown, p.Maker), p.Licence))
	}
	return Treatments.String(), words
}
