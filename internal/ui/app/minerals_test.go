package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"inkgem/internal/application"
	"inkgem/internal/ui/paint"
)

func (p drawn) Minerals(h worded.Head, of application.MineralsPage, page int) atlas.Drawn {
	return p.Said(p.Painter.Minerals(h, of, page), "minerals: %s, page %d", of.Order, page)
}

func (p drawn) Mineral(h worded.Head, of application.MineralPage, says string) atlas.Drawn {
	first := "none"
	if len(of.Gemstones) > 0 {
		first = of.Gemstones[0].Name
	}
	return p.Said(p.Painter.Mineral(h, of, says), "mineral: %s, %s", of.Name, first)
}

// FR-001, FR-008, FR-030: the subject opens from its tile, is put by system and turns with
// the tablet; a row opens its mineral.
func TestTheMineralsOpen(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Minerals)
	r.Sees("minerals: By name, page 0")
	r.Does(atlas.Turn, 1)
	r.Sees("minerals: By name, page 1")
	r.Does(paint.SortMinerals, 0)
	r.Sees("minerals: By system, page 0")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("minerals: By system, page 0")
	r.Does(paint.OpenMineralAt, stoneAt("diamond"))
	r.Sees("mineral: Diamond, ")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("minerals: By system, page -1")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-031: a mineral's page leads to its gemstones, to all its figures, to its atoms and to
// the light in it.
func TestWhereAMineralLeads(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Minerals)
	r.Sees("minerals: By name, page 0")
	open := func() {
		t.Helper()
		r.opensMineral("corundum")
		r.Sees("mineral: Corundum, Ruby")
	}
	open()
	r.Does(paint.MineralFigures, 0)
	r.Sees("figures: Corundum, page 0")
	r.Does(paint.BackToMineral, 0)
	r.Sees("mineral: Corundum, Ruby")
	r.Does(paint.MoreGemstones, 0)
	r.Sees("mineral: Corundum, ")
	r.Does(paint.ItsAtoms, 0)
	r.Sees("crystal Corundum")
	r.Does(paint.OpenMineral, 0)
	r.Sees("mineral: Corundum, ")
	r.Does(paint.RayInMineral, 0)
	r.Sees("light: ")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// opensMineral turns the pages of the list to a mineral and taps it.
func (r *rig) opensMineral(id string) {
	r.T.Helper()
	for {
		if _, shown := r.Places.Page.Has(paint.OpenMineralAt, stoneAt(id)); shown {
			break
		}
		r.Does(atlas.Turn, 1)
		r.Sees("minerals: ")
	}
	r.Does(paint.OpenMineralAt, stoneAt(id))
}

// FR-031: a tap on one of a mineral's gemstones opens it.
func TestAMineralOpensItsGemstone(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Minerals)
	r.Sees("minerals: By name, page 0")
	r.opensMineral("corundum")
	r.Sees("mineral: Corundum, Ruby")
	r.Does(paint.OpenGemstone, stoneAt("ruby"))
	r.Sees("gemstone: Ruby")
}
