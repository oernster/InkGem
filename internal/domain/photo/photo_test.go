package photo

import "testing"

func TestAPhotographByItsKey(t *testing.T) {
	t.Parallel()
	a := Album{{Key: "a", Maker: "Someone"}, {Key: "b", Maker: "Another"}}
	if got := (Picture{Maker: "\u5ce0", Shown: "Mine", Licence: "CC0"}).Credit(); got != "Mine, CC0" {
		t.Errorf("credited to %q", got)
	}
	if a.Of("b").Maker != "Another" || a.Of("c") != (Picture{}) {
		t.Errorf("%+v and %+v", a.Of("b"), a.Of("c"))
	}
}
