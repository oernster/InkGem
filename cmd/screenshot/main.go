// Command screenshot draws the atlas's screens on a computer, for the pictures
// in the README and on the project site:
//
//	go run ./cmd/screenshot -out docs
//
// The folder must exist.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"remarkablepro-common/infrastructure/pngfile"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"

	"inkgem"
	"inkgem/internal/application"
	"inkgem/internal/infrastructure/packed"
	"inkgem/internal/ui/shot"
)

func main() {
	out := flag.String("out", ".", "the folder the pictures are written to")
	flag.Parse()
	if err := run(*out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(out string) error {
	about, err := screens.NewAbout(inkgem.Manifest, inkgem.Logo)
	if err != nil {
		return fmt.Errorf("about: %w", err)
	}
	structures, err := packed.Structures()
	if err != nil {
		return err
	}
	indices, err := packed.Optics()
	if err != nil {
		return err
	}
	stones, err := packed.Gems()
	if err != nil {
		return err
	}
	pictures := atlas.Pictures{Read: packed.GemPicture, Log: log.Default()}
	shots, err := shot.Draw(application.Sources{Structures: structures, Optics: &indices, Stones: stones}, pictures, about, log.Default())
	if err != nil {
		return err
	}
	for _, sh := range shots {
		path := filepath.Join(out, sh.Name)
		if err := pngfile.Save(path, sh.Image); err != nil {
			return err
		}
		fmt.Println("wrote", path)
	}
	return nil
}
