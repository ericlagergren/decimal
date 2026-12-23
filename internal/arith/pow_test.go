package arith

import (
	"math/big"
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

	// The last cached exponent would populate the entire table. Cover
	// several doubling boundaries and the first uncached powers by default.
	limit := uint64(8192)
	if !testing.Short() && os.Getenv("DECIMAL_EXHAUSTIVE") == "1" {
		limit = BigPowTabLen
	}
	for n := uint64(0); n < limit; n++ {
		jobs <- n
	}
	for n := uint64(BigPowTabLen); n < BigPowTabLen+10; n++ {
		jobs <- n
	}
	close(jobs)
	wg.Wait()
}
