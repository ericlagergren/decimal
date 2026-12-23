package decimal

import "testing"

func TestInverseTrigDomain(t *testing.T) {
	for _, s := range []string{"1.1", "-1.5", "1.000000000000000000001", "-1.000000000000000000001"} {
		x, _ := new(Big).SetString(s)
		for name, op := range map[string]func(*Big, *Big) *Big{"Asin": Context64.Asin, "Acos": Context64.Acos} {
			z := op(new(Big), x)
			if !z.IsNaN(+1) || z.Context.Conditions != InvalidOperation {
				t.Errorf("%s(%s) = %s (%s), want NaN (invalid operation)", name, s, z, z.Context.Conditions)
			}
		}
	}
}

func TestInverseTrigAlias(t *testing.T) {
	for _, tc := range []struct {
		name, x, want string
		op            func(*Big, *Big) *Big
	}{
		{"Asin", "-1.00", "-1.570796326794897", Context64.Asin},
		{"Atan", "-Infinity", "-1.570796326794897", Context64.Atan},
	} {
		x, _ := new(Big).SetString(tc.x)
		if z := tc.op(x, x); z.String() != tc.want {
			t.Errorf("in-place %s(%s) = %s, want %s", tc.name, tc.x, z, tc.want)
		}
	}
	for _, tc := range []struct {
		y, x int64
		want string
	}{
		{1, 1, "0.7853981633974483"},
		{-1, 1, "-0.7853981633974483"},
		{1, -1, "2.356194490192345"},
		{-1, -1, "-2.356194490192345"},
	} {
		for _, aliasX := range []bool{true, false} {
			y, x := New(tc.y, 0), New(tc.x, 0)
			z := y
			if aliasX {
				z = x
			}
			Context64.Atan2(z, y, x)
			if z.String() != tc.want {
				t.Errorf("Atan2(%d, %d), z == x: %t, got %s, want %s", tc.y, tc.x, aliasX, z, tc.want)
			}
		}
	}
}

func TestAtan2NaN(t *testing.T) {
	for _, signal := range []bool{false, true} {
		for _, first := range []bool{false, true} {
			y, x := new(Big).SetNaN(signal), New(1, 0)
			if !first {
				x, y = y, x
			}
			z := Context64.Atan2(new(Big), y, x)
			if !z.IsNaN(+1) || (z.Context.Conditions&InvalidOperation != 0) != signal {
				t.Errorf("Atan2(%s, %s) = %s (%s), want quiet NaN, invalid operation: %t", y, x, z, z.Context.Conditions, signal)
			}
		}
	}
}
