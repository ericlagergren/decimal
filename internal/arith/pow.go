package arith

import (
	"math/big"
	"sync"
	"sync/atomic"

	"github.com/ericlagergren/decimal/v4/internal/c"
)

const (
	// PowTabLen is the largest cached power for integers.
	PowTabLen = 20

	// BigPowTabLen is the length of the dense table of *big.Int powers.
	// Its size is quadratic in this length, about 3.5 MB when full.
	BigPowTabLen = 4096

	// Powers in [BigPowTabLen, bigPowCacheMax) are cached one at a time
	// in a small direct-mapped table. Arithmetic at a given precision
	// tends to repeat a few exponents. A full cache holds under 3 MB.
	bigPowCacheMax = 1e5
	bigPowCacheLen = 64
)

// bigPower is an immutable cache entry for 10**n.
type bigPower struct {
	n uint64
	x *big.Int
}

var (
	pow10tab = [PowTabLen]uint64{
		0:  1,
		1:  10,
		2:  100,
		3:  1000,
		4:  10000,
		5:  100000,
		6:  1000000,
		7:  10000000,
		8:  100000000,
		9:  1000000000,
		10: 10000000000,
		11: 100000000000,
		12: 1000000000000,
		13: 10000000000000,
		14: 100000000000000,
		15: 1000000000000000,
		16: 10000000000000000,
		17: 100000000000000000,
		18: 1000000000000000000,
		19: 10000000000000000000,
	}
	bigMu       sync.Mutex // protects writes to bigPow10Tab
	bigPow10Tab atomic.Value

	// bigPowCache[n%bigPowCacheLen] holds the *bigPower last computed
	// for that slot. A race between writers only repeats some work.
	bigPowCache [bigPowCacheLen]atomic.Value
)

func loadBigTable() []*big.Int {
	return *(bigPow10Tab.Load().(*[]*big.Int))
}

func storeBigTable(x *[]*big.Int) {
	bigPow10Tab.Store(x)
}

// PowOfTenBig reports whether x is a power of ten. The caller supplies
// the decimal digit count of the positive coefficient x.
func PowOfTenBig(x *big.Int, digits int) bool {
	// The only candidate is 10^n. It has exactly n factors of two.
	n := uint(digits - 1)
	if x.TrailingZeroBits() != n {
		return false
	}
	// Reuse a cached power when available. A single comparison should
	// not populate the table with every smaller power.
	if tab := loadBigTable(); n < uint(len(tab)) {
		return x.Cmp(tab[n]) == 0
	}
	var power big.Int
	power.Exp(c.TenInt, new(big.Int).SetUint64(uint64(n)), nil)
	return x.Cmp(&power) == 0
}

// PowOfTen reports whether x is a power of 10.
func PowOfTen(x uint64) bool {
	if x&1 != 0 {
		return x == 1
	}
	switch x {
	case 10,
		100,
		1000,
		10000,
		100000,
		1000000,
		10000000,
		100000000,
		1000000000,
		10000000000,
		100000000000,
		1000000000000,
		10000000000000,
		100000000000000,
		1000000000000000,
		10000000000000000,
		100000000000000000,
		1000000000000000000,
		10000000000000000000:
		return true
	default:
		return false
	}
}

// DivisibleByPowerOfTen reports whether 10^scale divides the positive x.
func DivisibleByPowerOfTen(x *big.Int, scale uint64) bool {
	// Divisibility by 10^scale requires at least scale factors of two.
	if uint64(x.TrailingZeroBits()) < scale {
		return false
	}
	var r big.Int
	if tab := loadBigTable(); scale < uint64(len(tab)) {
		return r.Rem(x, tab[scale]).Sign() == 0
	}

	// Only the factors of five remain to check. Compute one divisor
	// without extending the shared table of powers of ten.
	var divisor big.Int
	divisor.Exp(c.FiveInt, new(big.Int).SetUint64(scale), nil)
	return r.Rem(x, &divisor).Sign() == 0
}

// BigPow10 computes 10**n.
//
// The returned *big.Int must not be modified.
func BigPow10(n uint64) *big.Int {
	tab := loadBigTable()

	tabLen := uint64(len(tab))
	if n < tabLen {
		return tab[n]
	}

	if n < BigPowTabLen {
		return growBigTen(n)
	}
	if n >= bigPowCacheMax {
		return bigPow10(n)
	}
	slot := &bigPowCache[n%bigPowCacheLen]
	if p, ok := slot.Load().(*bigPower); ok && p.n == n {
		return p.x
	}
	x := bigPow10(n)
	slot.Store(&bigPower{n: n, x: x})
	return x
}

// bigPow10 computes 10**n without consulting either cache.
func bigPow10(n uint64) *big.Int {
	p := new(big.Int).SetUint64(n)
	return p.Exp(c.TenInt, p, nil)
}

func growBigTen(n uint64) *big.Int {
	// We need to expand our table to contain the value for
	// 10**n.
	bigMu.Lock()

	tab := loadBigTable()

	// Look again in case the table was rebuilt before we grabbed
	// the lock.
	tableLen := uint64(len(tab))
	if n < tableLen {
		bigMu.Unlock()
		return tab[n]
	}

	// n < BigPowTabLen

	newLen := tableLen * 2
	for newLen <= n {
		newLen *= 2
	}
	if newLen > BigPowTabLen {
		newLen = BigPowTabLen
	}
	for i := tableLen; i < newLen; i++ {
		tab = append(tab, new(big.Int).Mul(tab[i-1], c.TenInt))
	}

	storeBigTable(&tab)
	bigMu.Unlock()
	return tab[n]
}

func Safe(e uint64) bool {
	return e < PowTabLen
}

// Pow10 returns 10**e and a boolean indicating whether the
// result fits into a uint64.
func Pow10(e uint64) (uint64, bool) {
	if e < PowTabLen {
		return pow10tab[e], true
	}
	return 0, false
}

// Pow10Int returns 10**e and a boolean indicating whether the
// result fits into an int64.
func Pow10Int(e uint64) (int64, bool) {
	if e < PowTabLen-1 {
		return int64(pow10tab[e]), true
	}
	return 0, false
}

func init() {
	// Can we move this into a var decl without copylock freaking out?
	storeBigTable(&[]*big.Int{
		0:  new(big.Int).SetUint64(1),
		1:  c.TenInt,
		2:  new(big.Int).SetUint64(100),
		3:  new(big.Int).SetUint64(1000),
		4:  new(big.Int).SetUint64(10000),
		5:  new(big.Int).SetUint64(100000),
		6:  new(big.Int).SetUint64(1000000),
		7:  new(big.Int).SetUint64(10000000),
		8:  new(big.Int).SetUint64(100000000),
		9:  new(big.Int).SetUint64(1000000000),
		10: new(big.Int).SetUint64(10000000000),
		11: new(big.Int).SetUint64(100000000000),
		12: new(big.Int).SetUint64(1000000000000),
		13: new(big.Int).SetUint64(10000000000000),
		14: new(big.Int).SetUint64(100000000000000),
		15: new(big.Int).SetUint64(1000000000000000),
		16: new(big.Int).SetUint64(10000000000000000),
		17: new(big.Int).SetUint64(100000000000000000),
		18: new(big.Int).SetUint64(1000000000000000000),
		19: new(big.Int).SetUint64(10000000000000000000),
	})
}
