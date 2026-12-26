package sources

import (
	"errors"
	"testing"

	"inkgem/internal/domain/gems"
)

// Every way a box writes a figure (FR-023, FR-024, NFR-ACCURATE-001).
func TestAFigureAsItsBoxWritesIt(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]string{
		"7.5\u20138":                             "7.5 to 8",
		"6.5 to 7":                               "6.5 to 7",
		"5 - 6":                                  "5 to 6",
		"6\u20136 1/2":                           "6 to 6.5",
		"10 (defining mineral)":                  "10 (defining mineral)",
		"~9.5":                                   "about 9.5",
		"c. 2.4":                                 "about 2.4",
		"Average 2.76":                           "about 2.76",
		"Up to 0.004":                            "up to 0.004",
		"5.6\u20136.0 g/cm³":                     "5.6 to 6.0",
		"3.52\u00b10.01":                         "3.51 to 3.53",
		"3.17 (\u00b1 0.04)":                     "3.13 to 3.21",
		"4.05 (+0.25\u22120.12)":                 "3.93 to 4.30 (given as 4.05 +0.25 \u22120.12)",
		"3.61 (+.15/\u2212.04)":                  "3.57 to 3.76 (given as 3.61 +0.15 \u22120.04)",
		"7.05 (+.04, -.10)":                      "6.95 to 7.09 (given as 7.05 +0.04 \u22120.10)",
		"3.06+0.20\u20130.06":                    "3.00 to 3.26 (given as 3.06 +0.20 \u22120.06)",
		"1.970 (+.060)":                          "1.970 to 2.030 (given as 1.970 +0.060)",
		"1.634\u20131.638 (+0.012, \u22120.006)": "1.628 to 1.650 (given as 1.634 to 1.638 +0.012 \u22120.006)",
		"4.19 calculated, 4.12 \u2013 4.32 measured":                        "4.12 to 4.32",
		"3.773 (measured), 3.78 (calculated)":                               "3.773",
		"3.86 calculated":                                                   "3.86 (calculated)",
		"2.65; variable 2.59\u20132.63 in impure varieties":                 "2.65; 2.59 to 2.63 (in impure varieties)",
		"4.5\u20135 parallel to one axis \n 6.5\u20137 perpendicular":       "4.5 to 5 (parallel to one axis); 6.5 to 7 (perpendicular)",
		"*Common pearl: 1.52\u20131.66\nBlack pearl: 1.53\u20131.69":        "1.52 to 1.66 (common pearl); 1.53 to 1.69 (black pearl)",
		"nω = 1.564\u20131.595,\n nε = 1.568\u20131.602":                    "ordinary ray 1.564 to 1.595; extraordinary ray 1.568 to 1.602",
		"nω = 1.925\u20131.961 \nnε = 1.980\u20132.015, 1.75 when metamict": "ordinary ray 1.925 to 1.961; extraordinary ray 1.980 to 2.015; 1.75 (when metamict)",
		"nα=1.745 nβ=1.748 nγ=1.754":                                        "least of three 1.745; middle of three 1.748; greatest of three 1.754",
		"no = 1.8159, ne = 1.7875":                                          "ordinary ray 1.8159; extraordinary ray 1.7875",
		"n = 1.483 \u2013 1.487":                                            "1.483 to 1.487",
		"δ = 0.0040\u20130.0070":                                            "0.0040 to 0.0070",
		"+0.036":                                                            "0.036",
		"\u22120.018 to \u22120.040":                                        "0.018 to 0.040",
		"3.18, to 3.56 if rich":                                             "3.18; 3.56 (if rich)",
	} {
		all, err := ranges(text)
		if got := (gems.Figure{Ranges: all}).String(); got != want || err != nil {
			t.Errorf("%q is %q, %v, not %q", text, got, err, want)
		}
	}
	for _, bad := range []string{"high", "None", "1.74 normal, but ranges from 1.714", "6.5 (other sources 7.5)", "first order", "1.2.3"} {
		if got, err := ranges(bad); !errors.Is(err, ErrSource) {
			t.Errorf("%q is taken as %v", bad, got)
		}
	}
}
