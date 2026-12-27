package decimal

import (
	"math/big"
	"strconv"
	"testing"
)

func TestTerminatingQuotientScale(t *testing.T) {
	c := Context{Precision: 256}
	for _, tc := range []struct {
		a, b  string
		scale int
	}{
		{"1", "8", 3},
		{"-3", "24", 3},
		{"1.20", "0.030", -1},
		{"2.400", "-2.0", 2},
		{"50", "125", 1},
		{"24", "150", 2},
		{"1", "9223372036854775808", 63},
		{"1", "7450580596923828125", 27},
		{"18446744073709551614", "18446744073709551614", 0},
	} {
		a, _ := new(big.Rat).SetString(tc.a)
		b, _ := new(big.Rat).SetString(tc.b)
		want := new(big.Rat).Quo(a, b)
		for i := 0; i < 3; i++ {
			x, _ := new(Big).SetString(tc.a)
			y, _ := new(Big).SetString(tc.b)
			z := []*Big{new(Big), x, y}[i]
			z.Context.Conditions = Clamped
			c.Quo(z, x, y)
			if !z.IsFinite() || z.Rat(nil).Cmp(want) != 0 || z.Scale() != tc.scale || z.Context.Conditions != Clamped {
				t.Fatalf("%s/%s dest %d: got %s (%v), want %s at scale %d", tc.a, tc.b, i, z, z.Context.Conditions, want, tc.scale)
			}
		}
	}
}

func TestTerminatingQuotientBounds(t *testing.T) {
	c := Context{Precision: 128, MinScale: -4, MaxScale: 4}
	for _, tc := range []struct {
		x, y, want string
		flags      Condition
	}{
		{"1e-6", "8", "1.25E-7", Subnormal},
		{"1e6", "8", "Infinity", Overflow | Inexact | Rounded},
		{"1e-130", "8", "1E-131", Subnormal | Underflow | Inexact | Rounded},
	} {
		x, _ := new(Big).SetString(tc.x)
		y, _ := new(Big).SetString(tc.y)
		z := c.Quo(new(Big), x, y)
		if z.String() != tc.want || z.Context.Conditions != tc.flags {
			t.Errorf("%s/%s: got %s (%v), want %s (%v)", tc.x, tc.y, z, z.Context.Conditions, tc.want, tc.flags)
		}
	}
	// A recurring quotient must still be rounded at full precision.
	c = Context{Precision: 128}
	z := c.Quo(new(Big), New(1, 0), New(6, 0))
	want := roundRat(big.NewRat(1, 6), 128, ToNearestEven)
	if z.Precision() != 128 || z.Rat(nil).Cmp(want) != 0 || z.Context.Conditions != Inexact|Rounded {
		t.Errorf("unexpected recurring quotient %s (%v)", z, z.Context.Conditions)
	}
}

func TestTerminatingQuotientDecimal128(t *testing.T) {
	for _, tc := range []struct {
		x, y, want string
		flags      Condition
	}{
		{"3", "24", "0.125", 0},
		{"-1.20", "0.030", "-4E+1", 0},
		{"1E-6175", "8", "1E-6176", Subnormal | Underflow | Rounded | Inexact},
		{"1E-6173", "8", "1.25E-6174", Subnormal},
		{"1", "9223372036854775808", "1.084202172485504434007452800869942E-19", Rounded | Inexact},
	} {
		for i := 0; i < 3; i++ {
			x, _ := new(Big).SetString(tc.x)
			y, _ := new(Big).SetString(tc.y)
			z := []*Big{x, y, new(Big)}[i]
			z.Context.Conditions = Clamped
			Context128.Quo(z, x, y)
			if z.String() != tc.want || z.Context.Conditions != tc.flags|Clamped {
				t.Fatalf("%s/%s dest %d: got %v (%v), want %s (%v)", tc.x, tc.y, i, z, z.Context.Conditions, tc.want, tc.flags|Clamped)
			}
		}
	}
}

func BenchmarkTerminatingQuotient(b *testing.B) {
	for _, tc := range []struct {
		name string
		a, d int64
	}{
		{"integer", 42, 7}, {"fraction", 3, 24}, {"recurring", 1, 6},
	} {
		for _, p := range []int{16, 34, 128, 1024, 4096} {
			b.Run(tc.name+"/"+strconv.Itoa(p), func(b *testing.B) {
				x, y := New(tc.a, 0), New(tc.d, 0)
				c := Context{Precision: p}
				var z Big
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					c.Quo(&z, x, y)
				}
			})
		}
	}
}
