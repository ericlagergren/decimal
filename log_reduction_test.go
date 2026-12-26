package decimal_test

import (
	"strings"
	"testing"

	d "github.com/ericlagergren/decimal/v4"
)

func TestLogBelowOneAtCrossover(t *testing.T) {
	// For u = 10^-1000 the first omitted term of -log(1-u)
	// is u^2/2 and the whole remainder is less than u^2.
	for _, p := range []int{749, 750, 751} {
		c := d.Context{Precision: p}
		for _, alias := range []bool{false, true} {
			x, ok := new(d.Big).SetString("0." + strings.Repeat("9", 1000))
			if !ok {
				t.Fatal("parse")
			}
			z := new(d.Big)
			if alias {
				z = x
			}
			c.Log(z, x)
			if !z.IsFinite() || z.Cmp(d.New(-1, 1000)) != 0 || z.Context.Conditions != d.Inexact|d.Rounded {
				t.Errorf("precision %d, alias %t, Log got %.18E (%s), want -1E-1000 (inexact, rounded)", p, alias, z, z.Context.Conditions)
			}
		}
	}
}

func TestLogResultBounds(t *testing.T) {
	c := d.Context{Precision: 7, MaxScale: 2, MinScale: -1}
	for _, tc := range []struct{ x, want string }{{"1.1e600", "600.0414"}, {"1.1e-600", "-599.9586"}} {
		x, _ := new(d.Big).SetString(tc.x)
		z := c.Log10(new(d.Big), x)
		if z.String() != tc.want || z.Context.Conditions != d.Inexact|d.Rounded {
			t.Errorf("Log10(%s) got %s (%s), want %s (inexact, rounded)", tc.x, z, z.Context.Conditions, tc.want)
		}
	}
	z := c.Log(new(d.Big), d.New(1, 1000))
	if !z.IsInf(-1) || z.Context.Conditions != d.Overflow|d.Inexact|d.Rounded {
		t.Errorf("Log(1E-1000) got %s (%s), want negative infinity with overflow, inexact and rounded", z, z.Context.Conditions)
	}
}

func TestLog10BelowOneAtCrossover(t *testing.T) {
	// For u = 10^-1000, log10(1-u) = -u/ln(10) + O(u^2).
	// Evaluate the reference without subtracting logarithms.
	work := d.Context{Precision: 800}
	want := work.Quo(new(d.Big), d.New(-1, 1000), work.Log(new(d.Big), d.New(10, 0)))
	c := d.Context{Precision: 750}
	c.Round(want)
	x, _ := new(d.Big).SetString("0." + strings.Repeat("9", 1000))
	z := c.Log10(x, x)
	if !z.IsFinite() || z.Cmp(want) != 0 || z.Context.Conditions != d.Inexact|d.Rounded {
		t.Errorf("Log10 just below one = %.18E (%s), want %.18E", z, z.Context.Conditions, want)
	}
}

func BenchmarkLogReduction(b *testing.B) {
	for _, tc := range []struct {
		name, x string
		p       int
	}{
		{"BelowOne", "0.99", 750},
		{"AboveOne", "1.01", 750},
		{"Rescaled", "9.9", 750},
		{"Newton", "2", 749},
	} {
		b.Run(tc.name, func(b *testing.B) {
			c := d.Context{Precision: tc.p}
			x, _ := new(d.Big).SetString(tc.x)
			var z d.Big
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				c.Log(&z, x)
			}
		})
	}
}
