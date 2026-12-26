package sources

import (
	"fmt"
	"strings"

	"remarkablepro-common/infrastructure/freepicture"

	"inkgem/internal/domain/gems"
)

// creditsHead is the top of SOURCES.md.
const creditsHead = `# Sources of the photographs

The articles and the photographs of the gemstones and minerals built into InkGem.
` + "`cmd/packgem`" + ` writes this file with them, so the two always agree.
[NOTICE.md](NOTICE.md) has the other sources.

The figures and the words are Wikipedia's, under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/), from the revision
named. The pictures come from Wikimedia Commons and the Smithsonian's National Museum
of Natural History, made smaller; some are cut to the stone and the grid of gemstones
shows the middle of each. Each is linked to its own page there and to its licence. A picture in the public domain has no licence to link: its
file says why it is free. Where no picture is named, none is built in.

`

// Credits are the photographs of the stones and who made them, as SOURCES.md says it.
func Credits(all []gems.Stone) string {
	var out strings.Builder
	out.WriteString(creditsHead)
	fmt.Fprintf(&out, freepicture.Head, "Stone")
	for _, s := range all {
		if p := s.Picture; p != nil {
			out.WriteString(freepicture.CreditAt(p.Page, freepicture.Cell(s.Name), s.Article, s.Revision, p.File, p.Maker, p.Licence))
		}
	}
	return out.String()
}
