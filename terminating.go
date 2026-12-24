package decimal

import "math/bits"

// terminatingScale returns the smallest n >= 0 for which x*10^n/y
// is integral, or false if no such n exists. Both inputs are nonzero.
func terminatingScale(x, y uint64) (int, bool) {
	// The part of y coprime to 10 must already divide x.
	twos := bits.TrailingZeros64(y)
	y >>= uint(twos)
	fives := 0
	for y%5 == 0 {
		y /= 5
		fives++
	}
	if x%y != 0 {
		return 0, false
	}

	// Each decimal place supplies one factor of each kind.
	twos -= bits.TrailingZeros64(x)
	for fives > 0 && x%5 == 0 {
		x /= 5
		fives--
	}
	return max(twos, fives), true
}
