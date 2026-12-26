package sources

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"testing"

	"remarkablepro-common/infrastructure/picture"
	"remarkablepro-common/infrastructure/pinned"
)

// answer is what an address answers.
type answer struct {
	body []byte
	err  error
}

func (a answer) Bytes(context.Context, string) ([]byte, error) { return a.body, a.err }

// red is a picture of nothing at the left and red at the right.
func red(t *testing.T) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 200, 100))
	draw.Draw(img, image.Rect(100, 0, 200, 100), image.NewUniform(color.NRGBA{R: 255, A: 255}), image.Point{}, draw.Src)
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func asItIs(img image.Image, _ image.Point) image.Image { return img }

// A photograph is cut to the part named, on white where there was nothing; it is made
// twice (FR-020 and FR-021).
func TestAPhotographIsCutToItsPart(t *testing.T) {
	t.Parallel()
	body := red(t)
	p := WrittenPicture{File: "a.png", Page: "a", Maker: "A", Licence: "CC0", Link: "a", Sum: pinned.Sum(body), Crop: [4]float64{0.25, 0, 0.75, 0.5}}
	whole, small, err := Photograph(t.Context(), answer{body: body}, picture.Standard(), asItIs, p)
	if err != nil || len(small) == 0 {
		t.Fatal(err)
	}
	img, err := jpeg.Decode(bytes.NewReader(whole))
	if err != nil || img.Bounds().Size() != image.Pt(100, 50) {
		t.Fatalf("%v, %v", img.Bounds(), err)
	}
	near := func(x int, want color.NRGBA) bool {
		c := color.NRGBAModel.Convert(img.At(x, 25)).(color.NRGBA)
		const off = 8
		return max(c.R, want.R)-min(c.R, want.R) < off && max(c.G, want.G)-min(c.G, want.G) < off
	}
	if !near(20, color.NRGBA{R: 255, G: 255}) || !near(80, color.NRGBA{R: 255}) {
		t.Errorf("the left is %v and the right %v", img.At(20, 25), img.At(80, 25))
	}
}

// Another picture under the same address, one under no free licence and a part of
// nothing are refused.
func TestAPhotographThatIsNotTheOneRecorded(t *testing.T) {
	t.Parallel()
	body := red(t)
	good := WrittenPicture{File: "a.png", Maker: "A", Licence: "CC0", Link: "a", Sum: pinned.Sum(body), Crop: [4]float64{0, 0, 1, 1}}
	for name, c := range map[string]struct {
		from   answer
		change func(*WrittenPicture)
	}{
		"another picture": {answer{body: []byte("another")}, func(*WrittenPicture) {}},
		"no answer":       {answer{err: errors.New("none")}, func(*WrittenPicture) {}},
		"no licence":      {answer{body: body}, func(p *WrittenPicture) { p.Licence = "CC BY-NC 4.0" }},
		"no part":         {answer{body: body}, func(p *WrittenPicture) { p.Crop = [4]float64{} }},
		"no picture":      {answer{body: []byte("words")}, func(p *WrittenPicture) { p.Sum = pinned.Sum([]byte("words")) }},
	} {
		p := good
		c.change(&p)
		if _, _, err := Photograph(t.Context(), c.from, picture.Standard(), asItIs, p); err == nil {
			t.Errorf("%s is taken", name)
		}
	}
}
