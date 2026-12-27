package identify

import "testing"

// FR-070, FR-087: what may be entered for each test that has a figure.
func TestTheLimits(t *testing.T) {
	t.Parallel()
	for test, want := range map[Test][2]string{Index: {"1.000", "4.000"}, Second: {"1.000", "4.000"}, Gravity: {"0.50", "25.00"}, Birefringence: {"0.000", "1.000"}} {
		if least, most := Limits(test); least.String() != want[0] || most.String() != want[1] {
			t.Errorf("%v from %v to %v", test, least, most)
		}
	}
}
