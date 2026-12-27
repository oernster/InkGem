package fit

import (
	"strings"
	"testing"

	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"

	"inkgem/internal/application"
	"inkgem/internal/ui/layout"
	"inkgem/internal/ui/paint"
)

// onPage holds a page of the treatments to its words, its places, its letters and its title.
func (r rig) onPage(what string, of atlas.Drawn, letters ...string) {
	r.Helper()
	r.fitting(what, of)
	r.titled(r.Head().Title)
	r.Letters(what, r.Head().Credit+strings.Join(letters, ""))
}

// told are all the words of the page of one kind.
func toldOf(of application.KindPage) (all []string) {
	for _, p := range of.Parts {
		all = append(append(all, p.Title), p.Words...)
	}
	for _, s := range of.Shots {
		all = append(all, s.Words, s.Credit)
	}
	return all
}

// eachTurn draws a page of one kind with each of its photographs first, whatever comes of
// asking for its article.
func (r rig) eachTurn(draw func(of application.KindPage, says string) atlas.Drawn) {
	r.Helper()
	of := r.TheKind()
	for i := range max(1, len(of.Shots)) {
		if len(of.Shots) > 0 {
			r.ShowPicture(of.Shots[i].At)
		}
		page := r.TheKind()
		r.onPage(page.Name, draw(page, atlaskit.Coming[i%len(atlaskit.Coming)]), toldOf(page)...)
	}
}

// inFull asks for every way of the page to be left with each state of its article.
func (r rig) inFull(draw func(of application.KindPage, says string) atlas.Drawn) {
	r.Helper()
	for _, says := range atlaskit.Coming {
		r.onPage(r.TheKind().Name, draw(r.TheKind(), says))
	}
	r.eachTurn(draw)
	r.ItsStones()
	r.listed(paint.OpenTreated)
}

// listed holds every page of the list of stones showing.
func (r rig) listed(act atlas.Act) {
	r.Helper()
	r.EachPage(r.Head().Title, func(page int) atlas.Drawn {
		of := r.p.StonesList(r.Head(), r.TheStonesList(), page, act)
		r.apart(r.Head().Title, of)
		return of
	})
	r.titled(r.Head().Title)
}

// FR-082: the opening page, the list and every treatment with its stones.
func TestTheTreatmentsFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Treatments)
		r.onPage("the opening page", r.p.WhatHappened(r.Head(), r.WhatHappenedPage()))
		r.SeeTreatments(application.AllTreatments)
		r.onPage("the treatments", r.p.Treatments(r.Head(), r.TheTreatments()))
		for i := range r.Treated.Treatments {
			r.OpenTreatment(i)
			r.inFull(func(of application.KindPage, says string) atlas.Drawn { return r.p.Treatment(r.Head(), of, says) })
		}
	})
}

// FR-105: the ways of growing a stone and each of them with its stones.
func TestTheWaysFit(t *testing.T) {
	over(t, func(r rig) {
		r.SeeTreatments(application.AllWays)
		r.onPage("the ways", r.p.Ways(r.Head(), r.TheWays()))
		for i := range r.Treated.Ways {
			r.OpenWay(i)
			r.inFull(func(of application.KindPage, says string) atlas.Drawn { return r.p.Way(r.Head(), of, says) })
		}
	})
}

// FR-106: what stands in for each stone, what the articles say of it and the page between
// the grown and the imitated.
func TestTheImitationsFit(t *testing.T) {
	over(t, func(r rig) {
		r.SeeTreatments(application.GrownOrImitated)
		r.onPage("grown or imitated", r.p.Apart(r.Head(), r.TheApart()))
		r.SeeTreatments(application.ImitatedStones)
		all := r.TheStonesList().Of
		r.listed(paint.OpenStandIns)
		for _, tile := range all {
			r.OpenImitated(tile.At)
			page := r.TheStandIns()
			var letters []string
			for _, row := range page.Rows {
				letters = append(letters, row.Name, row.Figures[0].Text, row.Figures[1].Text)
			}
			r.onPage("imitations of "+tile.Name, r.p.StandIns(r.Head(), page), letters...)
			r.SeeTreatments(application.ArticlesSay)
			r.titled(r.Head().Title)
			r.EachPage("said of "+tile.Name, func(page int) atlas.Drawn {
				of := r.p.ArticlesSay(r.Head(), r.WhatArticlesSay(), page)
				r.apart("said of "+tile.Name, of)
				return of
			})
		}
	})
}

// FR-107: the two lists of inclusions and every kind with its photographs and its stones.
func TestTheInclusionsFit(t *testing.T) {
	over(t, func(r rig) {
		r.SeeTreatments(application.AllInclusions)
		r.onPage("inclusions", r.p.Inclusions(r.Head(), r.TheInclusions()))
		r.SeeTreatments(application.MoreInclusions)
		r.onPage("more inclusions", r.p.MoreInclusions(r.Head(), r.TheInclusions()))
		for i := range r.Treated.Inclusions {
			r.OpenInclusion(i)
			r.inFull(func(of application.KindPage, says string) atlas.Drawn { return r.p.Inclusion(r.Head(), of, says) })
		}
	})
}

// FR-082, FR-105 to FR-107: all that is told of every stone; what stands in for it is led to
// even where its sentences have no room.
func TestWhatIsKnownOfEveryStoneFits(t *testing.T) {
	over(t, func(r rig) {
		r.SeeTreatments(application.ByStone)
		all := r.TheStonesList().Of
		r.listed(paint.OpenTreated)
		for _, tile := range all {
			r.OpenTreated(tile.At)
			page := r.TheTreated()
			drawn := r.p.Treated(r.Head(), page)
			r.onPage("known of "+tile.Name, drawn)
			for _, group := range page.Groups[:3] {
				for _, row := range group.Rows {
					for _, link := range row.Of {
						if !r.leads(drawn, link) {
							r.Errorf("%s: no button leads to %s", tile.Name, link.Name)
						}
					}
				}
			}
		}
	})
}

// leads says whether a button on a page leads where a link does.
func (r rig) leads(of atlas.Drawn, link application.TreatedLink) bool {
	acts := map[application.TreatedTo]atlas.Act{application.ToTreatment: paint.OpenTreatment, application.ToInclusion: paint.OpenInclusion, application.ToWay: paint.OpenWay}
	for _, s := range of.Spots {
		if s.Act == acts[link.To] && s.At == link.At {
			return true
		}
	}
	return false
}

// NFR-USE: the buttons of the treatments are no smaller than the shared atlas's own; their
// marks stand on the page and what a page of one shows has a photograph's place filled.
func TestTheTreatmentsButtonsAreLargeEnough(t *testing.T) {
	over(t, func(r rig) {
		hold := func(what string, of atlas.Drawn) {
			for _, s := range of.Spots {
				if size := s.Box.Size(); s.Act >= paint.TreatmentsActs && (size.X < atlas.LeadTall || size.Y < atlas.LeadTall) {
					r.Errorf("%s: %d is %v", what, s.Act, size)
				}
			}
		}
		for i := range r.Treated.Treatments {
			r.OpenTreatment(i)
			hold("a treatment", r.p.Treatment(r.Head(), r.TheKind(), ""))
		}
		for i := range r.Treated.Ways {
			r.OpenWay(i)
			hold("a way", r.p.Way(r.Head(), r.TheKind(), ""))
		}
		for i := range r.Treated.Inclusions {
			r.OpenInclusion(i)
			hold("an inclusion", r.p.Inclusion(r.Head(), r.TheKind(), ""))
		}
		for _, id := range []string{"ruby", "diamond", "sapphire-blue", "agate"} {
			r.OpenTreated(placeOfStone(r, id))
			hold(id, r.p.Treated(r.Head(), r.TheTreated()))
		}
	})
}

// FR-082, FR-107: no photograph, caption or word of a page of one kind is placed under its
// buttons; a treatment always says how lasting it is.
func TestHowLastingATreatmentIsHasRoom(t *testing.T) {
	const least = 150 // two headings with a line each
	for _, g := range []layout.Geometry{layout.Landscape, layout.Portrait} {
		for shots := range 3 {
			for stones := 1; stones < 24; stones++ {
				p := g.Treatment(shots, stones)
				if p.Words.Dy() < 4*least || p.Words.Max.Y > g.End() || p.Stones.Boxes[len(p.Stones.Boxes)-1].Max.Y > g.End() {
					t.Errorf("%d photographs and %d stones: %v", shots, stones, p)
				}
			}
		}
	}
}
