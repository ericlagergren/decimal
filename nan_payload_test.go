package decimal

import (
	"testing"
)

func TestNaNPropagation(t *testing.T) {
	for _, tc := range []struct {
		x, y, want string
		flags      Condition
	}{
		{"NaN42", "1", "NaN42", 0}, {"1", "-NaN7", "-NaN7", 0}, {"NaN4", "-sNaN2", "-NaN2", InvalidOperation},
		{"-sNaN11", "sNaN12", "-NaN11", InvalidOperation}, {"NaN", "NaN99", "NaN", 0},
	} {
		x, _ := new(Big).SetString(tc.x)
		y, _ := new(Big).SetString(tc.y)
		y.Add(x, y)
		if y.String() != tc.want || y.Context.Conditions != tc.flags {
			t.Errorf("%s + %s = %s (%s), want %s (%s)", tc.x, tc.y, y, y.Context.Conditions, tc.want, tc.flags)
		}
	}
}

func TestNaNPayloadPrecision(t *testing.T) {
	for _, tc := range []struct {
		prec       int
		x, y, want string
		flags      Condition
	}{
		{5, "11", "-sNaN123456789", "-NaN56789", InvalidOperation},
		{3, "-NaN1234", "sNaN54321", "NaN321", InvalidOperation},
		{3, "-NaN1234", "NaN9999", "-NaN234", 0},
		{3, "sNaN1000", "-sNaN789", "NaN", InvalidOperation},
		{1, "NaN92", "1", "NaN2", 0},
		{19, "NaN18446744073709551615", "0", "NaN8446744073709551615", 0},
		{20, "NaN18446744073709551615", "0", "NaN18446744073709551615", 0},
		{UnlimitedPrecision, "1", "-NaN12345", "-NaN12345", 0},
	} {
		c := Context{Precision: tc.prec}
		for alias := 0; alias < 3; alias++ {
			x, _ := new(Big).SetString(tc.x)
			y, _ := new(Big).SetString(tc.y)
			z := []*Big{new(Big), x, y}[alias]
			z.Context.Precision = 2
			z.Context.Conditions = Clamped
			c.Add(z, x, y)
			if z.String() != tc.want || z.Context.Conditions != Clamped|tc.flags || z.Context.Precision != 2 {
				t.Errorf("precision %d, alias %d: %s + %s = %s (%v), want %s (%v)", tc.prec, alias, tc.x, tc.y, z, z.Context.Conditions, tc.want, Clamped|tc.flags)
			}
		}
	}
}

func TestNaNPayloadOperations(t *testing.T) {
	c := Context{Precision: 3}
	x, _ := new(Big).SetString("-sNaN12345")
	for name, op := range map[string]func(*Big){
		"CheckNaNs":  func(z *Big) { z.Context = c; z.CheckNaNs(x, nil) },
		"Reduce":     func(z *Big) { c.Reduce(z.Copy(x)) },
		"Quantize":   func(z *Big) { c.Quantize(z.Copy(x), 0) },
		"RoundToInt": func(z *Big) { c.RoundToInt(z.Copy(x)) },
		"FMA":        func(z *Big) { c.FMA(z, New(2, 0), New(3, 0), z.Copy(x)) },
	} {
		z := new(Big)
		op(z)
		if z.String() != "-NaN345" || z.Context.Conditions != InvalidOperation {
			t.Errorf("%s: got %s (%v)", name, z, z.Context.Conditions)
		}
	}
	if z := WithContext(c).Copy(x); z.String() != "-sNaN12345" || z.Context.Conditions != 0 {
		t.Errorf("copy = %s (%v)", z, z.Context.Conditions)
	}
}
