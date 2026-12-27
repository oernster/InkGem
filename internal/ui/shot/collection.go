package shot

import (
	"errors"
	"slices"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/scrawl"

	"inkgem/internal/application"
	"inkgem/internal/domain/collection"
	"inkgem/internal/domain/gems"
	"inkgem/internal/ui/paint"
)

// stones keep the reader's own for as long as the pictures are drawn. The app has none built
// in: those of the pictures are entered here.
type stones struct{ full bool }

func (*stones) Read() ([]collection.Stone, error) { return nil, nil }

func (s *stones) Write([]collection.Stone) error {
	if s.full {
		return errors.New("no room is left")
	}
	return nil
}
func (*stones) Highest() int { return 0 }
func (*stones) Copy(application.Copying) (string, error) {
	return "/home/root/inkgem-collection.html", nil
}

// owned are the stones of the approved drawings, the first of them the latest.
var owned = []struct {
	name, kind        string
	shape             collection.Shape
	length, width, ct string
	colour            gems.Colour
}{
	{"the big green one", "emerald", collection.Octagon, "9.1", "7.2", "2.31", gems.Green},
	{"the odd one out", "cubic-zirconia", collection.Round, "7.0", "7.0", "1.62", gems.Red},
	{"from the market", "amethyst", collection.Oval, "16.2", "12.1", "8.94", gems.Violet},
	{"little blue pear", "aquamarine", collection.Pear, "9.4", "6.1", "1.18", gems.Blue},
	{"milky one", "moonstone", collection.Cabochon, "12.0", "9.0", "4.35", gems.White},
	{"not sure", "", collection.Cushion, "8.2", "8.0", "2.88", gems.Blue},
	{"the old ring", "almandine", collection.Oval, "8.1", "6.0", "1.74", gems.Red},
	{"bright green", "peridot", collection.Round, "6.4", "6.4", "1.05", gems.Green},
}

// byHand is words as a pen wrote them in a box of a stone.
func byHand(d *application.Desk, words string) ink.Words {
	const x, y = 40, 175
	n := d.Kit().Jot(nil)
	scrawl.Says(n, words, x, y)
	return ink.Words{Strokes: n.Strokes()}
}

// Own enters the stones of the drawings on a desk with none, the first of them with every figure.
func Own(d *application.Desk) {
	measures := func(f collection.Figure, figure string) {
		const before = 2 // its kind and its shape
		d.ChangeLine(before + int(f))
		for _, l := range figure {
			d.TypeMine(string(l), false)
		}
		d.PutMine()
	}
	d.Show(application.Collection)
	for _, of := range slices.Backward(owned) {
		d.AddMine()
		d.WriteMine(application.NameBox, byHand(d, of.name))
		if at := slices.IndexFunc(d.Stones.Stones, func(s gems.Stone) bool { return s.ID == of.kind }); at >= 0 {
			d.SayKind(at)
		}
		d.SetMyShape(of.shape)
		d.SetMyColour(of.colour)
		measures(collection.Length, of.length)
		measures(collection.Width, of.width)
		measures(collection.Mass, of.ct)
	}
	d.WriteMine(application.FromBox, byHand(d, "a gem fair"))
	for f, figure := range map[collection.Figure]string{collection.Depth: "5.0", collection.Index: "1.580", collection.Second: "1.586", collection.Gravity: "2.72"} {
		measures(f, figure)
	}
}

// mine are the pages of the reader's own stones: the three of the approved drawings, those that
// set something of a stone and what is said when there are none, when one is removed and when the
// tablet is full.
func mine(add adds, p *paint.Painter, d *application.Desk, kept *stones) {
	list := func(name string) { add(name, p.Mine(d.Head(), d.TheMine(), 0)) }
	one := func(name string) { add(name, p.OneOfMine(d.Head(), d.TheStone())) }
	line := func(label string) {
		d.ChangeLine(slices.IndexFunc(d.TheStone().Lines, func(l application.StoneLine) bool { return l.Label == label }))
	}
	d.Show(application.Collection)
	list("collection-empty")
	d.AddMine()
	one("my-stone-new")

	Own(d)
	big := d.Page().Collection.Stone
	one("my-stone")
	d.First()
	list("collection")
	d.CopyMine()
	add("collection-copy", p.CopyMade(d.Head(), d.TheCopied()))

	d.OpenMine(big)
	line("Length")
	for _, l := range "1000" {
		d.TypeMine(string(l), false)
	}
	d.PutMine()
	add("my-stone-refused", p.Measure(d.Head(), d.TheMeasure()))
	line("Shape")
	add("my-stone-shape", p.ShapesOfMine(d.Head(), d.MyShapeIs()))
	line("Colour")
	add("my-stone-colour", p.ColoursOfMine(d.Head(), d.MyColourIs()))
	line("Said to be")
	add("my-stone-kind", p.Kinds(d.Head(), d.TheKinds(), -1))
	d.TypeWords(application.NameBox)
	for _, l := range "the big green one" {
		d.TypeMine(string(l), false)
	}
	add("my-stone-typing", p.TypedWords(d.Head(), d.TheWords()))
	d.SeeMine()
	d.AskRemoval()
	add("my-stone-removal", p.Removal(d.Head(), d.TheRemoval()))

	kept.full = true
	d.SetMyShape(collection.Octagon)
	one("my-stone-not-saved")
	kept.full = false
	d.First()
}
