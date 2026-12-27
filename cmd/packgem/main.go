// Command packgem makes the data built into the atlas from the published sources
// (REQUIREMENTS.md 6), each read at the version recorded beside it. Every answer is
// kept in build/sources, so a second run asks for nothing:
//
//	go run ./cmd/packgem
//	go run ./cmd/packgem -only gems
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"remarkablepro-common/infrastructure/answers"
	"remarkablepro-common/infrastructure/pace"
	"remarkablepro-common/infrastructure/wikibox"
	"remarkablepro-common/infrastructure/wikipedia"
)

const (
	target = "internal/infrastructure/packed/data"
	kept   = "build/sources"
	// patience is how long everything may take.
	patience = time.Hour
	// agent is how the command names itself to the sites it asks.
	agent = "InkGem-research/0.1"
)

// rules are the pace each site is asked at.
var rules = pace.Rules{Gap: 9 * time.Second, Limit: time.Minute, Patience: 5 * time.Minute, Rest: time.Minute}

// parts are what can be made alone, in the order they are made.
var parts = []string{"structures", "gems", "optics", "spectra", "origins", "treatments", "photos"}

// maker is what the parts are made with.
type maker struct {
	client *http.Client
	wiki   wikipedia.Source
}

func main() {
	only := flag.String("only", "", "make one part alone: "+strings.Join(parts, ", "))
	flag.Parse()
	ctx, stop := context.WithTimeout(context.Background(), patience)
	defer stop()
	paced := pace.New(http.DefaultTransport, rules, pace.SystemClock{}, agent)
	client := &http.Client{Transport: answers.Kept{Folder: kept, Next: paced.Client(wikipedia.Kind).Transport}}
	m := maker{client: client, wiki: wikipedia.New(client, wikipedia.API, log.Default())}
	made := map[string]func(context.Context) error{
		"structures": m.structures, "optics": Optics, "gems": m.gems,
		"spectra": m.spectra, "origins": m.origins, "treatments": m.treatments, "photos": photos,
	}
	var err error
	if *only != "" && made[*only] == nil {
		err = fmt.Errorf("there is no part called %s", *only)
	}
	for _, p := range parts {
		if err == nil && (*only == "" || *only == p) {
			err = made[p](ctx)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// structures makes the crystals from their files and the articles they are checked by.
func (m maker) structures(ctx context.Context) error {
	want, err := StructurePages()
	if err != nil {
		return err
	}
	pages, err := wikibox.Pages(ctx, m.client, wikipedia.API, want)
	if err != nil {
		return err
	}
	return Structures(ctx, pages)
}
