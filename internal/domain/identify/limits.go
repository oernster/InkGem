package identify

import "remarkablepro-common/domain/figures"

// Limits are the least and the most a reader may enter for a test that has a figure, wider
// than any gemstone's: they catch a slip of the finger and rule no stone out. Nothing slows
// light less than none at all, so an index is 1 or more.
func Limits(t Test) (least, most figures.Decimal) {
	of := func(least, most int64, places int) (figures.Decimal, figures.Decimal) {
		return figures.Decimal{Digits: least, Places: places}, figures.Decimal{Digits: most, Places: places}
	}
	switch t {
	case Gravity:
		return of(50, 2500, 2)
	case Birefringence:
		return of(0, 1000, 3)
	}
	return of(1000, 4000, 3)
}
