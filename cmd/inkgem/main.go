// Command inkgem is the composition root: it builds every adapter, hands
// them to the run loop and owns nothing else.
package main

import (
	"context"
	"image"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/infrastructure/awake"
	"remarkablepro-common/infrastructure/launch"
	"remarkablepro-common/infrastructure/shelf"
	"remarkablepro-common/infrastructure/statefile"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"

	"inkgem"
	"inkgem/internal/application"
	"inkgem/internal/infrastructure/collection"
	"inkgem/internal/infrastructure/packed"
	"inkgem/internal/ui/app"
	"inkgem/internal/ui/layout"
	"inkgem/internal/ui/paint"
)

const (
	appName   = "inkgem"
	stateFile = "state.json"
	// stonesFile holds the reader's own stones (FR-083); copyFile is their copy, in the home
	// folder (FR-084).
	stonesFile = "collection.json"
	copyFile   = "inkgem-collection.html"
	// stateFormat versions the state file.
	stateFormat = 1
)

func main() {
	os.Exit(run())
}

func run() int {
	// The window keeps the portrait size, the panel's own shape (FR-008).
	session, ok := launch.Start(appName, inkgem.Version, image.Pt(layout.Portrait.Width, layout.Portrait.Height))
	if !ok {
		return 1
	}
	defer session.End()
	log := session.Log

	// From here only what is built into the binary can end the run.
	info, err := screens.NewInfo(screens.Files{
		Manifest: inkgem.Manifest, Logo: inkgem.Logo, Subtitle: application.Subtitle, Version: inkgem.Version,
		Licence: inkgem.Licence, Address: inkgem.LicenceAddress, Credits: paint.Credits,
	})
	if err != nil {
		log.Printf("about: %v", err)
	}
	fonts, err := canvas.NewFonts()
	if err != nil {
		log.Printf("%v", err)
		return 1
	}
	builtIn, err := packed.Sources()
	if err != nil {
		log.Printf("%v", err)
		return 1
	}
	pictures := atlas.Pictures{Read: packed.Picture, Log: log}

	home, err := os.UserHomeDir()
	if err != nil {
		log.Printf("the home folder: %v", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	app.New(app.Deps{
		Tablet: loop.Tablet{
			Stock: shelf.Open(session.Cache, inkgem.Agent(), log), Has: atlas.Has(fonts), Log: log, Screen: session.Screen,
			After: time.After, Awake: awake.New(appName, log).Hold, Info: info,
		},
		Desk: application.Open(builtIn, statefile.New[worded.State[application.Page]](filepath.Join(session.Config, stateFile), stateFormat),
			session.Notebooks(),
			application.Cabinet{Stones: collection.At(filepath.Join(session.Config, stonesFile)), Copier: collection.CopyTo(filepath.Join(home, copyFile), theme.Ink)}, log),
		Painters: loop.Painters[app.Painter]{
			Landscape: paint.New(layout.Landscape, fonts, info.About).Showing(pictures),
			Portrait:  paint.New(layout.Portrait, fonts, info.About).Showing(pictures),
		},
	}).Run(ctx)
	return 0
}
