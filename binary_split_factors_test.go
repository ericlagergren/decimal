package decimal

import (
	"testing"
)

func TestBinarySplitFactors(t *testing.T) {
	ctx := Context{Precision: 40}
	a := func(n uint64) *Big { return New(int64(n+1), 0) }
	p := func(n uint64) *Big { return New(int64(n%3+1), 0) }
	q := func(n uint64) *Big { return New(2, 0) }
	// Reuse storage between calls, as permitted by SplitFunc.
	var tmp Big
	b := func(n uint64) *Big { return tmp.SetUint64([]uint64{2, 4, 5, 10}[n%4]) }
	for _, start := range []uint64{0, 3} {
		product := New(1, 0)
		sum := new(Big)
		for n := start; n < start+12; n++ {
			ctx.Mul(product, product, p(n))
			ctx.Quo(product, product, q(n))
			term := ctx.Mul(new(Big), a(n), product)
			ctx.Add(sum, sum, ctx.Quo(term, term, b(n)))
			got := BinarySplit(new(Big), ctx, start, n+1, a, p, b, q)
			if got.Cmp(sum) != 0 {
				t.Errorf("range [%d,%d): got %s, want %s", start, n+1, got, sum)
			}
		}
	}
}
