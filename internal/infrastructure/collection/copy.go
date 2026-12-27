package collection

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"image/color"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/infrastructure/atomic"
	"remarkablepro-common/infrastructure/strokes"

	"inkgem/internal/application"
	"inkgem/internal/domain/collection"
)

func unmarshal(raw []byte, to any) error { return json.Unmarshal(raw, to) }

//go:embed copy.html
var page string

var pages = template.Must(template.New("copy").Parse(page))

// Copies writes the collection as one web page that needs nothing but itself (FR-084). The
// stones stand in it a second time as data, from which Stones reads them back.
type Copies struct {
	path string
	inks func(ink.Hue) color.RGBA
}

// CopyTo writes them at path; inks are the colours a pen writes in.
func CopyTo(path string, inks func(ink.Hue) color.RGBA) Copies { return Copies{path, inks} }

// drawing is handwriting on a web page: what it is of and the part of its own page that is
// shown.
type drawing struct {
	Of               string
	Page             bool // it is a whole page
	X, Y, Wide, High int
	Lines            []drawnLine
}

type drawnLine struct {
	strokes.Line
	Colour string
}

type copiedStone struct {
	application.CopiedStone
	Name, From drawing
	Pages      []drawing
}

// Copy writes a copy in place of the one before.
func (c Copies) Copy(of application.Copying) (string, error) {
	var stones []copiedStone
	var all []collection.Stone
	for _, s := range of.Stones {
		one := copiedStone{CopiedStone: s, Name: c.drawn("Its name, by hand", s.Stone.Name.Strokes, nil), From: c.drawn("Where it came from, by hand", s.Stone.From.Strokes, nil)}
		for _, p := range s.Notes.Pages {
			var seen []ink.Stroke
			for _, l := range p.Layers {
				if !l.Hidden {
					seen = append(seen, l.Strokes...)
				}
			}
			if len(seen) > 0 {
				one.Pages = append(one.Pages, c.drawn("A page of its notes", seen, &ink.Whole))
			}
		}
		stones, all = append(stones, one), append(all, s.Stone)
	}
	var out bytes.Buffer
	err := pages.Execute(&out, map[string]any{
		"Title": of.Title, "Says": of.Says, "Stones": stones, "Data": content{Format: format, State: wired(all, 0)},
	})
	if err == nil {
		err = atomic.Write(c.path, out.Bytes())
	}
	return c.path, err
}

// drawn is handwriting shown as far as it reaches, else as far as the page it is on does.
func (c Copies) drawn(what string, of []ink.Stroke, whole *ink.Box) (d drawing) {
	box := ink.Covered(of)
	if whole != nil {
		box = *whole
	}
	d = drawing{Of: what, Page: whole != nil, X: int(box.X0), Y: int(box.Y0), Wide: int(box.X1-box.X0) + 1, High: int(box.Y1-box.Y0) + 1}
	for _, l := range strokes.Lines(of) {
		col := c.inks(l.Hue)
		d.Lines = append(d.Lines, drawnLine{l, fmt.Sprintf("#%02x%02x%02x", col.R, col.G, col.B)})
	}
	return d
}

// content is the data within a copy.
type content struct {
	Format int
	State  wire
}

// The marks that stand round it.
var before, after = []byte(`<script type="application/json" id="stones">`), []byte(`</script>`)

// Stones reads the stones back from the web page of a copy.
func Stones(page []byte) ([]collection.Stone, error) {
	_, rest, has := bytes.Cut(page, before)
	data, _, ends := bytes.Cut(rest, after)
	if !has || !ends {
		return nil, ErrDamaged
	}
	var c content
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, err
	}
	if c.Format != format {
		return nil, fmt.Errorf("%w: format %d", ErrDamaged, c.Format)
	}
	return c.State.stones(), nil
}
