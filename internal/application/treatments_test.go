package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"

	. "inkgem/internal/application"
	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/treatments"
)

// groupOf is the group of a stone's page in one place of the four.
func groupOf(d desk, i int) (names []string, words string) {
	for _, r := range d.TheTreated().Groups[i].Rows {
		for _, l := range r.Of {
			names = append(names, l.Name)
		}
		words += r.Words
	}
	return names, words
}

const nothingSaid = "Not known: no source that InkGem may quote says so."

// FR-082: 12 treatments lead to 43 gemstones and back; filling, bleaching and laser drilling
// say "not known" for how lasting they are.
func TestTreatmentsLeadToStonesAndBack(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Treatments)
	same(t, "what is told of them", d.WhatHappenedPage().Parts[0].Count, "12 treatments, 43 stones")
	d.SeeTreatments(AllTreatments)
	same(t, "the list", len(d.TheTreatments()), 12)
	stones := map[string]bool{}
	var unknown []string
	for i, card := range d.TheTreatments() {
		d.OpenTreatment(i)
		page := d.TheKind()
		same(t, "its name", page.Name == card.Name && d.Head().Title == card.Name, true)
		same(t, card.Name+" has an article", d.Article() != "", true)
		for _, part := range page.Parts {
			if part.Title == "How lasting it is" && part.Words[0] == nothingSaid {
				unknown = append(unknown, page.Name)
			}
		}
		for _, tile := range page.Stones {
			d.OpenTreated(tile.At)
			if d.Stones.Stones[tile.At].Gem {
				stones[tile.Name] = true
			}
			group := d.TheTreated().Groups[0]
			back := slices.ContainsFunc(group.Rows, func(r TreatedRow) bool { return slices.Contains(r.Of, TreatedLink{card.Name, ToTreatment, i}) })
			same(t, tile.Name+" leads back to "+card.Name, group.Title == "Treatments" && back, true)
			d.OpenTreatment(i)
		}
	}
	same(t, "the stones", len(stones), 43)
	same(t, "how lasting is not known of", strings.Join(unknown, ", "), "Filling of cracks, Bleaching, Laser drilling")
}

// FR-105: seven ways lead to 30 stones and back; agate and tanzanite stand under "Never
// grown".
func TestWaysLeadToStonesAndBack(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeTreatments(AllWays)
	page := d.TheWays()
	same(t, "ways", len(page.Ways), 7)
	same(t, "what is told of them", d.WhatHappenedPage().Parts[1].Count, "7 ways, 30 stones")
	same(t, "never grown", page.Never[0].Name+", "+page.Never[1].Name, "Agate, Tanzanite")
	for _, never := range page.Never {
		d.OpenTreated(never.At)
		group := d.TheTreated().Groups[2]
		same(t, never.Name, group.Title == "Never grown" && len(group.Rows) == 1 && len(group.Rows[0].Of) == 0 && group.Rows[0].Words != "", true)
	}
	for i, way := range page.Ways {
		d.OpenWay(i)
		same(t, "its drawing", d.TheKind().Drawn != "" && d.Head().Kind == "Schematic", true)
		same(t, "a drawing is not to scale", strings.Contains(d.Head().Credit, "of the principle alone"), true)
		for _, tile := range d.TheKind().Stones {
			d.OpenTreated(tile.At)
			names, _ := groupOf(d, 2)
			same(t, tile.Name+" leads back to "+way.Name, slices.Contains(names, way.Name), true)
			d.OpenWay(i)
		}
	}
	grown := 0
	for _, s := range d.Stones.Stones {
		if d.Treated.Of(s.ID).Grown() {
			grown++
		}
	}
	same(t, "stones that are grown", grown, 30)
}

// FR-104: a stone whose article tells what to mix has that said and not told.
func TestAMixtureIsNotTold(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, id := range []string{"azurite", "phosphophyllite"} {
		d.OpenTreated(d.at(t, id))
		_, words := groupOf(d, 2)
		same(t, id, words, "Its article tells of it being made. InkGem gives no mixture.")
	}
	d.OpenTreated(d.at(t, "topaz"))
	_, words := groupOf(d, 2)
	same(t, "topaz", words, "It is possible to synthesize topaz.")
}

// FR-106: 60 pairs for 22 stones; a figure not held says "not known"; synthetic spinel and
// rutile say that the figures are the natural mineral's.
func TestWhatStandsInForAStone(t *testing.T) {
	t.Parallel()
	d := opened()
	pairs := 0
	d.SeeTreatments(ImitatedStones)
	all := d.TheStonesList().Of
	same(t, "stones", len(all), 22)
	for _, tile := range all {
		d.OpenImitated(tile.At)
		page := d.TheStandIns()
		pairs += len(page.Rows)
		same(t, "it is the stone's", page.Of.Name, tile.Name)
		for i, scale := range page.Scales {
			marks := 0
			for _, r := range append([]Reach{scale.Own}, func() (of []Reach) {
				for _, row := range page.Rows {
					of = append(of, row.Figures[i])
				}
				return of
			}()...) {
				if r.Known {
					marks++
					same(t, tile.Name+" lies on its scale", r.From >= 0 && r.To <= 1 && r.From <= r.To, true)
				} else {
					same(t, tile.Name+"'s", r.Text, "not known")
				}
			}
			same(t, tile.Name+" has a scale", len(scale.Ticks) > 0, marks > 0)
		}
		same(t, "its mark", page.Marked != "", page.Scales[0].Own.Known || page.Scales[1].Own.Known)
		same(t, "its own page has them", func() int { d.OpenTreated(tile.At); names, _ := groupOf(d, 3); return len(names) }(), len(page.Rows))
	}
	same(t, "pairs", pairs, 60)
	d.OpenImitated(d.at(t, "diamond"))
	page := d.TheStandIns()
	same(t, "lead glass", page.Rows[2].Name+": "+page.Rows[2].Figures[0].Text, "Lead glass: not known")
	same(t, "strontium titanate", page.Rows[6].Figures[0].Text, "2.41")
	same(t, "where they are from", d.Head().Credit, "Wikipedia, CC BY-SA 4.0; no test of a stone. Synthetic spinel, rutile: the natural mineral's figures.")
	d.OpenImitated(d.at(t, "lapis-lazuli"))
	same(t, "nothing grown stands in for lapis lazuli", strings.Contains(d.Head().Credit, "natural mineral"), false)
}

// FR-106: what each article says stands under the names it is said of; the page between the
// grown and the imitated has a sentence and two photographs of each.
func TestWhatTheArticlesSay(t *testing.T) {
	t.Parallel()
	d := opened()
	d.OpenImitated(d.at(t, "ruby"))
	d.SeeTreatments(ArticlesSay)
	groups := d.WhatArticlesSay()
	same(t, "one sentence of three", len(groups), 1)
	same(t, "what it is said of", groups[0].Title, "Spinel, Red garnet and Glass")
	same(t, "it", groups[0].Rows[0], atlas.Plain("Ruby", "Red spinels, red garnets, and colored glass have been falsely claimed to be rubies."))
	d.SeeTreatments(GrownOrImitated)
	for _, side := range d.TheApart().Sides {
		same(t, side.Title, side.Words != "" && side.Shots[0].Key != "" && side.Shots[1].Key != "", true)
	}
	same(t, "one name", d.TheApart().Twice, "One name, two things: alexandrite")
	_, notes := d.Matter()
	same(t, "it has no notes", notes, false)
	same(t, "it has no article of its own", d.Article(), "")
}

// FR-107: 19 kinds of inclusion, 13 with photographs of their own; 48 photographs, each with
// its maker and its licence.
func TestInclusions(t *testing.T) {
	t.Parallel()
	d := opened()
	same(t, "what is told of them", d.WhatHappenedPage().Parts[3].Count, "19 kinds, 48 photographs")
	d.SeeTreatments(AllInclusions)
	first := d.TheInclusions()
	d.SeeTreatments(MoreInclusions)
	kinds := append(first, d.TheInclusions()...)
	own, photographs := 0, 0
	for _, k := range kinds {
		d.OpenInclusion(k.At)
		page := d.TheKind()
		photographs += len(page.Shots)
		if len(page.Shots) == 0 {
			same(t, k.Name+" shows a stone", page.Of != "" && page.Shown.Key != "" && k.Of == page.Of, true)
			continue
		}
		own++
		same(t, k.Name+" is counted", k.Count != "" && k.Of == "", true)
		for i, shot := range page.Shots {
			d.ShowPicture(i)
			same(t, "the one put first", d.TheKind().Shots[0], shot)
			same(t, "its maker and licence", shot.Words != "" && strings.Contains(shot.Credit, ", "), true)
		}
	}
	same(t, "kinds", len(kinds), 19)
	same(t, "with photographs", own, 13)
	same(t, "photographs", photographs, 48)
}

// FR-108: no page that could be taken for a test of a stone goes without the line.
func TestNothingIsATestOfAStone(t *testing.T) {
	t.Parallel()
	d := opened()
	says := func(what string) {
		same(t, what, strings.Contains(strings.ToLower(d.Head().Credit), "no test of a stone."), true)
	}
	for i := range d.Treated.Ways {
		d.OpenWay(i)
		says("a way of growing")
	}
	for i := range d.Treated.Inclusions {
		d.OpenInclusion(i)
		says("an inclusion")
	}
	d.SeeTreatments(ByStone)
	for _, tile := range d.TheStonesList().Of {
		d.OpenTreated(tile.At)
		says("a stone")
	}
	d.SeeTreatments(ImitatedStones)
	for _, tile := range d.TheStonesList().Of {
		d.OpenImitated(tile.At)
		says("imitations")
		d.SeeTreatments(ArticlesSay)
		says("what the articles say")
	}
	words := ""
	for _, p := range d.Figures().Body {
		words += p.Text + "\n"
	}
	holds(t, words, "Nothing here is a test of a stone.", "no temperature, pressure, time or mixture", "Ruby, revision ", "Photograph: ")
	for _, p := range d.Treated.Pictures {
		holds(t, words, p.File, p.Licence)
	}
}

// FR-004: an article quoted at two revisions names both.
func TestAnArticleAtTwoRevisions(t *testing.T) {
	t.Parallel()
	d := opened()
	of := *d.Treated
	d.Treated = &of
	at := func(r int64) treatments.Saying { return treatments.Saying{Text: "So.", Article: "Agate", Revision: r} }
	of.Apart.Twice = []treatments.Saying{at(1), at(2)}
	of.Treatments, of.Ways, of.Inclusions, of.Pairs, of.Never, of.Otherwise = nil, nil, nil, nil, nil, nil
	d.SeeTreatments(WhatHappened)
	words := ""
	for _, p := range d.Figures().Body {
		words += p.Text + "\n"
	}
	holds(t, words, "Agate, revision 1 and 2.")
}

// FR-106: a scale with too few figures to need marks has four steps at the least; one without
// any figure has no marks.
func TestAScaleOfNothing(t *testing.T) {
	t.Parallel()
	d := opened()
	of := *d.Treated
	d.Treated = &of
	of.Pairs = []treatments.Pair{{Stone: "aventurine", By: "Glass"}}
	stone := *d.Stones.Stone("aventurine")
	stone.Figures = [gems.Fields]gems.Figure{}
	d.Stones = gems.New([]gems.Stone{stone})
	d.OpenImitated(0)
	page := d.TheStandIns()
	same(t, "no marks", len(page.Scales[0].Ticks)+len(page.Scales[1].Ticks), 0)
	same(t, "no mark of its own", page.Marked, "")
	same(t, "no picture", page.Rows[0].Held, false)
}
