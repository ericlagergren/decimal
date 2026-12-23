package decimal

import (
	"fmt"
	"testing"
)

func TestBinarySplitDynamicScale(t *testing.T) {
	// sum a/2^(n+1) = a. Scaling every term by a power of ten must
	// not change the number of significant digits obtained.
	for _, p := range []int{0, 7, 16, 34, 80} {
		for _, scale := range []int{-40, 0, 40, 200} {
			t.Run(fmt.Sprintf("p%d/scale%d", p, scale), func(t *testing.T) {
				a, one, two := New(1, scale), New(1, 0), New(2, 0)
				unit := func(uint64) *Big { return one }
				z := BinarySplitDynamic(Context{Precision: p}, func(n uint64) *Big {
					if n > 10000 {
						t.Fatal("no convergence")
					}
					return a
				}, unit, unit, func(uint64) *Big { return two })
				if !z.IsFinite() || z.Cmp(a) != 0 {
					t.Errorf("got %s, want %s", z, a)
				}
			})
		}
	}
}

func TestBinarySplitHighIndices(t *testing.T) {
	const stop = ^uint64(0)
	const start = stop - 7
	one := New(1, 0)
	unit := func(n uint64) *Big {
		if n < start || n >= stop {
			t.Fatalf("index %d outside interval", n)
		}
		return one
	}
	got := BinarySplit(new(Big), Context64, start, stop, unit, unit, unit, unit)
	if got.Cmp(New(7, 0)) != 0 {
		t.Fatalf("got %s, want 7", got)
	}
}
