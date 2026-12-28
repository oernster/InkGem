package main

import (
	"testing"

	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"

	"inkgem"
	"inkgem/internal/ui/shot"
	"inkgem/testkit"
)

// Every screen in both layouts over what is built in, each inspected against
// its drawing before it was kept (FR-001 to FR-003, NFR-COLOUR-004).
func TestTheScreensMatchTheirGoldens(t *testing.T) {
	about, err := screens.NewAbout(inkgem.Manifest, inkgem.Logo)
	if err != nil {
		t.Fatal(err)
	}
	pictures := atlas.Pictures{Read: commonkit.Picture, Log: &commonkit.Log{}}
	shots, err := shot.Draw(testkit.Sources(), pictures, about, &commonkit.Log{})
	if err != nil {
		t.Fatal(err)
	}
	commonkit.Goldens(t, shots)
}
