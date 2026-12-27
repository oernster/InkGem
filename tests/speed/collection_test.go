package speed

import (
	"remarkablepro-common/ui/atlas"

	"inkgem/internal/application"
	"inkgem/internal/ui/paint"
	"inkgem/internal/ui/shot"
)

// minePages are the pages of the reader's own stones with the eight of the drawings.
func minePages(d *application.Desk) []page {
	return []page{
		{"mine", func() { shot.Own(d); d.First() }, func(p *paint.Painter) atlas.Drawn { return p.Mine(d.Head(), d.TheMine(), 0) }},
		{"mine-one", func() { d.OpenMine(d.TheMine().Cards[0].Number) }, func(p *paint.Painter) atlas.Drawn { return p.OneOfMine(d.Head(), d.TheStone()) }},
		{"mine-figure", func() { d.ChangeLine(2) }, func(p *paint.Painter) atlas.Drawn { return p.Measure(d.Head(), d.TheMeasure()) }},
		{"mine-shape", func() { d.ChangeLine(1) }, func(p *paint.Painter) atlas.Drawn { return p.ShapesOfMine(d.Head(), d.MyShapeIs()) }},
		{"mine-kind-afresh", func() { d.ChangeLine(0) }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Kinds(d.Head(), d.TheKinds(), -1) }},
		{"mine-words", func() { d.TypeWords(application.NameBox) }, func(p *paint.Painter) atlas.Drawn { return p.TypedWords(d.Head(), d.TheWords()) }},
		{"mine-copied", d.CopyMine, func(p *paint.Painter) atlas.Drawn { return p.CopyMade(d.Head(), d.TheCopied()) }},
	}
}
