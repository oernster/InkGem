package gems

import (
	"slices"
	"testing"
)

// A range is shown as one; an exact figure as itself (FR-024).
func TestARangeIsShownAsOne(t *testing.T) {
	t.Parallel()
	about, upTo := span(t, "2.76", "2.76"), span(t, "0", "0.004")
	about.Mark, upTo.Mark = About, UpTo
	for want, r := range map[string]Range{"7.5 to 8": span(t, "7.5", "8"), "10": span(t, "10", "10"), "about 2.76": about, "up to 0.004": upTo} {
		if got := r.String(); got != want {
			t.Errorf("%q, not %q", got, want)
		}
	}
	if !span(t, "1", "2").Meets(span(t, "2", "3")) || span(t, "1", "2").Meets(span(t, "2.1", "3")) || span(t, "4", "5").Meets(span(t, "2", "3")) {
		t.Error("ranges meet where they have a value in common and nowhere else")
	}
}

// The span takes in both indices; a range that holds in one case only stands apart
// with its note (FR-024 and FR-027).
func TestSpanAndCases(t *testing.T) {
	t.Parallel()
	slow, fast := span(t, "1.980", "2.015"), span(t, "1.925", "1.961")
	slow.Ray, fast.Ray = Extraordinary, Ordinary
	odd := span(t, "1.75", "1.75")
	odd.Note = "when metamict"
	f := held(slow, fast, odd)
	if got := f.Short(); got != "1.925 to 2.015" {
		t.Errorf("the span is %q", got)
	}
	if got := f.String(); got != "extraordinary ray 1.980 to 2.015; ordinary ray 1.925 to 1.961; 1.75 (when metamict)" {
		t.Errorf("in full it is %q", got)
	}
	if got := f.Cases(); len(got) != 2 || got[1] != odd {
		t.Errorf("the cases are %v", got)
	}
	if !f.Two() || held(slow, odd).Two() || (Figure{}).Two() {
		t.Error("two indices are two rays named, a case aside")
	}
	alone := held(odd)
	if got := alone.Short(); got != "1.75" {
		t.Errorf("a figure with a note alone is %q", got)
	}
	same := span(t, "2.59", "2.63")
	same.Note = "in impure varieties"
	if got := held(span(t, "2.65", "2.65"), same).Short(); got != "2.65" {
		t.Errorf("a case of the same ray is taken in: %q", got)
	}
	nearly := span(t, "1", "1")
	nearly.Mark = About
	if got := held(nearly, span(t, "2", "2")).Short(); got != "about 1 to 2" {
		t.Errorf("a span of which one end is about is %q", got)
	}
	if (Figure{}).Short() != "" || (Figure{}).Known() || (Figure{}).Cases() != nil {
		t.Error("nothing held is not known, never nought")
	}
}

func TestTheFieldsAndTheRaysHaveNames(t *testing.T) {
	t.Parallel()
	for f := range Fields {
		if f.String() == "" || f.Under() == "" {
			t.Errorf("field %d has no name", f)
		}
	}
	for r := AnyRay + 1; r < RayNames; r++ {
		if r.String() == "" {
			t.Errorf("ray %d has no name", r)
		}
	}
}

// The colours in a source's words; what a slice shows is not the stone's colour.
func TestTheColoursNamed(t *testing.T) {
	t.Parallel()
	for text, want := range map[string][]Colour{
		"Green, bluish green":                        {Green, Blue},
		"Colorless; pale purple. Rose":               {Violet, Pink, Colourless},
		"Brown to black, colourless in thin section": {Brown, Black},
		"Reddish, yellowish, whitish":                {Red, Yellow, White},
		"Red in transmitted light":                   nil,
		"any":                                        nil,
		"Raspberry red, golden and greenish-gray":    {Red, Yellow, Green},
		"azurite blue":                               {Blue},
	} {
		got := Named(text)
		want = slices.Clone(want)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%q names %v, not %v", text, got, want)
		}
	}
	if Colourless.String() != "colourless" || len(Named("purplish or orangish")) != 2 {
		t.Error("the colours are misnamed")
	}
}
