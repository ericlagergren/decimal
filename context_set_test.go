package decimal

import (
	"fmt"
	"math"
	"math/big"
	"testing"
)

func TestContextSetters(t *testing.T) {
	c := Context{Precision: 3, RoundingMode: ToPositiveInf}
	dst := Context{Precision: 9, RoundingMode: ToZero, Conditions: Clamped}
	for _, tc := range []struct {
		name string
		set  func(Context, *Big) *Big
	}{
		{"Set", func(c Context, z *Big) *Big { return c.Set(z, z.SetUint64(1125)) }},
		{"SetUint64", func(c Context, z *Big) *Big { return c.SetUint64(z, 1125) }},
		{"SetMantScale", func(c Context, z *Big) *Big { return c.SetMantScale(z, 11250, 1) }},
		{"SetBigMantScale", func(c Context, z *Big) *Big { return c.SetBigMantScale(z, big.NewInt(11250), 1) }},
		{"SetRat", func(c Context, z *Big) *Big { return c.SetRat(z, big.NewRat(1125, 1)) }},
		{"SetFloat", func(c Context, z *Big) *Big { return c.SetFloat(z, big.NewFloat(1125)) }},
		{"SetFloat64", func(c Context, z *Big) *Big { return c.SetFloat64(z, 1125) }},
		{"SetString", func(c Context, z *Big) *Big {
			v, ok := c.SetString(z, "1125")
			if !ok {
				t.Error("SetString failed")
			}
			return v
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			z := WithContext(dst)
			want := dst
			want.Conditions |= Inexact | Rounded
			if got := tc.set(c, z); got != z || z.String() != "1.13E+3" || z.Context != want {
				t.Fatalf("got %s (%+v), want 1.13E+3 (%+v)", z, z.Context, want)
			}
			z.Context = dst
			z.Context.OperatingMode = Go
			want = z.Context
			want.Conditions |= InvalidContext
			if got := tc.set(Context{Precision: -1}, z); got != z || !z.IsNaN(1) || z.Context != want {
				t.Fatalf("invalid context: %s (%+v)", z, z.Context)
			}
		})
	}
}

func TestContextSetBoundaries(t *testing.T) {
	c := Context{Precision: 3, MaxScale: 3, MinScale: -2}
	z := WithPrecision(1)
	c.SetFloat64(z, math.Copysign(0, -1))
	if !z.Signbit() || z.Sign() != 0 {
		t.Fatalf("lost negative zero: %s", z)
	}
	c.SetFloat64(z, 0.1)
	if z.String() != "0.100" || z.Context.Conditions != Inexact|Rounded {
		t.Fatalf("0.1: %s (%v)", z, z.Context.Conditions)
	}
	z.Context.Conditions = 0
	c.SetMantScale(z, -5, 5)
	if z.String() != "-0.0000" || z.Context.Conditions != Subnormal|Underflow|Inexact|Rounded|Clamped {
		t.Fatalf("tiny: %s (%v)", z, z.Context.Conditions)
	}
	z.Context.Conditions = 0
	c.SetUint64(z, ^uint64(0))
	if !z.IsInf(1) || z.Context.Conditions != Overflow|Inexact|Rounded {
		t.Fatalf("overflow: %s (%v)", z, z.Context.Conditions)
	}
	z.Context = Context{OperatingMode: Go}
	c.SetFloat64(z, math.NaN())
	if !z.IsNaN(1) || z.Context.OperatingMode != Go {
		t.Fatal("NaN conversion changed the destination mode")
	}
	z.Context = Context{}
	c.OperatingMode = Go
	c.SetMantScale(z, 1125, 0)
	if z.String() != "1125" || z.Context.Conditions != 0 {
		t.Fatalf("lossless conversion: %s", z)
	}
	defer func() {
		if _, ok := recover().(ErrNaN); !ok {
			t.Error("expected ErrNaN from explicit Go mode")
		}
	}()
	c.SetFloat64(z, math.NaN())
}

func ExampleContext_SetMantScale() {
	c := Context{Precision: 3, RoundingMode: ToPositiveInf}
	z := WithPrecision(8)
	z.SetMantScale(12345, 4)
	fmt.Println(z)

	c.SetMantScale(z, 12345, 4)
	fmt.Println(z, z.Context.Precision)
	fmt.Println(z.Context.Conditions&Inexact != 0)
	// Output:
	// 1.2345
	// 1.24 8
	// true
}

func TestContextSetExtremeScale(t *testing.T) {
	const (
		over  = Overflow | Inexact | Rounded
		under = Underflow | Subnormal | Inexact | Rounded | Clamped
	)
	c := Context{Precision: 3}
	const maxInt = int(^uint(0) >> 1)
	for _, scale := range []int{maxInt, maxInt - 5, -maxInt, -maxInt - 1, 2 * (MaxScale - 1), -2 * (MaxScale - 1)} {
		want, flags := "Infinity", Condition(over)
		if scale > 0 {
			want, flags = "zero", under
		}
		for _, z := range []*Big{c.SetMantScale(new(Big), 12345, scale), c.SetBigMantScale(new(Big), big.NewInt(12345), scale)} {
			got := z.String()
			if z.Sign() == 0 {
				got = "zero"
			}
			if got != want || z.Context.Conditions != flags {
				t.Errorf("scale %d: %s (%v), want %s (%v)", scale, z, z.Context.Conditions, want, flags)
			}
		}
	}
}
