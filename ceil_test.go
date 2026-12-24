package decimal

import "testing"

func TestCeilContext(t *testing.T) {
	for _, tc := range []struct {
		x, want string
		flags   Condition
	}{
		// Rounding to three digits could move the result below x.
		{"12345.6", "12346", Inexact | Rounded},
		{"-12345.6", "-12345", Inexact | Rounded},
		{"99999.1", "100000", Inexact | Rounded},
		{"123456789012345678901.0", "123456789012345678901", Rounded},
		{"12345", "12345", 0},
		{"-0.5", "0", Inexact | Rounded},
		{"1E+9", "1E+9", 0},
		{"-Infinity", "-Infinity", 0},
		{"NaN7", "NaN7", 0},
		{"-NaN7", "-NaN7", 0},
		{"sNaN7", "NaN7", InvalidOperation},
	} {
		for _, mode := range []RoundingMode{ToNearestEven, ToZero, ToPositiveInf} {
			for _, inPlace := range []bool{false, true} {
				c := Context{Precision: 3, RoundingMode: mode}
				x, _ := new(Big).SetString(tc.x)
				z := new(Big)
				if inPlace {
					z = x
				}
				if c.Ceil(z, x); z.String() != tc.want || z.Context.Conditions != tc.flags {
					t.Errorf("Ceil(%s), %s, in place %t = %s (%v), want %s (%v)", tc.x, mode, inPlace, z, z.Context.Conditions, tc.want, tc.flags)
				}
			}
		}
	}
	if z := (Context{}).Ceil(new(Big), nil); !z.IsNaN(+1) || z.Context.Conditions != InvalidOperation {
		t.Errorf("Ceil(nil) = %s (%v)", z, z.Context.Conditions)
	}
}

// The receiver's own context must not affect a Context method.
func TestSubInfinityContext(t *testing.T) {
	z := WithContext(Context{Precision: -1})
	c := Context{Precision: 5}
	if c.Sub(z, New(1, 0), new(Big).SetInf(false)); !z.IsInf(-1) || z.Context.Conditions != 0 {
		t.Errorf("1 - Infinity = %s (%v), want -Infinity", z, z.Context.Conditions)
	}
}
