package app

import (
	"slices"
	"strings"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"inkgem/internal/application"
	"inkgem/internal/domain/gems"
	"inkgem/internal/ui/paint"
	"inkgem/testkit"
)

func (p drawn) Families(h worded.Head, of application.FamiliesPage, page int) atlas.Drawn {
	return p.Said(p.Painter.Families(h, of, page), "families: page %d, picking %v", page, of.Picking)
}

func (p drawn) Gemstone(h worded.Head, of application.GemstonePage, says string) atlas.Drawn {
	return p.Said(p.Painter.Gemstone(h, of, says), "gemstone: %s", of.Name)
}

func (p drawn) Beside(h worded.Head, of application.BesidePage) atlas.Drawn {
	var names []string
	for _, s := range of.Of {
		names = append(names, s.Name)
	}
	return p.Said(p.Painter.Beside(h, of), "beside: %s. %s", strings.Join(names, ", "), of.Asks)
}

func (p drawn) Ranked(h worded.Head, of application.RankedPage, page int) atlas.Drawn {
	return p.Said(p.Painter.Ranked(h, of, page), "ranked: %s from %s, page %d", of.Order, of.Rows[0].Name, page)
}

func (p drawn) Everything(h worded.Head, of application.SheetPage, page int, own paint.SheetActs) atlas.Drawn {
	return p.Said(p.Painter.Everything(h, of, page, own), "figures: %s, page %d", h.Title, page)
}

// stoneAt is where a stone stands among all of the atlas's.
func stoneAt(id string) int {
	return slices.IndexFunc(testkit.Sources().Stones.Stones, func(s gems.Stone) bool { return s.ID == id })
}

// onDiamond is the app on the page of the first gemstone of the list.
func onDiamond(t *testing.T) *rig {
	r := opened(t, application.Gemstones)
	r.Sees("families: page 0, picking false")
	r.Does(paint.OpenGemstone, stoneAt("diamond"))
	r.Sees("gemstone: Diamond")
	return r
}

// FR-001, FR-008, FR-020, FR-022: the subject opens from its tile, a tile opens its
// gemstone, which turns with the tablet and whose arrows lead to the one after; the way back
// is to the page of the list that it is on.
func TestTheGemstonesOpen(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Gemstones)
	r.Sees("families: page 0, picking false")
	r.Does(atlas.Turn, 1)
	r.Sees("families: page 1")
	r.Does(atlas.Turn, 0)
	r.Sees("families: page 0")
	r.Does(paint.OpenGemstone, stoneAt("ruby"))
	r.Sees("gemstone: Ruby")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("gemstone: Ruby")
	r.Does(atlas.Move, 1)
	r.Sees("gemstone: ")
	r.Does(atlas.Move, -1)
	r.Sees("gemstone: Ruby")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("families: page -1, picking false")
	r.Does(paint.OpenGemstone, stoneAt("ruby"))
	r.Sees("gemstone: Ruby")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-022, FR-023, FR-003: a gemstone's page leads to all its figures and back, to About
// these figures, to its mineral and to its light.
func TestWhereAGemstoneLeads(t *testing.T) {
	t.Parallel()
	r := onDiamond(t)
	r.Does(paint.AllFigures, 0)
	r.Sees("figures: Diamond, page 0")
	r.Does(atlas.Turn, 1)
	r.Sees("figures: Diamond, page 1")
	r.Does(atlas.Behind, 0)
	r.Sees("licence About these figures")
	r.Screen.TapIn(atlas.For(surface.Portrait).StoryBack)
	r.Sees("figures: Diamond, page 1")
	r.Does(paint.ItsLight, 0)
	r.Sees("light: Light leaving a diamond")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
	r.Does(atlas.Open, slices.Index(application.Subjects, application.Gemstones))
	r.Sees("families: page 0")
	r.Does(paint.OpenGemstone, stoneAt("diamond"))
	r.Sees("gemstone: Diamond")
	r.Does(paint.AllFigures, 0)
	r.Sees("figures: Diamond, page 0")
	r.Does(paint.BackToGemstone, 0)
	r.Sees("gemstone: Diamond")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("families: page -1")
	r.Does(paint.OpenGemstone, stoneAt("ruby"))
	r.Sees("gemstone: Ruby")
	r.Does(paint.ItsMineral, 0)
	r.Sees("mineral: Corundum")
}

// FR-114, FR-115: a gemstone's page leads to what the other subjects hold of it; the pages of
// its light lead back.
func TestTheLinksOfAGemstone(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Gemstones)
	r.Sees("families")
	r.Does(paint.OpenGemstone, stoneAt("emerald"))
	r.Sees("gemstone: Emerald")
	for link, says := range map[application.StoneLink]string{application.ItsWhy: "why: Emerald: why this colour", application.ItsSpectrum: "row: Emerald over "} {
		r.Does(paint.FollowLink, int(link))
		r.Sees(says)
		r.Does(paint.ToTheStone, 0)
		r.Sees("gemstone: Emerald")
	}
	r.Does(paint.FollowLink, int(application.ItsPlaces))
	r.Sees("places of emerald")
	r.Does(paint.AboutOriginStone, 0)
	r.Sees("gemstone: Emerald")
	r.Does(paint.FollowLink, int(application.ItsTreatments))
	r.Sees("known: Emerald")
	r.Does(paint.ItsOwnPage, 0)
	r.Sees("gemstone: Emerald")
}

// FR-026: four stand side by side; any gives way to another, goes or opens its page.
func TestSideBySide(t *testing.T) {
	t.Parallel()
	r := onDiamond(t)
	r.Does(paint.Compare, 0)
	r.Sees("beside: Diamond, Ruby, Emerald, Tanzanite. ")
	r.Does(paint.ChangeOne, 0)
	r.Sees("Which one gives way?")
	r.Does(paint.TapBeside, 1)
	r.Sees("families: page 0, picking true")
	r.Does(paint.BackToBeside, 0)
	r.Sees("beside: Diamond, Ruby, Emerald, Tanzanite. ")
	r.Does(paint.ChangeOne, 0)
	r.Sees("Which one gives way?")
	r.Does(paint.TapBeside, 1)
	r.Sees("picking true")
	r.Does(paint.PickGemstone, stoneAt("sapphire-blue"))
	r.Sees("beside: Diamond, Blue sapphire, Emerald, Tanzanite. ")
	r.Does(paint.TakeOneAway, 0)
	r.Sees("Which one goes?")
	r.Does(paint.TapBeside, 3)
	r.Sees("beside: Diamond, Blue sapphire, Emerald. ")
	r.Does(paint.AddBeside, 0)
	r.Sees("picking true")
	r.Does(paint.PickGemstone, stoneAt("ruby"))
	r.Sees("beside: Diamond, Blue sapphire, Emerald, Ruby. ")
	r.Does(paint.TapBeside, 2)
	r.Sees("gemstone: Emerald")
}

// FR-027: the ranking opens from the list, is turned round, goes by another figure and
// opens a stone.
func TestTheRanking(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Gemstones)
	r.Sees("families")
	r.Does(paint.SeeRanking, 0)
	r.Sees("ranked: Hardest first from Diamond, page 0")
	r.Does(atlas.Turn, 1)
	r.Sees("page 1")
	r.Does(paint.TurnRanking, 0)
	r.Sees("ranked: Softest first")
	r.Does(paint.RankBy, int(gems.Dispersion))
	r.Sees("ranked: ")
	r.Does(paint.RankBy, int(gems.Hardness))
	r.Sees("ranked: Softest first")
	r.Does(paint.TurnRanking, 0)
	r.Sees("ranked: Hardest first from Diamond, page 0")
	r.Does(paint.OpenGemstone, stoneAt("diamond"))
	r.Sees("gemstone: Diamond")
}
