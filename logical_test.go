package decimal

import (
	"strings"
	"testing"
)

func TestLogicalDigits(t *testing.T) {
	c := Context{Precision: 4, RoundingMode: AwayFromZero}
	for _, tc := range []struct {
		name string
		op   func(z, x, y *Big) *Big
		want string
	}{
		{"and", c.And, "100"},
		{"or", c.Or, "1110"},
		{"xor", c.Xor, "1010"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for dst := 0; dst < 3; dst++ {
				x, y := New(101100, 0), New(110, 0)
				z := []*Big{new(Big), x, y}[dst]
				z.Context = Context{Precision: 2, Conditions: Clamped}
				before := z.Context
				if tc.op(z, x, y) != z || z.String() != tc.want || z.Context != before {
					t.Errorf("destination %d: got %s (%+v), want %s (%+v)", dst, z, z.Context, tc.want, before)
				}
			}
		})
	}
	// A logical operand must be validated before dropping high digits.
	for _, invalid := range []string{"20001", "-0", "-1", "1.0", "0E+1", "Inf", "-NaN4", "sNaN2"} {
		v, _ := new(Big).SetString(invalid)
		for _, op := range []func(z, x, y *Big) *Big{c.And, c.Or, c.Xor} {
			for _, args := range [][2]*Big{{v, new(Big)}, {new(Big), v}} {
				got := op(new(Big), args[0], args[1])
				if got.String() != "NaN" || got.Context.Conditions != InvalidOperation {
					t.Errorf("%q: got %s (%v)", invalid, got, got.Context.Conditions)
				}
			}
		}
		c.Invert(v, v)
		if v.String() != "NaN" || v.Context.Conditions != InvalidOperation {
			t.Errorf("invert %q: got %s (%v)", invalid, v, v.Context.Conditions)
		}
	}
}

func TestLogicalPrecision(t *testing.T) {
	for _, p := range []int{1, 7, 20, 21, 34, 128} {
		ones := strings.Repeat("1", p)
		z := WithPrecision(p)
		z.Invert(z)
		if z.String() != ones {
			t.Fatalf("invert at precision %d: %s", p, z)
		}
		z.Xor(z, New(1, 0))
		if z.String() != ones[:p-1]+"0" {
			t.Fatalf("xor at precision %d: %s", p, z)
		}
		z.Or(z, New(1, 0))
		z.And(z, z)
		if z.String() != ones || z.Context.Conditions != 0 {
			t.Fatalf("precision %d: %s (%v)", p, z, z.Context.Conditions)
		}
		z.Invert(z)
		if z.String() != "0" {
			t.Fatalf("in-place invert: %s", z)
		}
	}
	z := WithContext(ContextUnlimited)
	z.Or(New(1, 0), New(10, 0))
	if z.String() != "11" {
		t.Fatalf("unlimited precision or: %s", z)
	}
	z.Invert(z)
	if !z.IsNaN(1) || z.Context.Conditions != InvalidContext {
		t.Fatalf("unbounded complement: %s (%v)", z, z.Context.Conditions)
	}
}
