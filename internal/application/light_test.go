package application_test

import (
	"math"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"

	. "inkgem/internal/application"
	"inkgem/internal/domain/optics"
)

// value is a figure of a page by its name.
func value(t *testing.T, rows []atlas.Row, label string) string {
	t.Helper()
	i := slices.IndexFunc(rows, func(r atlas.Row) bool { return r.Label == label })
	if i < 0 {
		t.Fatalf("no figure called %q", label)
	}
	return rows[i].Value
}

func has(rows []atlas.Row, label string) bool {
	return slices.ContainsFunc(rows, func(r atlas.Row) bool { return r.Label == label })
}

// place is where a stone stands in the lists.
func place(t *testing.T, d desk, key string) int {
	t.Helper()
	i := slices.IndexFunc(d.Optics.Stones, func(s optics.Stone) bool { return s.Key == key })
	if i < 0 {
		t.Fatalf("no index of %s", key)
	}
	return i
}

const farther = 1000 // more steps than anything has

// FR-002, FR-003, FR-040, FR-041: the page opens on diamond as it is drawn.
func TestOneRay(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Light)
	page := d.TheLight()
	same(t, "the title", page.Title, "Light leaving a diamond")
	same(t, "its figures are", d.Head().Kind, "Worked out")
	same(t, "their source", d.Head().Credit, "Index: F. Peter, 1923, from refractiveindex.info, CC0.")
	for label, want := range map[string]string{
		"Index of the stone": "2.4173", "Angle outside": "55.77°", "Thrown back": "19.8%", "No light leaves past": "24.44°", "One polarisation all leaves": "22.47°",
	} {
		same(t, label, value(t, page.Rows, label), want)
	}
	same(t, "on the drawing", strings.Join([]string{page.Arrives, page.Leaves, page.Goes, page.Thrown}, "; "), "20°; 55.8°; 80% goes out; 20% thrown back")
	same(t, "why it matters", strings.HasPrefix(page.Words, "Diamond bends light so strongly"), true)

	d.SendLight(true)
	page = d.TheLight()
	same(t, "going in", page.Title, "Light going into a diamond")
	same(t, "the angle", value(t, page.Rows, "Angle inside"), "8.13°")
	same(t, "a critical angle", has(page.Rows, "No light leaves past"), false)
	same(t, "what goes on", strings.HasSuffix(page.Goes, "goes in"), true)
}

// FR-041: past the critical angle only the ray thrown back is left.
func TestNoWayOut(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Light)
	d.TurnLight(5)
	page := d.TheLight()
	same(t, "the angle", page.Angle.Value, "25.0°")
	same(t, "outside", value(t, page.Rows, "Angle outside"), "none")
	same(t, "on the drawing", page.Goes+"; "+page.Leaves+"; "+page.Thrown, "no light goes out; ; 100% thrown back")
	same(t, "said", strings.HasPrefix(page.Words, "At this angle no light leaves the stone"), true)
	d.LightIn("quartz")
	d.TurnLight(-5)
	same(t, "of another stone", strings.HasPrefix(d.TheLight().Words, "A ray that meets this surface at more than 40.4°"), true)
}

// FR-040: the arrows stop at their ends, which are drawn in grey; Reset puts the
// approved drawing back and leaves the stone.
func TestTheArrowsOfLight(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Light)
	d.TurnLight(-farther)
	d.ShiftLight(-farther)
	page := d.TheLight()
	same(t, "the least angle", page.Angle, Stepper{Label: "Angle inside", Value: "0.0°", More: true})
	same(t, "the shortest", page.Wave, Stepper{Label: "Light", Value: "400 nm", More: true})
	seen := []string{page.Wave.Value}
	for d.TheLight().Wave.More {
		d.ShiftLight(1)
		seen = append(seen, d.TheLight().Wave.Value)
	}
	same(t, "the light there is", len(seen), 31)
	for _, line := range []string{"430.8 nm", "589.3 nm", "686.7 nm", "700 nm"} {
		same(t, line, slices.Contains(seen, line), true)
	}
	d.TurnLight(farther)
	page = d.TheLight()
	same(t, "the greatest angle", page.Angle, Stepper{Label: "Angle inside", Value: "89.0°", Less: true})
	d.SendLight(true)
	page = d.TheLight()
	same(t, "almost along it", page.Thrown != "100% thrown back", true)
	d.LightIn("ruby")
	d.ResetLight()
	page = d.TheLight()
	same(t, "after Reset", page.Title+" "+page.Angle.Value+" "+page.Wave.Value, "Light leaving a ruby 20.0° 589.3 nm")
}

// FR-040: a share that is almost none or almost all is not told as none or all.
func TestASmallShareIsNotNone(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Light)
	for _, s := range d.Optics.Stones {
		d.LightIn(s.Key)
		for _, into := range []bool{true, false} {
			d.SendLight(into)
			d.ShiftLight(-farther)
			for more := true; more; {
				d.TurnLight(-farther)
				for d.TheLight().Angle.More {
					d.TurnLight(1)
					page := d.TheLight()
					share := page.Meeting.Thrown.Unpolarised
					if page.Held && ((page.Thrown == "100% thrown back") != (share == 1) || page.Thrown == "0% thrown back" || strings.HasPrefix(page.Goes, "0%")) {
						t.Errorf("%s at %s in %s: %v told as %s and %s", s.Key, page.Angle.Value, page.Wave.Value, share, page.Thrown, page.Goes)
					}
				}
				more = d.TheLight().Wave.More
				d.ShiftLight(1)
			}
		}
	}
}

// FR-042: the lines start at ((n − 1)/(n + 1))², that in the page falls to nothing at
// Brewster's angle and all of it is thrown back past the critical one.
func TestHowMuchIsThrownBack(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Light)
	d.SeeLight(ThrownBack)
	page := d.TheThrownBack()
	const n, near = 2.4173, 1e-3
	straight := math.Pow((n-1)/(n+1), 2)
	for i, brewster := range []float64{math.Atan(n), math.Atan(1 / n)} {
		g := page.Graphs[i]
		for _, line := range []Curve{g.Across, g.InPage, g.Unpolarised} {
			if math.Abs(line[0][1]-straight) > near {
				t.Errorf("%s: straight on %v, not %v", g.Name, line[0][1], straight)
			}
			if end := line[len(line)-1]; end[1] != 1 {
				t.Errorf("%s: %v at the end", g.Name, end)
			}
		}
		least := slices.MinFunc(g.InPage, func(a, b [2]float64) int { return int(math.Copysign(1, a[1]-b[1])) })
		if least[1] > near || math.Abs(least[0]-brewster/(math.Pi/2)) > 0.01 {
			t.Errorf("%s: the least in the page is at %v, not at Brewster's angle", g.Name, least)
		}
	}
	same(t, "going in", page.Graphs[0].Past, 0)
	same(t, "coming out", page.Graphs[1].PastSays, "past 24.4°")
	same(t, "of what", page.In, "Diamond in air, 589.3 nm")
	same(t, "said", page.Words, "Straight on, 17% is thrown back, going in or coming out.")
}

// FR-043: diamond's index and spread; the stones' scales are of the same length and hold
// their lines.
func TestByColour(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Light)
	d.SeeLight(ByColour)
	page := d.TheByColour()
	same(t, "its figures are", d.Head().Kind, "Measured")
	same(t, "their sources", d.Head().Credit, "Index: Peter, 1923; Malitson and Dodge, 1972; Ghosh, 1999, from refractiveindex.info, CC0.")
	same(t, "diamond", page.Stones[0].Index+" "+page.Stones[0].Spread, "2.4173 0.0444")
	same(t, "sapphire", page.Stones[1].Titled+", "+page.Stones[1].Whose, "Colourless sapphire, ordinary, measured on synthetic sapphire at 20 °C")
	same(t, "the colours", len(page.Bands), 7)
	same(t, "from end to end", page.Bands[0].From+page.Bands[6].To, 1)
	same(t, "the wavelengths named", strings.Join(page.Ticks, " "), "400 450 500 550 600 650 700")
	for _, s := range page.Stones {
		same(t, s.Name, len(s.Ticks), len(page.Stones[0].Ticks))
		for _, p := range s.Line {
			if p[1] < 0 || p[1] > 1 {
				t.Errorf("%s leaves its scale at %v", s.Name, p)
			}
		}
	}
}

// FR-044: past the ends of a record nothing is drawn and the page says so.
func TestOutsideTheRecord(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Light)
	short := 0
	for _, s := range d.Optics.Stones {
		of, _ := d.Optics.Of(s.Key)
		low, high := of[0].Range()
		for _, past := range []optics.Nanometres{low - 1, high + 1} {
			if _, held := of[0].Index(past); held {
				t.Errorf("%s has an index at %v", s.Key, past)
			}
		}
		if low <= 400 {
			continue
		}
		short++
		d.LightIn(s.Key)
		d.ShiftLight(-farther)
		ray := d.TheLight()
		same(t, s.Key, ray.Held, false)
		same(t, "its index", value(t, ray.Rows, "Index of the stone"), NotMeasured)
		same(t, "why", strings.Contains(ray.Words, "was measured from"), true)
		d.SeeLight(ThrownBack)
		back := d.TheThrownBack()
		same(t, "lines thrown back", back.Held || len(back.Graphs[0].Across) > 0, false)
		d.CutLight()
		same(t, "a cut one", value(t, d.TheCut().Rows, "The index at 400 nm"), NotMeasured)
		same(t, "paths in it", len(d.TheCut().Paths), 0)
		d.SeeLight(ColourStones)
		for _, on := range []string{"diamond", "quartz", s.Key} { // so that it is the last chosen
			if !d.TheLightStones().Rows[place(t, d, on)].On {
				d.PickLight(place(t, d, on))
			}
		}
		d.SeeLight(ByColour)
		for _, g := range d.TheByColour().Stones {
			if g.Whose == "" || g.Held && g.Name == ray.Stone {
				t.Errorf("%s: %+v", s.Key, g.Index)
			}
			if g.Name == ray.Stone && (g.From <= 0 || g.Line[0][0] < g.From) {
				t.Errorf("%s is drawn from %v, its record from %v", s.Key, g.Line[0][0], g.From)
			}
		}
	}
	if short == 0 {
		t.Error("every record reaches every colour, so this test proves nothing")
	}
}

// FR-045, FR-046: every page that follows a ray says on what the index was measured; for
// a stone with more than one it says that a real ray splits.
func TestWhoseIndexItIs(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Light)
	for _, s := range d.Optics.Stones {
		d.LightIn(s.Key)
		d.CutLight()
		of, _ := d.Optics.Of(s.Key)
		for _, said := range []string{d.TheLight().Whose, d.TheThrownBack().Whose, d.TheCut().Words} {
			same(t, s.Key+" splits", strings.Contains(said, "a real ray splits in two"), of[0].Ray != optics.Only)
			same(t, s.Key+" names what was measured", strings.Contains(said, of[0].Material) && strings.Contains(said, of[0].Temperature), true)
		}
	}
	d.LightIn("ruby")
	same(t, "ruby", strings.Contains(d.TheLight().Whose, "measured on colourless sapphire"), true)
	d.LightIn("alexandrite")
	same(t, "one of three", strings.HasPrefix(d.TheLight().Whose, "The index is the one of three along axis "), true)
}

// FR-043: up to three stones side by side; the first chosen gives way to a fourth and the
// last is never taken away.
func TestChoosingStones(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Light)
	d.SeeLight(ByColour)
	d.First()
	same(t, "the list", d.TheLightStones().Title, "Choose stones")
	names := func() string {
		var out []string
		for _, s := range d.TheByColour().Stones {
			out = append(out, s.Name)
		}
		return strings.Join(out, ", ")
	}
	d.PickLight(place(t, d, "ruby"))
	same(t, "a fourth", names(), "Colourless sapphire, Quartz, Ruby")
	d.PickLight(place(t, d, "quartz"))
	d.PickLight(place(t, d, "ruby"))
	d.PickLight(place(t, d, "sapphire-colourless"))
	same(t, "the last", names(), "Colourless sapphire")
	d.PickLight(place(t, d, "spinel"))
	same(t, "another", names(), "Colourless sapphire, Spinel")

	d.SeeLight(ThrownBack)
	d.First()
	page := d.TheLightStones()
	same(t, "of one", page.Title, "Choose a stone")
	same(t, "the one showing", page.Rows[place(t, d, "diamond")].On, true)
	d.PickLight(place(t, d, "yag"))
	same(t, "back on the page it was opened from", d.TheThrownBack().Title, "How much YAG's surface throws back")
	same(t, "that page", d.Page().Light.View, ThrownBack)
}
