package sources

import (
	"strings"
	"testing"

	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/photo"
)

// FR-003: every photograph is named with its maker, its own page and its licence; a stone
// with none has no line.
func TestThePhotographsAreCredited(t *testing.T) {
	t.Parallel()
	told, treated, _ := strings.Cut(Credits([]gems.Stone{
		{Name: "Ruby", Article: "Ruby", Revision: 7, Picture: &gems.Picture{File: "ruby.jpg", Page: "https://museum.example/ruby", Maker: "A museum", Licence: "CC0"}},
		{Name: "Taaffeite", Article: "Taaffeite", Revision: 8},
	}, photo.Album{{Words: "Spar", File: "s.jpg", Page: "https://museum.example/s", Maker: "Somebody", Licence: "CC0"}}, photo.Album{{Words: "Dyed agate", File: "a.jpg", Page: "https://museum.example/a", Maker: "\u5ce0", Shown: "Not this", Licence: "CC BY 4.0"},
		{Words: "Old", File: "b.jpg", Page: "https://museum.example/b", Maker: "Nobody", Licence: "Public domain"}}), "\n## ")
	const last = "| Dyed agate | [a.jpg](https://museum.example/a) | \u5ce0 | [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) |\n| Old | [b.jpg](https://museum.example/b) | Nobody | Public domain |\n"
	if !strings.Contains(treated, "| Spar | [s.jpg](https://museum.example/s) | Somebody | [CC0]") {
		t.Error("the photograph of light has no credit")
	}
	if !strings.HasSuffix(treated, last) {
		t.Errorf("the treatments' photographs end %q", treated[max(0, len(treated)-len(last)):])
	}
	const want = "| Ruby | [Ruby](https://en.wikipedia.org/w/index.php?oldid=7&title=Ruby) | [ruby.jpg](https://museum.example/ruby) | A museum | [CC0](https://creativecommons.org/publicdomain/zero/1.0/) |\n"
	if !strings.HasSuffix(told, want) {
		t.Errorf("the list ends %q", told[max(0, len(told)-len(want)):])
	}
	if strings.Contains(told, "Taaffeite") {
		t.Error("a stone with no photograph is credited")
	}
}
