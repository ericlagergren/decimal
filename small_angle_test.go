package decimal

import "testing"

func TestSmallAngles(t *testing.T) {
	for _, tt := range []struct {
		ctx         Context
		x, sin, tan string
	}{
		{Context64, "1e-40", "1e-40", "1e-40"},
		{Context64, "-1e-40", "-1e-40", "-1e-40"},
		{Context64, "1e-7", "9.999999999999983e-8", "1.000000000000003e-7"},
		{Context128, "-1e-10", "-9.999999999999999999983333333333333e-11", "-1.000000000000000000003333333333333e-10"},
		{Context64, "0.099", "0.09883836273067998", "0.09932470603698497"},
		{Context{Precision: 3, RoundingMode: ToZero}, "1e-40", "9.99e-41", "1e-40"},
		{Context{Precision: 3, RoundingMode: AwayFromZero}, "-1e-40", "-1e-40", "-1.01e-40"},
		{Context{Precision: 3}, "1.235e-40", "1.23e-40", "1.24e-40"},
	} {
		for _, op := range []struct {
			name string
			fn   func(*Big, *Big) *Big
			want string
		}{
			{"Sin", tt.ctx.Sin, tt.sin},
			{"Tan", tt.ctx.Tan, tt.tan},
		} {
			want, _ := new(Big).SetString(op.want)
			for _, alias := range []bool{false, true} {
				x, _ := new(Big).SetString(tt.x)
				z := new(Big)
				if alias {
					z = x
				}
				op.fn(z, x)
				if z.Cmp(want) != 0 || z.Context.Conditions != Inexact|Rounded {
					t.Errorf("%s(%s), alias=%t = %s (%s), want %s (inexact, rounded)", op.name, tt.x, alias, z, z.Context.Conditions, want)
				}
			}
		}
	}
}

func TestTanAliasesInput(t *testing.T) {
	for _, input := range []string{"0.5", "-1.5", "1.5707963", "2"} {
		x, _ := new(Big).SetString(input)
		want := Context64.Tan(new(Big), x)
		Context64.Tan(x, x)
		if x.Cmp(want) != 0 || x.Context.Conditions != want.Context.Conditions {
			t.Errorf("in-place Tan(%s) = %s (%s), want %s (%s)", input, x, x.Context.Conditions, want, want.Context.Conditions)
		}
	}
}

func TestSinTanSignedZero(t *testing.T) {
	for _, fn := range []func(*Big, *Big) *Big{Context64.Sin, Context64.Tan} {
		x, _ := new(Big).SetString("-0")
		if z := fn(x, x); z.String() != "-0" || z.Context.Conditions != 0 {
			t.Errorf("got %s (%s), want -0 (exact)", z, z.Context.Conditions)
		}
	}
}
