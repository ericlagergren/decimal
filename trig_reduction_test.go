package decimal

import (
	"fmt"
	"testing"
)

func TestTrigReduction(t *testing.T) {
	// Exact decimal inputs in radians. References rounded to 16 digits
	// after evaluation with mpmath at 800 decimal digits.
	for _, tc := range []struct{ x, sin, cos, tan string }{
		{"1", "0.8414709848078965", "0.5403023058681397", "1.557407724654902"},
		{"1.570796326794896619", "1", "2.313216916397514E-19", "4.322984121858095E+18"},
		{"1.570796326794896620", "1", "-7.686783083602486E-19", "-1.300934329906107E+18"},
		{"1.57079632679489661923", "1", "1.321691639751442E-21", "7.566061325681537E+20"},
		{"3.14159265358979323846", "2.643383279502884E-21", "-1", "-2.643383279502884E-21"},
		{"4.71238898038468985769", "-1", "-3.965074919254326E-21", "2.522020441893846E+20"},
		{"6.283185307179586476925", "-2.867665590057684E-22", "1", "-2.867665590057684E-22"},
		{"100000", "0.03574879797201651", "-0.9993608074382125", "-0.03577166295289877"},
		{"1e19", "-0.9270631660486504", "-0.3749051695507178", "2.472793765846527"},
		{"1e20", "-0.6452512852657808", "0.7639704044417283", "-0.8446024630198843"},
		{"1e350", "-0.6692799157931232", "-0.7430103594943680", "0.9007679465580806"},
	} {
		t.Run(tc.x, func(t *testing.T) {
			for _, op := range []struct {
				name string
				fn   func(*Big, *Big) *Big
				want string
			}{{"sin", Context64.Sin, tc.sin}, {"cos", Context64.Cos, tc.cos}, {"tan", Context64.Tan, tc.tan}} {
				for _, neg := range []bool{false, true} {
					x, _ := new(Big).SetString(tc.x)
					x.SetSignbit(neg)
					want, _ := new(Big).SetString(op.want)
					if neg && op.name != "cos" {
						want.CopyNeg(want)
					}
					for _, alias := range []bool{false, true} {
						z := new(Big)
						if alias {
							z = x
						}
						z.Context.Conditions = Clamped
						if op.fn(z, x) != z || !z.IsFinite() || z.Cmp(want) != 0 || z.Context.Conditions != Clamped|Inexact|Rounded {
							t.Errorf("%s(%s), negative=%t, alias=%t = %s (%s), want %s with clamped, inexact and rounded", op.name, tc.x, neg, alias, z, z.Context.Conditions, want)
						}
					}
				}
			}
		})
	}
}

func TestTrigRounding(t *testing.T) {
	for _, tc := range []struct {
		mode    RoundingMode
		x, want string
	}{
		{ToZero, "1e-500", "0.999"},
		{ToPositiveInf, "1e-500", "1"},
		{ToNegativeInf, "3.14159265358979323846", "-1"},
		{ToPositiveInf, "3.14159265358979323846", "-0.999"},
	} {
		c := Context{Precision: 3, RoundingMode: tc.mode}
		x, _ := new(Big).SetString(tc.x)
		got := c.Cos(x, x)
		want, _ := new(Big).SetString(tc.want)
		if !got.IsFinite() || got.Cmp(want) != 0 || got.Context.Conditions != Inexact|Rounded {
			t.Errorf("%s Cos(%s) = %s (%s), want %s with inexact and rounded", tc.mode, tc.x, got, got.Context.Conditions, want)
		}
	}
}

func BenchmarkTrigReduction(b *testing.B) {
	c := Context{Precision: 16}
	for _, op := range []struct {
		name   string
		fn     func(*Big, *Big) *Big
		inputs []string
	}{
		{"Sin", c.Sin, []string{"1", "1e19"}},
		{"Cos", c.Cos, []string{"0", "1", "1e19"}},
		{"Tan", c.Tan, []string{"1", "1000", "10000", "100000", "1.570796326794896619"}},
	} {
		for _, s := range op.inputs {
			b.Run(op.name+"/"+s, func(b *testing.B) {
				x, _ := new(Big).SetString(s)
				var z Big
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					z.Context.Conditions = 0
					op.fn(&z, x)
				}
				if !z.IsFinite() {
					b.Fatal(&z)
				}
			})
		}
	}
}

func TestTrigHighPrecision(t *testing.T) {
	// This angle exercises the half-angle recurrence and a quadrant
	// count wider than a machine word. References use mpmath at 300 digits.
	c := Context{Precision: 80}
	for _, tc := range []struct {
		fn   func(*Big, *Big) *Big
		want string
	}{
		{c.Sin, "-0.62322104118664256800293619151012809811055301082199097029237634776606627372782045"},
		{c.Cos, "0.78204573640052355183056651022981989056551923971084597447559028234589944226961184"},
		{c.Tan, "-0.79691124467362462007278105175434062852705059845727770804008976515577664257135843"},
	} {
		x := New(1, -120)
		got := tc.fn(x, x)
		want, _ := new(Big).SetString(tc.want)
		if !got.IsFinite() || got.Cmp(want) != 0 || got.Context.Conditions != Inexact|Rounded {
			t.Errorf("got %s (%s), want %s with inexact and rounded", got, got.Context.Conditions, want)
		}
	}
}

func TestTrigReductionBounds(t *testing.T) {
	for _, fn := range []func(*Big, *Big) *Big{Context64.Sin, Context64.Cos, Context64.Tan} {
		x := New(1, -8193)
		got := fn(x, x)
		if !got.IsNaN(1) || got.Context.Conditions != InvalidOperation|InsufficientStorage {
			t.Errorf("got %s (%s), want quiet NaN with invalid operation and insufficient storage", got, got.Context.Conditions)
		}
	}
	c := Context{Precision: 7, MaxScale: 4, MinScale: -3}
	x, _ := new(Big).SetString("1.570796326794896619")
	got := c.Tan(new(Big), x)
	if !got.IsInf(1) || got.Context.Conditions != Overflow|Rounded|Inexact {
		t.Errorf("got %s (%s), want positive infinity with overflow, rounded and inexact", got, got.Context.Conditions)
	}
}

func BenchmarkTrigHighPrecision(b *testing.B) {
	for _, p := range []int{1000, 3000} {
		c := Context{Precision: p}
		for _, op := range []struct {
			name string
			fn   func(*Big, *Big) *Big
		}{
			{"Sin", c.Sin}, {"Cos", c.Cos}, {"Tan", c.Tan},
		} {
			b.Run(fmt.Sprintf("%s/p%d", op.name, p), func(b *testing.B) {
				x := New(12345, 4)
				var z Big
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					z.Context.Conditions = 0
					op.fn(&z, x)
				}
				if !z.IsFinite() {
					b.Fatal(&z)
				}
			})
		}
	}
}
