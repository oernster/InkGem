// Command screenshot draws the atlas's screens on a computer, for the pictures
// in the README and on the project site:
//
//	go run ./cmd/screenshot -out docs
//
// The folder must exist.
package main

import (
	"fmt"
	"log"

	"remarkablepro-common/infrastructure/pngfile"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/screens"

	"inkgem"
	"inkgem/internal/infrastructure/packed"
	"inkgem/internal/ui/shot"
)

func main() { pngfile.Command(draw) }

// draw draws every screen over what is built in.
func draw() ([]shots.Shot, error) {
	about, err := screens.NewAbout(inkgem.Manifest, inkgem.Logo)
	if err != nil {
		return nil, fmt.Errorf("about: %w", err)
	}
	builtIn, err := packed.Sources()
	if err != nil {
		return nil, err
	}
	pictures := atlas.Pictures{Read: packed.Picture, Log: log.Default()}
	return shot.Draw(builtIn, pictures, about, log.Default())
}
