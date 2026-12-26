package decimal

import (
	"math/rand"
	"strconv"
	"testing"

	"github.com/ericlagergren/decimal/v4/internal/arith"
)

func randString() string {
	const chars = "0123456789"
	n := rand.Intn(5000)
	if n == 0 {
		n = 16
	}
	p := make([]byte, n)
	for i := range p {
		p[i] = chars[rand.Intn(len(chars))]
	}
	switch rand.Intn(3) {
	case 0:
		p = append(p, 'e', '+')
		p = strconv.AppendInt(p, int64(rand.Intn(350)), 10)
	case 1:
		p = append(p, 'e', '-')
		p = strconv.AppendInt(p, int64(rand.Intn(350)), 10)
	case 2:
		if lp := len(p); lp > 0 {
			p[rand.Intn(lp)] = '.'
		}
	}
	return string(p)
}

var benchInput = func() (a [4096]struct {
	b Big
	s string
}) {
	for i := range a {
		a[i].s = randString()
	}
	return a
}()

var globOk bool

func BenchmarkBig_SetString(b *testing.B) {
	var ok bool
	for i := 0; i < b.N; i++ {
		m := &benchInput[i%len(benchInput)]
		_, ok = m.b.SetString(m.s)
	}
	globOk = ok
}

func TestUnmarshalTextTwice(t *testing.T) {
	x := &Big{}

	x.UnmarshalText([]byte(`1`))
	x.UnmarshalText([]byte(`2`))
	if x.String() != "2" {
		t.Errorf("wanted: %q, got %q", "2", x.String())
	}
}

func TestSetStringTruncatedNumeric(t *testing.T) {
	for _, s := range []string{"1e", "1E", "1e+", "1e-", "-1e", "1.2e", "."} {
		x, ok := new(Big).SetString(s)
		if !ok {
			t.Fatalf("%s: SetString returned false", s)
		}
		if !x.IsNaN(0) {
			t.Fatalf("%s = %s, want NaN", s, x)
		}
		if x.Context.Conditions&ConversionSyntax == 0 {
			t.Fatalf("%s: missing ConversionSyntax", s)
		}
	}

	kept := []struct{ in, want string }{
		{"1e2", "1E+2"},
		{"1e+2", "1E+2"},
		{"1e-1", "0.1"},
		{"1.", "1"},
		{".5", "0.5"},
		{"10.00", "10.00"},
	}
	for _, tc := range kept {
		x, ok := new(Big).SetString(tc.in)
		if !ok || x.String() != tc.want {
			t.Fatalf("%s = %s ok=%v, want %s", tc.in, x, ok, tc.want)
		}
	}
}

func TestSetStringTwice(t *testing.T) {
	x := &Big{}

	x.SetString("1")
	x.SetString("2")
	if x.String() != "2" {
		t.Errorf("wanted: %q, got %q", "2", x.String())
	}
}

func TestSetStringExponentRange(t *testing.T) {
	if arith.MaxInt>>31 == 0 {
		t.Skip("the literals test the limits of a 64-bit int")
	}
	const (
		over  = Overflow | Inexact | Rounded
		under = Underflow | Inexact | Rounded | Subnormal
	)
	for _, tc := range []struct {
		in   string
		want string
		cond Condition
	}{
		// The adjusted exponent does not fit in an int.
		{"12345e9223372036854775807", "Infinity", over},
		{"-12345e9223372036854775807", "-Infinity", over},
		{"10e9223372036854775807", "Infinity", over},
		{"15e9223372036854775807", "Infinity", over},
		{"1e9223372036854775808", "Infinity", over},
		{"-1e9223372036854775808", "-Infinity", over},

		// The exponent does not fit in an int.
		{"0.00001e-9223372036854775804", "0E-999999999999999999", under},
		{"-0.00001e-9223372036854775804", "-0E-999999999999999999", under},
		{"0.1e-9223372036854775808", "0E-999999999999999999", under},
		{"1e-9223372036854775809", "0E-999999999999999999", under},
		{"-1e-9223372036854775809", "-0E-999999999999999999", under},

		// At the limit: unchanged.
		{"1e9223372036854775807", "1E+9223372036854775807", 0},
		{"9e9223372036854775807", "9E+9223372036854775807", 0},
		{"1.5e9223372036854775807", "1.5E+9223372036854775807", 0},
		{"1.5e9223372036854775806", "1.5E+9223372036854775806", 0},
		{"-1e9223372036854775807", "-1E+9223372036854775807", 0},
		{"1e-9223372036854775808", "1E-9223372036854775808", 0},
		{"0.1e-9223372036854775807", "1E-9223372036854775808", 0},
		{"0.1e-9223372036854775806", "1E-9223372036854775807", 0},
		{"-1e-9223372036854775808", "-1E-9223372036854775808", 0},
		{"1e999999999999999999", "1E+999999999999999999", 0},
		{"1e-999999999999999999", "1E-999999999999999999", 0},
		{"12345e10", "1.2345E+14", 0},
		{"0.00001e-10", "1E-15", 0},
	} {
		x, ok := new(Big).SetString(tc.in)
		if !ok {
			t.Errorf("SetString(%q): not ok", tc.in)
			continue
		}
		if got := x.String(); got != tc.want {
			t.Errorf("SetString(%q): got %s, want %s", tc.in, got, tc.want)
		}
		if got := x.Signbit(); got != (tc.in[0] == '-') {
			t.Errorf("SetString(%q): Signbit = %t", tc.in, got)
		}
		if got := x.Context.Conditions; got != tc.cond {
			t.Errorf("SetString(%q): got conditions %q, want %q", tc.in, got, tc.cond)
		}
	}
}

// The same limits written in terms of the platform's int.
func TestSetStringExponentLimits(t *testing.T) {
	max := strconv.FormatUint(uint64(arith.MaxInt), 10)
	min := strconv.FormatUint(uint64(arith.MaxInt)+1, 10)
	for _, tc := range []struct {
		in   string
		cond Condition
	}{
		{"1e" + max, 0},
		{"1.5e" + max, 0},
		{"0.001e" + max, 0},
		{"15e" + max, Overflow | Inexact | Rounded},
		{"-123.45e" + max, Overflow | Inexact | Rounded},
		{"1e-" + min, 0},
		{"0.1e-" + max, 0},
		{"0.1e-" + min, Underflow | Inexact | Rounded | Subnormal},
		{"-1.25e-" + min, Underflow | Inexact | Rounded | Subnormal},
	} {
		x, ok := new(Big).SetString(tc.in)
		if !ok || x.Context.Conditions != tc.cond || x.Signbit() != (tc.in[0] == '-') {
			t.Errorf("SetString(%q) = %s (%v), want conditions %v", tc.in, x, x.Context.Conditions, tc.cond)
			continue
		}
		switch {
		case tc.cond&Overflow != 0:
			if !x.IsInf(0) {
				t.Errorf("SetString(%q) = %s, want an infinity", tc.in, x)
			}
		case tc.cond&Underflow != 0:
			if x.Sign() != 0 {
				t.Errorf("SetString(%q) = %s, want zero", tc.in, x)
			}
		default:
			// The exponent is preserved, so the text round-trips.
			if y, _ := new(Big).SetString(x.String()); !x.IsFinite() || x.Sign() == 0 || y.CmpTotal(x) != 0 {
				t.Errorf("SetString(%q) = %s, read back as %s", tc.in, x, y)
			}
		}
	}
}
