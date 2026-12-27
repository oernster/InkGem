package collection

import (
	_ "embed"
	"image/color"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/infrastructure/webcopy"

	"inkgem/internal/application"
	"inkgem/internal/domain/collection"
)

//go:embed copy.html
var page string

// Copies writes the collection as one web page that needs nothing but itself (FR-084).
type Copies struct{ to webcopy.Copies }

// CopyTo writes them at path; inks are the colours a pen writes in.
func CopyTo(path string, inks func(ink.Hue) color.RGBA) Copies {
	return Copies{webcopy.To(path, page, format, inks)}
}

type copiedStone struct {
	application.CopiedStone
	Name, From webcopy.Drawing
	Pages      []webcopy.Drawing
}

// Copy writes a copy in place of the one before.
func (c Copies) Copy(of application.Copying) (string, error) {
	var stones []copiedStone
	var all []collection.Stone
	for _, s := range of.Stones {
		stones = append(stones, copiedStone{
			CopiedStone: s, Name: c.to.Drawn("Its name, by hand", s.Stone.Name.Strokes), From: c.to.Drawn("Where it came from, by hand", s.Stone.From.Strokes),
			Pages: c.to.Pages("A page of its notes", s.Notes),
		})
		all = append(all, s.Stone)
	}
	return c.to.Write(webcopy.Page{Title: of.Title, Says: of.Says, Things: stones, State: wired(all, 0)})
}

// Stones reads the stones back from the web page of a copy.
func Stones(page []byte) ([]collection.Stone, error) {
	of, err := webcopy.Read[wire](page, format)
	return of.stones(), err
}
