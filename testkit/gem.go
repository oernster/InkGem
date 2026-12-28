// Package testkit holds what the atlas's tests share: what is built in, read once. Only
// test files may import it; the structural guard refuses it anywhere else.
package testkit

import (
	"sync"

	"inkgem/internal/application"
	"inkgem/internal/infrastructure/packed"
)

var loaded = sync.OnceValue(func() application.Sources {
	from, err := packed.Sources()
	if err != nil {
		panic(err) // a build defect, which packed's own tests name
	}
	return from
})

// Sources are what is built in, read once.
func Sources() application.Sources { return loaded() }
