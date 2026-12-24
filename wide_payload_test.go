package decimal

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

func TestWideNaNLiterals(t *testing.T) {
	const max = "18446744073709551615"
	const beyond = "18446744073709551616"
	const wide = "123456789012345678901234567890123"
	for _, tc := range []struct {
		digits  string
		payload Payload
	}{
		{"18446744073709551614", math.MaxUint64 - 1},
		{max, math.MaxUint64},
		{beyond, 0},
		{wide, 0},
		{strings.Repeat("9", 500), 0},
	} {
		var z Big
		literal := "-sNaN" + tc.digits
		if _, ok := z.SetString("-sNaN000" + tc.digits); !ok || z.String() != literal || z.PayloadDigits() != tc.digits || z.Payload() != tc.payload || z.Context.Conditions != 0 {
			t.Fatalf("got %s, payload %d (%v), want %s, payload %d", &z, z.Payload(), z.Context.Conditions, literal, tc.payload)
		}
		out, err := z.MarshalText()
		if err != nil || string(out) != literal {
			t.Fatalf("MarshalText = %s, %v", out, err)
		}
		var v Big
		if _, err := fmt.Sscan(literal, &v); err != nil || v.CmpTotal(&z) != 0 {
			t.Fatalf("scan = %s, %v", &v, err)
		}
		v.Context.OperatingMode = Go
		if v.String() != "NaN" || v.PayloadDigits() != tc.digits {
			t.Fatal("Go-mode formatting lost the payload")
		}
		z.SetUint64(math.MaxUint64)
		if z.Payload() != 0 || z.PayloadDigits() != "" {
			t.Fatal("finite number retained payload")
		}
		z.SetNaN(false)
		if z.String() != "NaN" || z.PayloadDigits() != "" {
			t.Fatal("SetNaN retained payload")
		}
	}
	for _, tc := range []struct {
		c      Context
		digits string
		valid  bool
	}{
		{Context64, beyond, false},
		{Context{Precision: 19}, beyond, false},
		{Context{Precision: 20}, beyond, true},
		{Context{Precision: 20, Clamp: true}, beyond, false},
		{Context{Precision: 34, Clamp: true}, wide, true},
		{Context{Precision: 34, Clamp: true}, wide + "4", false},
		{ContextUnlimited, wide + "4", true},
	} {
		z := WithContext(Context{Precision: 1, Conditions: Rounded})
		got, ok := tc.c.SetString(z, "NaN"+tc.digits)
		want, flags := "NaN"+tc.digits, Rounded
		if !tc.valid {
			want, flags = "NaN", Rounded|ConversionSyntax
		}
		if !ok || got != z || z.String() != want || z.Context.Conditions != flags {
			t.Errorf("precision %d clamp %t: %s (%v), want %s (%v)", tc.c.Precision, tc.c.Clamp, z, z.Context.Conditions, want, flags)
		}
	}
}

func TestWideNaNPropagation(t *testing.T) {
	const digits = "123456789012345678901234567890123"
	for _, tc := range []struct {
		c        Context
		in, want string
	}{
		{ContextUnlimited, digits, digits},
		{Context{Precision: 34, Clamp: true}, digits, digits},
		{Context{Precision: 24}, digits, "12345678901234567890123"},
		{Context{Precision: 20}, "918446744073709551615", "18446744073709551615"},
		{Context{Precision: 20}, "918446744073709551616", "18446744073709551616"},
		{Context{Precision: 4, Clamp: true}, digits, "123"},
		{Context{Precision: 1, Clamp: true}, digits, ""},
		{Context{Precision: 4}, digits + "0000", ""},
	} {
		for dst := 0; dst < 3; dst++ {
			x, _ := new(Big).SetString("NaN999999999999999999999999999999999")
			y, _ := new(Big).SetString("-sNaN" + tc.in)
			z := []*Big{new(Big), x, y}[dst]
			z.Context = Context{Precision: 2, Conditions: Clamped}
			tc.c.Add(z, x, y)
			want := "-NaN" + tc.want
			if z.String() != want || z.Context.Conditions != Clamped|InvalidOperation || z.Context.Precision != 2 {
				t.Errorf("precision %d, destination %d: %s (%v), want %s", tc.c.Precision, dst, z, z.Context.Conditions, want)
			}
		}
	}
}

func TestWideNaNCopyAndOrder(t *testing.T) {
	ordered := []string{
		"-NaN18446744073709551617",
		"-NaN18446744073709551616",
		"-NaN18446744073709551615",
		"-sNaN18446744073709551616",
		"sNaN18446744073709551616",
		"NaN18446744073709551614",
		"NaN18446744073709551615",
		"NaN18446744073709551616",
		"NaN18446744073709551617",
	}
	for i, s := range ordered {
		x, _ := new(Big).SetString(s)
		v := new(Big).Copy(x)
		if v.CmpTotal(x) != 0 || v.String() != s {
			t.Errorf("copy %s = %s", s, v)
		}
		v.CopyNeg(v)
		if v.CmpTotalAbs(x) != 0 || v.Signbit() == x.Signbit() {
			t.Errorf("negating %s = %s", s, v)
		}
		for _, t2 := range ordered[i+1:] {
			y, _ := new(Big).SetString(t2)
			if x.CmpTotal(y) >= 0 || y.CmpTotal(x) <= 0 {
				t.Errorf("want %s before %s", x, y)
			}
		}
		// Mutating a copy must leave the source's storage intact.
		v.SetString("NaN999999999999999999999999999999999")
		if x.String() != s {
			t.Errorf("source changed to %s", x)
		}
	}
}
