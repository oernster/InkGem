package sources

import (
	"strings"
	"testing"

	"inkgem/internal/domain/gems"
)

// FR-003: every photograph is named with its maker, its own page and its licence; a stone
// with none has no line.
func TestThePhotographsAreCredited(t *testing.T) {
	t.Parallel()
	told := Credits([]gems.Stone{
		{Name: "Ruby", Article: "Ruby", Revision: 7, Picture: &gems.Picture{File: "ruby.jpg", Page: "https://museum.example/ruby", Maker: "A museum", Licence: "CC0"}},
		{Name: "Taaffeite", Article: "Taaffeite", Revision: 8},
	})
	const want = "| Ruby | [Ruby](https://en.wikipedia.org/w/index.php?oldid=7&title=Ruby) | [ruby.jpg](https://museum.example/ruby) | A museum | [CC0](https://creativecommons.org/publicdomain/zero/1.0/) |\n"
	if !strings.HasSuffix(told, want) {
		t.Errorf("the list ends %q", told[max(0, len(told)-len(want)):])
	}
	if strings.Contains(told, "Taaffeite") {
		t.Error("a stone with no photograph is credited")
	}
}
