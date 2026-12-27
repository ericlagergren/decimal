package decimal

import (
	"sync"
	"testing"
)

func TestSplitConst(t *testing.T) {
	for _, tc := range []struct {
		name  string
		s     *splitConst
		short *Big
	}{
		{"pi", &splitPi, _Pi.get()},
		{"e", &splitE, _E.get()},
		{"ln10", &splitLn10, _Ln10.get()},
		{"sqrt3", &splitSqrt3, _Sqrt3.get()},
	} {
		long := tc.s.compute(2000)
		var diff Big
		check := func(digits int, x, want *Big) {
			ContextUnlimited.Sub(&diff, x, want)
			if !diff.isZero() && diff.adjusted() >= -digits {
				t.Errorf("%s: %d digits: off by %s", tc.name, digits, &diff)
			}
		}
		check(constPrec-1, long, tc.short)
		for digits := 1; digits < 1900; digits += 1 + digits/16 {
			check(digits, tc.s.compute(digits), long)
		}
	}
}

// The cache must stay correct when callers with different precisions race.
func TestSplitConstRace(t *testing.T) {
	s := splitConst{ratio: ln10Ratio}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for d := 301 + i; d < 900; d += 50 {
				var diff Big
				ContextUnlimited.Sub(&diff, s.get(d), _Ln10.get())
				if diff.adjusted() >= -constPrec+1 {
					t.Errorf("%d digits: off by %s", d, &diff)
				}
			}
		}(i)
	}
	wg.Wait()
}
