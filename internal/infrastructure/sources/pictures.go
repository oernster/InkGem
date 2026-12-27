package sources

import (
	"context"
	"fmt"
	"image"
	"image/draw"

	"remarkablepro-common/domain/article"
	"remarkablepro-common/infrastructure/freepicture"
	"remarkablepro-common/infrastructure/picture"
	"remarkablepro-common/infrastructure/pinned"
)

// WrittenPicture is a photograph as it is kept by hand: its file and its page at the
// museum or on Wikimedia Commons, who made it, its licence and the part of it that
// is shown, as shares of its width and height from the left and the top. Sum is the
// SHA-256 of what Link answers.
type WrittenPicture struct {
	File, Page, Maker, Licence string
	Link, Sum                  string
	Crop                       [4]float64
}

// The rooms the pictures are made for: a stone's own page and a tile of the grid.
var (
	WholeRoom = image.Pt(860, 620)
	SmallRoom = image.Pt(500, 300)
)

// pictureQuality is how closely the JPEGs keep to the originals, of 100.
const pictureQuality = 85

// Bytes fetches what an address answers.
type Bytes interface {
	Bytes(ctx context.Context, link string) ([]byte, error)
}

// cropped answers the shown part of a picture, once its bytes are the ones recorded.
type cropped struct {
	from Bytes
	of   WrittenPicture
	may  picture.Limits
}

// Picture answers freepicture.Images.
func (c cropped) Picture(ctx context.Context, link string) (image.Image, error) {
	body, err := c.from.Bytes(ctx, link)
	if err == nil {
		err = pinned.Check(c.of.File, c.of.Sum, body)
	}
	if err != nil {
		return nil, err
	}
	img, err := c.may.Decode(body)
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	at := func(share float64, of int) int { return int(share * float64(of)) }
	part := image.Rect(at(c.of.Crop[0], b.Dx()), at(c.of.Crop[1], b.Dy()), at(c.of.Crop[2], b.Dx()), at(c.of.Crop[3], b.Dy())).Add(b.Min).Intersect(b)
	if part.Empty() {
		return nil, fmt.Errorf("%w: a crop of nothing", ErrGem)
	}
	out := image.NewRGBA(image.Rectangle{Max: part.Size()})
	draw.Draw(out, out.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(out, out.Bounds(), img, part.Min, draw.Over)
	return out, nil
}

// Photograph makes the two pictures of a stone that are built in, the one for its
// page and the one for the grid (FR-020 and FR-021).
func Photograph(ctx context.Context, from Bytes, may picture.Limits, within func(image.Image, image.Point) image.Image, p WrittenPicture) (whole, small []byte, err error) {
	return PhotographIn(ctx, from, may, within, p, WholeRoom, SmallRoom)
}

// PhotographIn is Photograph for two rooms of the caller's.
func PhotographIn(ctx context.Context, from Bytes, may picture.Limits, within func(image.Image, image.Point) image.Image, p WrittenPicture, wholeRoom, smallRoom image.Point) (whole, small []byte, err error) {
	for _, one := range []struct {
		room image.Point
		into *[]byte
	}{{wholeRoom, &whole}, {smallRoom, &small}} {
		maker := freepicture.Maker{Images: cropped{from, p, may}, Room: one.room, Within: within, Quality: pictureQuality}
		made, err := maker.Make(ctx, article.Picture{Name: p.File, Link: p.Link, Author: p.Maker, Licence: p.Licence, Width: one.room.X, Height: one.room.Y})
		if err != nil {
			return nil, nil, err
		}
		*one.into = made.JPEG
	}
	return whole, small, nil
}
