package arith

import (
	"math/big"
	"math/bits"
	"os"
	"sync"
	"testing"
)

func TestBigTen(t *testing.T) {
	// Keep concurrent readers active while the power table grows. Report
	// failures directly so a blocked sender cannot stall the worker pool.
	jobs := make(chan uint64)
	var wg sync.WaitGroup
	for i := 0; i < 15; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for n := range jobs {
				got := BigPow10(n)
				want := new(big.Int).Exp(big.NewInt(10), new(big.Int).SetUint64(n), nil)
				if got.Cmp(want) != 0 {
					t.Errorf("BigPow10(%d) differs from big.Int.Exp", n)
				}
			}
		}()
	}

	// Cover the dense table, part of the direct-mapped cache with several
	// exponents per slot, and the first uncached powers by default.
	limit := uint64(8192)
	if !testing.Short() && os.Getenv("DECIMAL_EXHAUSTIVE") == "1" {
		limit = bigPowCacheMax
	}
	for n := uint64(0); n < limit; n++ {
		jobs <- n
	}
	for n := uint64(bigPowCacheMax - 10); n < bigPowCacheMax+10; n++ {
		jobs <- n
	}
	close(jobs)
	wg.Wait()
}

func TestBigPow10Retention(t *testing.T) {
	// One large exponent must not fill in every smaller power, and
	// repeated requests for it must not repeat the work.
	x := BigPow10(bigPowCacheMax - 1)
	if BigPow10(bigPowCacheMax-1) != x {
		t.Error("a repeated power was not cached")
	}
	for n := uint64(BigPowTabLen); n < bigPowCacheMax; n += 997 {
		BigPow10(n)
	}

	const word = bits.UintSize / 8
	var size int
	tab := loadBigTable()
	if len(tab) > BigPowTabLen {
		t.Errorf("dense table has %d entries, limit is %d", len(tab), BigPowTabLen)
	}
	for _, x := range tab {
		size += len(x.Bits()) * word
	}
	for i := range bigPowCache {
		if p, ok := bigPowCache[i].Load().(*bigPower); ok {
			size += len(p.x.Bits()) * word
		}
	}
	if limit := 8 << 20; size > limit {
		t.Errorf("caches retain %d bytes, limit is %d", size, limit)
	}
}
