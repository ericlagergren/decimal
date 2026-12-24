package decimal

import (
	"fmt"
	"math/big"
	"math/rand"
	"strings"
	"testing"
)

func TestFormatPrecision(t *testing.T) {
	for _, tc := range []struct {
		format, input, want string
		mode                RoundingMode
	}{
		// A carry must not move the radix.
		{"%.2f", "99.996", "100.00", ToNearestEven},
		{"%.1f", "-9.99", "-10.0", ToNearestEven},
		{"%.0f", "9.9", "10", ToNearestEven},
		{"%.2f", "0.999", "1.00", ToNearestEven},
		{"%.2f", "0.0951", "0.10", ToNearestEven},
		{"%.6f", "0.099999999999999999999999999999998", "0.100000", ToNearestEven},
		{"%.1f", "99999999999999999999999999.99", "100000000000000000000000000.0", ToNearestEven},
		{"%.1f", "999e2", "99900.0", ToNearestEven},

		// Precision counts significant digits for the other verbs.
		{"%.2e", "9.99", "1.0e+1", ToNearestEven},
		{"%.2g", "9.99", "10", ToNearestEven},
		{"%.2g", "0.0999", "0.10", ToNearestEven},
		{"%.2s", "999", "1.0E+3", ToNearestEven},
		{"%.1s", "0.99", "1", ToNearestEven},

		// Every discarded digit takes part in the decision.
		{"%.2f", "0.1251", "0.13", ToNearestEven},
		{"%.2f", "0.1250", "0.12", ToNearestEven},
		{"%.2f", "0.1350", "0.14", ToNearestEven},
		{"%.0f", "2.5000000000000000000000001", "3", ToNearestEven},
		{"%.2f", "-1.24500001", "-1.25", ToNearestTowardZero},
		{"%.2f", "1.245", "1.24", ToNearestTowardZero},
		{"%.3g", "1.24501", "1.25", ToNearestEven},

		// No significant digit is retained.
		{"%.2f", "0.009", "0.01", ToNearestEven},
		{"%.2f", "0.005", "0.00", ToNearestEven},
		{"%.2f", "-0.0050001", "-0.01", ToNearestEven},
		{"%.2f", "0.005", "0.01", ToNearestAway},
		{"%.2f", "0.0009", "0.00", ToNearestAway},
		{"%.0f", "0.9", "1", ToNearestEven},
		{"%.0f", "0.5", "0", ToNearestEven},
		{"%.2f", "1e-999999999", "0.01", AwayFromZero},
		{"%.2f", "-1e-999999999", "-0.01", ToNegativeInf},
		{"%.2f", "-1e-999999999", "-0.00", ToPositiveInf},
		{"%.2f", "0.00000", "0.00", AwayFromZero},
		{"%.2f", "-0E+3", "-0.00", ToNearestEven},
		{"%+.2f", "0.009", "+0.01", ToNearestEven},
	} {
		x, _ := new(Big).SetString(tc.input)
		x.Context.RoundingMode = tc.mode
		if got := fmt.Sprintf(tc.format, x); got != tc.want {
			t.Errorf("%s of %s (%s) = %q, want %q", tc.format, tc.input, tc.mode, got, tc.want)
		}
		if y, _ := new(Big).SetString(tc.input); x.CmpTotal(y) != 0 || x.Context.Conditions != 0 {
			t.Errorf("formatting changed %s to %s (%v)", tc.input, x, x.Context.Conditions)
		}
	}
}

func TestFormatPadding(t *testing.T) {
	for _, tc := range []struct{ format, input, want string }{
		{"%05d", "-12", "-0012"},
		{"%+05d", "12", "+0012"},
		{"% 05d", "12", " 0012"},
		{"%05d", "12", "00012"},
		{"%5d", "-12", "  -12"},
		{"%-5d|", "-12", "-12  |"},
		{"%-05d|", "-12", "-12  |"},
		{"%08.2f", "-99.996", "-0100.00"},
		{"%+07.2f", "0.009", "+000.01"},
		{"%010s", "-Infinity", " -Infinity"},
		{"%05.1f", "NaN", "  NaN"},
	} {
		x, _ := new(Big).SetString(tc.input)
		if got := fmt.Sprintf(tc.format, x); got != tc.want {
			t.Errorf("%s of %s = %q, want %q", tc.format, tc.input, got, tc.want)
		}
	}
}

// TestFormatFixedExact compares %f with integer rounding by math/big.
func TestFormatFixedExact(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	pow := func(n int) *big.Int { return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil) }
	for i := 0; i < 20000; i++ {
		m := new(big.Int).Rand(rng, pow(1+rng.Intn(25)))
		if rng.Intn(3) == 0 { // long runs of nines, and exact ties
			m = pow(1 + rng.Intn(24))
			m.Sub(m, big.NewInt(1))
		} else if rng.Intn(3) == 0 {
			m.Mul(m, pow(rng.Intn(4)+1)).Add(m, pow(rng.Intn(4)+1).Mul(big.NewInt(5), pow(rng.Intn(4))))
		}
		scale, places := rng.Intn(30)-3, rng.Intn(8)
		neg, mode := rng.Intn(2) == 0, RoundingMode(rng.Intn(int(unnecessary)))

		x := new(Big).SetBigMantScale(m, scale).SetSignbit(neg)
		x.Context.RoundingMode = mode

		// q units of 10**-places
		q := new(big.Int).Set(m)
		if shift := places - scale; shift >= 0 {
			q.Mul(q, pow(shift))
		} else {
			d, r := pow(-shift), new(big.Int)
			q.QuoRem(q, d, r)
			if r.Sign() != 0 && mode.needsIncBig(q, r.Lsh(r, 1).Cmp(d), !neg) {
				q.Add(q, big.NewInt(1))
			}
		}
		want := q.String()
		if places > 0 {
			if n := places + 1 - len(want); n > 0 {
				want = strings.Repeat("0", n) + want
			}
			want = want[:len(want)-places] + "." + want[len(want)-places:]
		}
		if neg {
			want = "-" + want
		}
		if got := fmt.Sprintf("%.*f", places, x); got != want {
			t.Fatalf("%%.%df of %s (%s) = %s, want %s", places, x, mode, got, want)
		}
	}
}
