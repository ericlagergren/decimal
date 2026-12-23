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

func TestSmallAngleRounding(t *testing.T) {
	const normal = Inexact | Rounded
	const tiny = normal | Underflow | Subnormal
	for _, tc := range []struct {
		ctx             Context
		mode            RoundingMode
		input, sin, tan string
		flags           Condition
	}{
		{Context{Precision: 3}, ToZero, "1.000000000e-5", "0.00000999", "0.0000100", normal},
		{Context{Precision: 3}, AwayFromZero, "-1.000000000e-5", "-0.0000100", "-0.0000101", normal},
		{Context{Precision: 3}, ToNearestEven, "1.235000000e-5", "0.0000123", "0.0000124", normal},
		// The cubic correction is exact at 34 digits. The positive
		// fifth-order term decides the last digit for both functions.
		{Context128, ToPositiveInf, "1.2345e-10", "1.234499999999999999996864390060626E-10", "1.234500000000000000006271219878751E-10", normal},
		{Context64, AwayFromZero, "1e-500", "1E-398", "1E-398", tiny},
		{Context64, ToNegativeInf, "-1e-500", "-1E-398", "-1E-398", tiny},
		{Context64, ToPositiveInf, "-1e-500", "-0E-398", "-0E-398", tiny},
		{Context64, ToNearestEven, "5e-399", "0E-398", "1E-398", tiny},
		{Context64, ToNearestAway, "-5e-399", "-0E-398", "-1E-398", tiny},
		{Context64, ToZero, "1e-398", "0E-398", "1E-398", tiny},
		{Context64, ToNearestEven, "9.5e-398", "9E-398", "1.0E-397", tiny},
	} {
		c := tc.ctx
		c.RoundingMode = tc.mode
		for _, op := range []struct {
			name string
			fn   func(*Big, *Big) *Big
			want string
		}{{"Sin", c.Sin, tc.sin}, {"Tan", c.Tan, tc.tan}} {
			x, _ := new(Big).SetString(tc.input)
			z := op.fn(x, x)
			flags := tc.flags
			if op.want == "0E-398" || op.want == "-0E-398" {
				flags |= Clamped
			}
			if z.String() != op.want || z.Context.Conditions != flags {
				t.Errorf("%s, %s(%s) = %s (%v), want %s (%v)", tc.mode, op.name, tc.input, z, z.Context.Conditions, op.want, flags)
			}
		}
	}
}
