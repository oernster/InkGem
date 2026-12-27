package sources

import (
	"math"
	"slices"

	"inkgem/internal/domain/spectra"
)

// What makes a top of a spectrum a peak, in cm⁻¹ and in shares of the tallest.
const (
	groundAcross = 120.0 // what the ground is taken over: wider than any peak
	smoothAcross = 3.0
	peakApart    = 8.0
	peakReach    = 4.0  // how far from the smoothed top the measured one is looked for
	peakLeast    = 0.05 // of the tallest
	overNoise    = 6.0  // times what one place differs from the next
	inThousand   = 1000
)

// peaks are the tops that stand well over the ground beside them, the strongest first. The
// ground is what is left of a spectrum when everything narrower than groundAcross is gone.
func (c counted) peaks() (out []spectra.Peak) {
	if len(c.shift) < 2 {
		return nil
	}
	step := median(differences(c.shift))
	places := func(across float64) int { return int(across / step) }
	n := max(3, places(groundAcross))
	ground := averaged(lowest(averaged(c.light, 3), n), n)
	over := make([]float64, len(c.light))
	for i := range over {
		over[i] = c.light[i] - ground[i]
	}
	over = averaged(over, max(1, places(smoothAcross)))
	top := slices.Max(over)
	noise := overNoise * median(differences(c.light))
	for _, i := range spaced(over, tops(over), max(1, places(peakApart))) {
		if stands(over, i) < peakLeast*top || over[i] <= noise {
			continue
		}
		at := max(0, i-places(peakReach))
		for j := at; j <= min(len(c.light)-1, i+places(peakReach)); j++ {
			if c.light[j] > c.light[at] {
				at = j
			}
		}
		out = append(out, spectra.Peak{At: inTenths(c.shift[at]), Share: int(math.Round(over[i] / top * inThousand))})
	}
	slices.SortStableFunc(out, func(a, b spectra.Peak) int { return b.Share - a.Share })
	return out
}

// differences are how far each number is from the one before it.
func differences(of []float64) []float64 {
	out := make([]float64, len(of)-1)
	for i := range out {
		out[i] = math.Abs(of[i+1] - of[i])
	}
	return out
}

func median(of []float64) float64 {
	of = slices.Sorted(slices.Values(of))
	mid := len(of) / 2
	if len(of)%2 == 1 {
		return of[mid]
	}
	return (of[mid-1] + of[mid]) / 2
}

// around gives do the n numbers about each place, those past an end turned back at it.
func around(of []float64, n int, do func(of []float64) float64) []float64 {
	last := len(of) - 1
	turned := func(i int) int {
		for i < 0 || i > last {
			if i < 0 {
				i = -i - 1
			} else {
				i = 2*last + 1 - i
			}
		}
		return i
	}
	wide, out := make([]float64, len(of)+n), make([]float64, len(of))
	for i := range wide {
		wide[i] = of[turned(i-n/2)]
	}
	for i := range out {
		out[i] = do(wide[i : i+n])
	}
	return out
}

// averaged is the mean of the n numbers about each and lowest the least of them.
func averaged(of []float64, n int) []float64 {
	return around(of, n, func(of []float64) (sum float64) {
		for _, v := range of {
			sum += v
		}
		return sum / float64(n)
	})
}

func lowest(of []float64, n int) []float64 {
	return around(of, n, func(of []float64) float64 { return slices.Min(of) })
}

// tops are the places higher than both beside them; the middle of those as high as each other.
func tops(of []float64) (out []int) {
	for i := 1; i < len(of)-1; i++ {
		if of[i] <= of[i-1] {
			continue
		}
		end := i
		for end < len(of)-1 && of[end+1] == of[i] {
			end++
		}
		if end < len(of)-1 && of[end+1] < of[i] {
			out = append(out, (i+end)/2)
		}
		i = end
	}
	return out
}

// spaced leaves out each top nearer than so many places to a higher one that stays.
func spaced(of []float64, at []int, least int) (out []int) {
	order := slices.Clone(at)
	slices.SortStableFunc(order, func(a, b int) int {
		if of[a] > of[b] {
			return -1
		}
		return 1
	})
	for _, i := range order {
		if !slices.ContainsFunc(out, func(o int) bool { return max(o-i, i-o) < least }) {
			out = append(out, i)
		}
	}
	slices.Sort(out)
	return out
}

// stands is how far a top is over the higher of the two dips between it and what is higher
// than it on either side.
func stands(of []float64, i int) float64 {
	dip := func(step int) float64 {
		least := of[i]
		for j := i; j >= 0 && j < len(of) && of[j] <= of[i]; j += step {
			least = min(least, of[j])
		}
		return least
	}
	return of[i] - max(dip(-1), dip(1))
}
