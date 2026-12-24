package decimal

import "testing"

// GDA defines exp, ln and log10 with round-half-even whatever the rounding
// setting. See https://speleotrove.com/decimal/daops.html.
func TestTranscendentalHalfEven(t *testing.T) {
	const (
		over  = Overflow | Inexact | Rounded
		under = Underflow | Subnormal | Inexact | Rounded | Clamped
	)
	for _, tc := range []struct {
		name, x, want string
		flags         Condition
	}{
		{"Exp", "2", "7.39", Inexact | Rounded},
		{"Exp", "1", "2.72", Inexact | Rounded},
		{"Exp", "-1E-30", "1.00", Inexact | Rounded},
		{"Exp", "1000", "Infinity", over},
		{"Exp", "1E+20", "Infinity", over},
		{"Exp", "-1000", "0E-97", under},
		{"Exp", "-1E+20", "0E-97", under},
		{"Log", "2", "0.693", Inexact | Rounded},
		{"Log", "0.5", "-0.693", Inexact | Rounded},
		{"Log", "10", "2.30", Inexact | Rounded},
		{"Log10", "2", "0.301", Inexact | Rounded},
		{"Log10", "1000000000000000001", "18.0", Inexact | Rounded},
		{"Log10", "1E+1235", "1.24E+3", Inexact | Rounded},
		{"Log10", "1E+1245", "1.24E+3", Inexact | Rounded},
		{"Sqrt", "2", "1.41", Inexact | Rounded},
		{"Sqrt", "3", "1.73", Inexact | Rounded},
	} {
		for _, om := range []OperatingMode{GDA, GDAWithDiagnostics} {
			for mode := ToNearestEven; mode < unnecessary; mode++ {
				c := Context{Precision: 3, MinScale: -95, MaxScale: 96, RoundingMode: mode, OperatingMode: om}
				x, _ := new(Big).SetString(tc.x)
				z := map[string]func(z, x *Big) *Big{"Exp": c.Exp, "Log": c.Log, "Log10": c.Log10, "Sqrt": c.Sqrt}[tc.name](new(Big), x)
				if z.String() != tc.want || z.Context.Conditions != tc.flags {
					t.Errorf("%s(%s), %s, %s = %s (%v), want %s (%v)", tc.name, tc.x, mode, om, z, z.Context.Conditions, tc.want, tc.flags)
				}
			}
		}
	}
}

// Go mode follows the rounding mode and must not return guard digits.
func TestTranscendentalGoMode(t *testing.T) {
	for _, tc := range []struct {
		name, x string
		lo, hi  string // rounded down and up
		nearest string
	}{
		{"Exp", "2", "7.3890", "7.3891", "7.3891"},
		{"Exp", "1", "2.7182", "2.7183", "2.7183"},
		{"Exp", "1E-30", "1.0000", "1.0001", "1.0000"},
		{"Exp", "1E+1", "22026", "22027", "22026"},
		{"Log", "2", "0.69314", "0.69315", "0.69315"},
		{"Log", "10", "2.3025", "2.3026", "2.3026"},
		{"Log10", "2", "0.30102", "0.30103", "0.30103"},
		{"Log10", "1E+1234567", "1.2345E+6", "1.2346E+6", "1.2346E+6"},
		{"Atan2", "0", "3.1415", "3.1416", "3.1416"},
		{"Atan2", "Infinity", "2.3561", "2.3562", "2.3562"},
	} {
		for _, m := range []struct {
			mode RoundingMode
			want string
		}{{ToNegativeInf, tc.lo}, {ToPositiveInf, tc.hi}, {ToNearestEven, tc.nearest}} {
			c := Context{Precision: 5, RoundingMode: m.mode, OperatingMode: Go}
			x, _ := new(Big).SetString(tc.x)
			z := new(Big)
			switch tc.name {
			case "Exp":
				c.Exp(z, x)
			case "Log":
				c.Log(z, x)
			case "Log10":
				c.Log10(z, x)
			case "Atan2":
				c.Atan2(z, x, new(Big).SetInf(true))
			}
			if z.String() != m.want || z.Context.Conditions != Inexact|Rounded {
				t.Errorf("%s(%s), %s = %.40s (%v), want %s", tc.name, tc.x, m.mode, z, z.Context.Conditions, m.want)
			}
		}
	}
}

func TestGoModeHighPrecision(t *testing.T) {
	// These need more digits than the cached constants hold. Lossless
	// intermediate arithmetic would never converge.
	for _, x := range []*Big{New(1, 0), New(2, 0), New(10, 0)} {
		g := Context{Precision: 310, OperatingMode: Go}
		c := Context{Precision: 310}
		for _, z := range [][2]*Big{
			{g.Exp(new(Big), x), c.Exp(new(Big), x)},
			{g.Log(new(Big), New(10, 0)), c.Log(new(Big), New(10, 0))},
		} {
			if z[0].Cmp(z[1]) != 0 || z[0].Precision() != 310 {
				t.Errorf("Go mode got %s, want %s", z[0], z[1])
			}
		}
	}
	c := Context{Precision: 5, OperatingMode: Go, RoundingMode: ToPositiveInf}
	if z := c.Pow(new(Big), New(2, 0), New(5, 1)); z.String() != "1.4143" {
		t.Errorf("2**0.5 rounded up = %s, want 1.4143", z)
	}
	// An exact power is rounded as well.
	z := (Context{Precision: 5, OperatingMode: Go}).Pow(new(Big), New(12345, 4), New(2, 0))
	if z.String() != "1.5240" || z.Context.Conditions != Inexact|Rounded {
		t.Errorf("1.2345**2 = %s (%v), want 1.5240", z, z.Context.Conditions)
	}
}
