package arith

import (
	"math"
	"math/big"
	"math/bits"

	"github.com/ericlagergren/decimal/v4/internal/c"
)

// Sqrt64 returns the integer square root of x.
func Sqrt64(x uint64) uint64 {
	s := uint64(math.Sqrt(float64(x)))
	// Rounding x and its root leaves s off by at most one.
	if s > math.MaxUint32 || s*s > x {
		return s - 1
	}
	if s < math.MaxUint32 && (s+1)*(s+1) <= x {
		return s + 1
	}
	return s
}

// Sqrt128 returns the integer square root s of n = hi<<64 + lo and the
// remainder r = n - s*s, which is at most 2*s. It requires hi < 1<<62.
func Sqrt128(hi, lo uint64) (s, r uint64) {
	if hi == 0 {
		s = Sqrt64(lo)
		return s, lo - s*s
	}
	// One Newton step extends the 52 good bits of the estimate past 64.
	s = uint64(math.Sqrt(float64(hi)*(1<<64) + float64(lo)))
	q, _ := bits.Div64(hi, lo, s) // hi < s since hi*hi < n
	s = (s + q) / 2
	for {
		h, l := bits.Mul64(s, s)
		l, borrow := bits.Sub64(lo, l, 0)
		h, borrow = bits.Sub64(hi, h, borrow)
		switch {
		case borrow != 0:
			s--
		case h != 0 || l > 2*s:
			s++
		default:
			return s, l
		}
	}
}

// SqrtRem sets s to the integer square root of the positive n and r to the
// remainder n - s*s. The arguments must be distinct.
//
// See P. Zimmermann, "Karatsuba Square Root", INRIA RR-3805, 1999. The root
// of the upper half takes a single division to extend. The Newton iteration
// of big.Int.Sqrt instead divides by a root of full length in each step.
func SqrtRem(s, r, n *big.Int) {
	var tmp [3]big.Int
	sqrtRem(s, r, n, &tmp)
}

// sqrtRem implements SqrtRem. No value in tmp is live across the recursion.
func sqrtRem(s, r, n *big.Int, tmp *[3]big.Int) {
	nbits := n.BitLen()
	if nbits <= 126 {
		var hi uint64
		if nbits > 64 {
			hi = s.Rsh(n, 64).Uint64()
		}
		root, rem := Sqrt128(hi, n.Uint64())
		s.SetUint64(root)
		r.SetUint64(rem)
		return
	}

	// Write n = h<<2l + a1<<l + a0. The root of h has more than l bits,
	// so the estimate below is at most one too large.
	l := uint((nbits - 1) / 4)
	var h big.Int
	sqrtRem(s, r, h.Rsh(n, 2*l), tmp)
	q, u, t := &tmp[0], &tmp[1], &tmp[2]

	// q, u = divmod(r<<l + a1, 2*s)
	h.Rsh(n, l)
	r.Lsh(r, l)
	r.Add(r, h.Sub(&h, t.Lsh(t.Rsh(&h, l), l)))
	q.QuoRem(r, t.Lsh(s, 1), u)
	s.Lsh(s, l)
	s.Add(s, q)
	// r = u<<l + a0 - q*q
	r.Lsh(u, l)
	r.Add(r, h.Sub(n, t.Lsh(t.Rsh(n, l), l)))
	r.Sub(r, t.Mul(q, q))
	if r.Sign() < 0 {
		// r += 2*s - 1
		r.Add(r, t.Lsh(s, 1))
		r.Sub(r, c.OneInt)
		s.Sub(s, c.OneInt)
	}
}

// NotSquare reports whether residues prove that the non-negative x is not a
// perfect square. It recognizes about 99% of all other integers.
func NotSquare(x *big.Int) bool {
	// The bits of each mask are the squares modulo 64, 63, 65 and 11.
	if uint64(0x0202021202030213)>>(x.Uint64()&63)&1 == 0 {
		return true
	}
	var r uint
	for w, i := x.Bits(), len(x.Bits())-1; i >= 0; i-- {
		r = bits.Rem(r, uint(w[i]), 63*65*11)
	}
	return uint64(0x0402483012450293)>>(r%63)&1 == 0 ||
		r%65 != 64 && uint64(0x218a019866014613)>>(r%65)&1 == 0 ||
		0x23b>>(r%11)&1 == 0
}
