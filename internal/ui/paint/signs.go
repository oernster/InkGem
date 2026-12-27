package paint

import (
	"remarkablepro-common/ui/atlas"

	"inkgem/internal/application"
)

// firsts go from a page of a subject to the one it opens on. A subject with a page
// of every figure has the way back from it under Act.
var firsts = atlas.Firsts{Control: map[int]atlas.Control{
	int(application.Gemstones): atlas.ToList, int(application.Minerals): atlas.ToList, int(application.Light): atlas.ToList,
	int(application.Cut): atlas.ToList, int(application.Crystals): atlas.ToList, int(application.Identify): atlas.ToList,
	int(application.Spectra): atlas.ToList, int(application.Origins): atlas.ToList, int(application.Treatments): atlas.ToList, int(application.Collection): atlas.ToList,
}}
