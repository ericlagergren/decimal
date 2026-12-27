package arith

import (
	"math/big"
	"math/bits"
)

const MaxLength = 20

// Length returns the number of digits in x.
func Length(x uint64) int {
	if x < 10 {
		return 1
	}
	// From https://graphics.stanford.edu/~seander/bithacks.html#IntegerLog10
	r := int((bits.Len64(x) * 1233) >> 12)
	if p, _ := Pow10(uint64(r)); x < p {
		return r
	}
	return r + 1
}

// BigLength returns the number of digits in x.
func BigLength(x *big.Int) int {
	if x.Sign() == 0 {
		return 1
	}

	// For b bits, 2^(b-1) <= |x| < 2^b. Bound the base-10 logs of
	// those endpoints using consecutive multiples of 2^-64.
	const k uint64 = 0x4d104d427de7fbcc // floor(log10(2) * 2^64)
	b := uint64(x.BitLen())
	lo, _ := bits.Mul64(b-1, k)
	hi, _ := bits.Mul64(b, k+1)
	// The bounds differ by (b+k)/2^64 < 1 before truncation, since
	// b fits in an int. At most one power of ten can separate them.
	if lo == hi || x.CmpAbs(BigPow10(hi)) < 0 {
		return int(lo + 1)
	}
	return int(hi + 1)
}
