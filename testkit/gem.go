// Package testkit holds what the atlas's tests share: what is built in, read once. Only
// test files may import it; the structural guard refuses it anywhere else.
package testkit

import (
	"image"
	"sync"

	"inkgem/internal/application"
	"inkgem/internal/infrastructure/packed"
)

var loaded = sync.OnceValue(func() application.Sources {
	structures, err := packed.Structures()
	if err != nil {
		panic(err) // a build defect, which packed's own test names
	}
	indices, err := packed.Optics()
	if err != nil {
		panic(err)
	}
	stones, err := packed.Gems()
	if err != nil {
		panic(err)
	}
	return application.Sources{Structures: structures, Optics: &indices, Stones: stones}
})

// Sources are what is built in, read once.
func Sources() application.Sources { return loaded() }

// Picture stands for a stone's photograph: a plain grey one, so that a photograph changed or
// added changes no golden image.
func Picture(string, bool) (image.Image, error) {
	const wide, tall, grey = 400, 300, 0xc0
	img := image.NewGray(image.Rect(0, 0, wide, tall))
	for i := range img.Pix {
		img.Pix[i] = grey
	}
	return img, nil
}
