package decimal

import "testing"

func TestContextClassification(t *testing.T) {
	x := New(-123, 98)
	x.Context = Context64
	if x.Class() != "-Normal" || !x.IsNormal() || x.IsSubnormal() {
		t.Fatal("expected normal under Context64")
	}
	if Context32.Class(x) != "-Subnormal" || Context32.IsNormal(x) || !Context32.IsSubnormal(x) {
		t.Fatal("expected subnormal under Context32")
	}
	if x.Context != Context64 {
		t.Fatal("classification modified its operand")
	}
	for _, v := range []*Big{New(0, 96), new(Big).SetNaN(true), new(Big).SetInf(true)} {
		if Context32.IsNormal(v) || Context32.IsSubnormal(v) {
			t.Errorf("unexpected class for %s", v)
		}
	}
}

func TestContextCompareAliases(t *testing.T) {
	c := Context{Precision: 3, RoundingMode: ToPositiveInf}
	for _, tc := range []struct {
		op         func(Context, *Big, *Big, *Big) *Big
		x, y, want string
		flags      Condition
	}{
		{Context.Compare, "1.234", "1.235", "-1", 0},
		{Context.Compare, "-0.00", "0", "0", 0},
		{Context.Compare, "NaN1", "7", "NaN1", 0},
		{Context.CompareSignal, "-NaN12345", "7", "-NaN345", InvalidOperation},
		{Context.Max, "NaN", "1.234", "1.24", Inexact | Rounded},
		{Context.Min, "-0.00", "0", "-0.00", 0},
		{Context.MaxAbs, "-1.234", "1.233", "-1.23", Inexact | Rounded},
		{Context.MinAbs, "-1.2", "1.20", "-1.2", 0},
		{Context.Min, "NaN23", "-sNaN12345", "-NaN345", InvalidOperation},
	} {
		for i := 0; i < 3; i++ {
			x, _ := new(Big).SetString(tc.x)
			y, _ := new(Big).SetString(tc.y)
			z := []*Big{new(Big), x, y}[i]
			z.Context = Context{Precision: 7, Conditions: Clamped}
			want := z.Context
			want.Conditions |= tc.flags
			if got := tc.op(c, z, x, y); got != z || z.String() != tc.want || z.Context != want {
				t.Errorf("%s, %s alias=%d: %s (%+v), want %s (%+v)", tc.x, tc.y, i, z, z.Context, tc.want, want)
			}
			if z != x && x.String() != tc.x || z != y && y.String() != tc.y {
				t.Fatal("operand mutated")
			}
		}
	}
}
