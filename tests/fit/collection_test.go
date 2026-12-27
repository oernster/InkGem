package fit

import (
	"errors"
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"
	"testing"

	"remarkablepro-common/domain/figures"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/atlas"

	"inkgem/internal/application"
	"inkgem/internal/domain/collection"
	"inkgem/internal/domain/gems"
	"inkgem/internal/ui/shot"
	"inkgem/testkit"
)

// owning is the desk of r with stones of its reader's own, their list showing.
func (r rig) owning(stones ...collection.Stone) (rig, *testkit.Stones) {
	kept := &testkit.Stones{}
	if err := kept.Write(stones); err != nil {
		r.Fatal(err)
	}
	r.Desk = r.over(kept.Cabinet())
	r.Show(application.Collection)
	return r, kept
}

func mm(digits int64) collection.Reading {
	return collection.Reading{On: true, Value: figures.Decimal{Digits: digits, Places: 1}}
}

// panelMM is how many pixels a millimetre of the panel takes by its maker's 229 to the inch.
const panelMM = 229 / 25.4

// extent is how much of r has ink at least half black, as the edge of a stone is, in mm.
func extent(img *image.RGBA, r image.Rectangle) (across, down float64) {
	const half = 0x7f
	var ends image.Rectangle
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if color.GrayModel.Convert(img.RGBAAt(x, y)).(color.Gray).Y <= half {
				ends = ends.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return float64(ends.Dx()) / panelMM, float64(ends.Dy()) / panelMM
}

// FR-083: a stone 9.1 mm long is drawn 9.1 mm long within 0.2 mm, whatever its shape and its
// colour. So is one of less than a millimetre.
func TestAStoneIsDrawnAtLifeSize(t *testing.T) {
	over(t, func(r rig) {
		const within = .2
		for shape := range collection.Shapes {
			for _, size := range [][2]int64{{91, 72}, {8, 6}, {165, 120}} {
				s := collection.Stone{ID: 1, Shape: shape, Colour: gems.Colour(int(shape) % int(gems.Colours))}
				s.Of[collection.Length], s.Of[collection.Width] = mm(size[0]), mm(size[1])
				long, wide := float64(size[0])/10, float64(size[1])/10
				if shape == collection.Pear { // it stands
					long, wide = wide, long
				}
				r, _ := r.owning(s)
				across, down := extent(r.p.Mine(r.Head(), r.TheMine(), 0).Frame, r.g.Collection.Cells[0].Face.Inset(1))
				if math.Abs(across-long) > within || math.Abs(down-wide) > within {
					r.Errorf("%v of %v by %v mm is drawn %.2f by %.2f", shape, long, wide, across, down)
				}
			}
		}
	})
}

// FR-083: a stone too large for its place on the list is drawn smaller and said to be.
func TestAStoneTooLargeForItsPlace(t *testing.T) {
	over(t, func(r rig) {
		const soft = .2 // mm of the edge of a line
		cell := r.g.Collection.Cells[0]
		// sized is how large one is drawn and how long the line that ends with what is said of that.
		sized := func(size int64) (across, down, words float64) {
			s := collection.Stone{ID: 1, Shape: collection.Oval}
			s.Of[collection.Length], s.Of[collection.Width] = mm(size), mm(size)
			r, _ := r.owning(s)
			d := r.p.Mine(r.Head(), r.TheMine(), 0)
			r.Fits("its words", d)
			across, down = extent(d.Frame, cell.Face.Inset(1))
			words, _ = extent(d.Frame, image.Rect(cell.Box.Min.X+9, cell.MassY-1, cell.Box.Max.X-9, cell.MassY))
			return across, down, words
		}
		across, down, words := sized(9999)
		if room := float64(cell.Face.Dy())/panelMM + soft; across > room || down > room {
			r.Errorf("it is drawn %.1f by %.1f mm", across, down)
		}
		if _, _, little := sized(10); words <= little {
			r.Errorf("nothing is said of it: %.1f mm of words, %.1f for a little one", words, little)
		}
	})
}

// longest are the words that take the most room: as many letters as a box takes. One word of
// so many has room in the box alone; the list cuts it and says so with its dots.
var longest = []string{strings.Repeat("Www ", 8), "", strings.Repeat("W", 32)}

// most is a stone with the longest of everything.
func most(id int, named string, of gems.Stone) collection.Stone {
	s := collection.Stone{ID: id, Name: ink.Words{Typed: named}, From: ink.Words{Typed: named}, Kind: collection.Kind{ID: of.ID, Name: of.Name}, Shape: collection.Rectangle, Colour: gems.Colour(1)}
	for f := range s.Of {
		s.Of[f] = collection.Reading{On: true, Value: collection.Figure(f).Span().Most}
	}
	return s
}

// FR-083 to FR-089, FR-093, FR-094: the list and the pages of a stone hold their words with nothing entered,
// with the most that may be, for each gemstone one may be said to be, saved or not.
func TestMyCollectionFits(t *testing.T) {
	over(t, func(r rig) {
		all := r.Stones.Stones
		list := func(what string, r rig) {
			page := r.TheMine()
			r.Letters(what, page.Title+page.Says+page.Warns+strings.Join(page.Empty, ""))
			r.EachPage(what, func(at int) atlas.Drawn { return r.p.Mine(r.Head(), page, at) })
		}
		one := func(what string, r rig) {
			page := r.TheStone()
			for _, l := range page.Lines {
				r.Letters(what, l.Label+l.Value)
			}
			r.Letters(what, page.Warns+page.About)
			r.Fits(what, r.p.OneOfMine(r.Head(), page))
		}
		list("no stones", r)
		var stones []collection.Stone
		for i, s := range all {
			stones = append(stones, most(i+1, longest[i%2], s))
		}
		full, kept := r.owning(stones...)
		list("the most stones", full)
		for i := range stones {
			full.OpenMine(i + 1)
			one("a stone said to be "+all[i].Name, full)
			full.AskRemoval()
			of := full.TheRemoval()
			r.Letters("removing one", of.Title+of.Called+of.With)
			r.Fits("removing one", r.p.Removal(full.Head(), of))
		}
		var few rig
		for _, short := range [][]collection.Stone{{{ID: 1}}, {{ID: 2}, most(1, "one", all[0])}} {
			few, _ = r.owning(short...)
			list(strconv.Itoa(len(short))+" stones", few)
			few.OpenMine(1)
			one("one with little", few)
		}
		kept.Fail(errors.New("damaged"), errors.New("no room"), errors.New("no room"))
		full.Desk = r.over(kept.Cabinet())
		full.Show(application.Collection)
		list("one that cannot be read", full)
		full.AddMine()
		one("a new one that cannot be read", full)
		full.SetMyShape(collection.Round)
		one("one not saved", full)
		full.AskRemoval()
		full.RemoveMine()
		one("one not removed", full)
		full.HeardMine()
		full.First()
		full.CopyMine()
		list("not copied", full)
	})
}

// FR-085, FR-087: the pages that set something hold their words for each thing there is.
func TestSettingAStoneFits(t *testing.T) {
	over(t, func(r rig) {
		r, _ = r.owning(testkit.Emerald(1))
		const before = 2 // the lines over the first figure
		for f := range collection.Figures {
			for _, figure := range []string{"", ".", "88888888"} {
				r.OpenMine(1)
				r.ChangeLine(before + int(f))
				for r.TheMeasure().Typed != "" {
					r.TypeMine("", true)
				}
				for _, l := range figure {
					r.TypeMine(string(l), false)
				}
				r.Fits("a figure", r.p.Measure(r.Head(), r.TheMeasure()))
				r.PutMine()
				page := r.TheMeasure()
				if page.Refused == "" {
					r.Errorf("%q is taken", figure)
				}
				r.Letters("one refused", page.Title+page.Range+page.How+page.Refused)
				r.Fits("one refused", r.p.Measure(r.Head(), page))
			}
		}
		for shape := range collection.Shapes {
			r.Letters("a shape", shape.String())
			r.Fits("the shapes", r.p.ShapesOfMine(r.Head(), shape))
		}
		for c := range gems.Colours {
			r.Fits("the colours", r.p.ColoursOfMine(r.Head(), c))
		}
		r.OpenMine(1)
		r.ChangeLine(0)
		r.EachPage("the kinds", func(at int) atlas.Drawn { return r.p.Kinds(r.Head(), r.TheKinds(), at) })
		for b := range application.StoneBoxes {
			for _, words := range longest {
				r.OpenMine(1)
				r.TypeWords(b)
				for _, l := range words {
					r.TypeMine(string(l), false)
				}
				page := r.TheWords()
				r.Letters("typing", page.Title+page.Says)
				r.Fits("typing", r.p.TypedWords(r.Head(), page))
			}
		}
	})
}

// FR-084: the page that says where the copy is holds its words, all of the notes in it or not.
func TestTheCopyFits(t *testing.T) {
	over(t, func(r rig) {
		shot.Own(r.Desk)
		r.CopyMine()
		page := r.TheCopied()
		for _, short := range []string{"", "The notes of 88 stones could not be read. They are not in it."} {
			page.Short = short
			r.Letters("the copy", page.Title+page.Where+page.Path+page.Short+strings.Join(page.Says, ""))
			r.Fits("the copy", r.p.CopyMade(r.Head(), page))
		}
	})
}
