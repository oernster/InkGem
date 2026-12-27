package sources

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"remarkablepro-common/domain/passage"

	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/spectra"
)

// WrittenLine is a line of the list of stones that change colour as they are turned, word for
// word, with the colour of the stones it stands under.
type WrittenLine struct{ Of, Line string }

// WrittenTurned is what is kept by hand of one of them. Quote is where Herbert Smith says what
// he saw.
type WrittenTurned struct {
	spectra.Turned
	Lines []WrittenLine
	Quote string
}

// WrittenColours is the article with the list and the stones.
type WrittenColours struct {
	Article  string
	Revision int64
	Stones   []WrittenTurned
}

// ColourPassages are all the lines and sentences to be held to their articles.
func ColourPassages(in WrittenColours) map[string]passage.Passage {
	out := map[string]passage.Passage{}
	for _, w := range in.Stones {
		for i, p := range w.Says {
			out[fmt.Sprintf("the colours of %s %d", w.Stone, i+1)] = p
		}
		if len(w.Heated.Sentences) > 0 {
			out["heating "+w.Stone] = w.Heated
		}
		for i, l := range w.Lines {
			out[fmt.Sprintf("the list of %s %d", w.Stone, i+1)] = passage.Passage{Article: in.Article, Revision: in.Revision, Sentences: []string{l.Line}}
		}
	}
	return out
}

// listLine is a line of the list: what it calls the stone, how strong the change is, the colours.
var listLine = regexp.MustCompile(`^(\w+).* \((?:[^()]*; )?([a-z ]+)\): (.+)$`)

// Colours reads the list and holds what else is written of a stone to its article's words in the
// atlas or to its sentences and what Herbert Smith saw to his book (FR-092).
func Colours(in WrittenColours, book []byte, stones *gems.Atlas) (out []spectra.Turned, faults error) {
	for _, w := range in.Stones {
		s := stones.Stone(w.Stone)
		if s == nil {
			faults = errors.Join(faults, fmt.Errorf("%w: no stone called %q", ErrSpectra, w.Stone))
			continue
		}
		t := w.Turned
		for _, l := range w.Lines {
			m := listLine.FindStringSubmatch(l.Line)
			if m == nil {
				faults = errors.Join(faults, fmt.Errorf("%w: a line of %s written %q", ErrSpectra, w.Stone, l.Line))
				continue
			}
			for way := range strings.SplitSeq(m[3], ", or ") {
				t.Listed = append(t.Listed, spectra.Listed{Of: l.Of, Name: m[1], Strength: m[2], Colours: strings.Split(way, " / ")})
			}
		}
		says := s.Words[gems.Pleochroism].Text
		for _, p := range w.Says {
			says += " " + p.Text()
		}
		faults = errors.Join(faults, saidOf(w, says))
		if len(w.Seen) > 0 {
			faults = errors.Join(faults, quoted(string(book), w.Quote))
		}
		out = append(out, t)
	}
	return out, faults
}

// saidOf refuses a colour, a direction or a strength that a stone's sources do not have.
func saidOf(w WrittenTurned, says string) (faults error) {
	holds := func(says string, of ...string) {
		for _, words := range of {
			if !strings.Contains(strings.ToLower(says), strings.ToLower(words)) {
				faults = errors.Join(faults, fmt.Errorf("%w: nothing says %q of %s", ErrSpectra, words, w.Stone))
			}
		}
	}
	holds(says, w.Named...)
	holds(says, strings.TrimPrefix(w.Strength, "very "))
	for _, a := range w.Axes {
		holds(says, a.Words)
	}
	holds(w.Quote, w.Seen...)
	return faults
}
