package arith

import (
	"math/big"
	"math/bits"
)

// digitChunk is the number of digits that SetDigits converts in quadratic
// time before it joins the results.
const digitChunk = 32 * wordDigits

// wordDigits is the most digits that always fit in a uint64.
const wordDigits = 19

// SetDigits sets z to the integer with the given decimal digits, which can
// begin with zeros, and returns z. It does not check the digits.
//
// The time that big.Int.SetString takes is quadratic in the number of digits.
// SetDigits converts chunks of the input and then joins neighbors, so that
// most of the work is done by big.Int.Mul, which is faster for large values.
func SetDigits(z *big.Int, digits []byte) *big.Int {
	if len(digits) <= 2*digitChunk {
		return setChunk(z, digits)
	}
	joins := []digitJoin{{digits: digitChunk}}
	joins[0].pow.Exp(big.NewInt(10), big.NewInt(digitChunk), nil)
	for n := 2 * digitChunk; n < len(digits); n *= 2 {
		prev := &joins[len(joins)-1].pow
		joins = append(joins, digitJoin{digits: n})
		joins[len(joins)-1].pow.Mul(prev, prev)
	}
	return joinDigits(z, digits, joins)
}

// A digitJoin holds what it takes to put two integers together, the lower of
// which has the given number of digits.
type digitJoin struct {
	digits      int
	pow, hi, lo big.Int // 10**digits and temporaries
}

func joinDigits(z *big.Int, digits []byte, joins []digitJoin) *big.Int {
	n := len(joins) - 1
	for n >= 0 && joins[n].digits >= len(digits) {
		n--
	}
	if n < 0 {
		return setChunk(z, digits)
	}
	j := &joins[n]
	split := len(digits) - j.digits
	joinDigits(&j.hi, digits[:split], joins[:n])
	joinDigits(&j.lo, digits[split:], joins[:n])
	return z.Add(z.Mul(&j.hi, &j.pow), &j.lo)
}

// setChunk is SetDigits for a short input. It allocates only if z does not
// have room for the result.
func setChunk(z *big.Int, digits []byte) *big.Int {
	if bits.UintSize != 64 {
		z.SetString(string(digits), 10)
		return z
	}
	// A digit takes less than 3402/1024 bits.
	w := z.Bits()[:0]
	if n := len(digits)*3402/1024/64 + 1; cap(w) < n {
		w = make([]big.Word, 0, n)
	}
	n := len(digits) % wordDigits
	for {
		// Set w to w * 10**19 + the next part. The first can be short, but
		// w is zero then.
		carry := parseDigits(digits[:n])
		for i, x := range w {
			hi, lo := bits.Mul64(uint64(x), 1e19)
			lo, c := bits.Add64(lo, carry, 0)
			w[i] = big.Word(lo)
			carry = hi + c
		}
		if carry != 0 {
			w = append(w, big.Word(carry))
		}
		if digits = digits[n:]; len(digits) == 0 {
			return z.SetBits(w)
		}
		n = wordDigits
	}
}

// parseDigits returns the value of at most 19 decimal digits.
func parseDigits(b []byte) (x uint64) {
	for ; len(b) >= 8; b = b[8:] {
		// Join neighboring digits, then pairs, then groups of four.
		v := uint64(b[0]) | uint64(b[1])<<8 | uint64(b[2])<<16 | uint64(b[3])<<24 |
			uint64(b[4])<<32 | uint64(b[5])<<40 | uint64(b[6])<<48 | uint64(b[7])<<56
		v &= 0x0f0f0f0f0f0f0f0f
		v = v * (10<<8 + 1) >> 8 & 0x00ff00ff00ff00ff
		v = v * (100<<16 + 1) >> 16 & 0x0000ffff0000ffff
		v = v * (10000<<32 + 1) >> 32
		x = x*1e8 + v
	}
	for _, c := range b {
		x = x*10 + uint64(c-'0')
	}
	return x
}
