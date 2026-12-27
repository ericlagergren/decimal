package decimal

import (
	"fmt"
	"regexp"
	"testing"
)

func TestInfinitySuffix(t *testing.T) {
	for _, s := range []string{"Infinityx", "-INFINITY0", "+Infinity ", "inf!"} {
		x, ok := new(Big).SetString(s)
		if !ok || !x.IsNaN(0) || x.Context.Conditions&ConversionSyntax == 0 {
			t.Errorf("SetString(%q) = %v, %t, want a conversion syntax NaN", s, x, ok)
		}
	}
	for _, s := range []string{"Inf", "-INFINITY", "+Infinity", "inf"} {
		x, ok := new(Big).SetString(s)
		if !ok || !x.IsInf(0) || x.Context.Conditions != 0 {
			t.Errorf("SetString(%q) = %v, %t, want infinity", s, x, ok)
		}
	}
}

func TestScanDecimalTokens(t *testing.T) {
	for _, tc := range []struct{ in, format, first, second string }{
		{"12，34", "%v，%v", "12", "34"},
		{"12 34", "%v %v", "12", "34"},
		{"-1.23e+2,.5", "%v,%v", "-123", "0.5"},
		{" -Infinity/NaN37", "%v/%v", "-Infinity", "NaN37"},
		{"NaN2;Inf", "%v;%v", "NaN2", "Infinity"},
		{"12+34", "%v+%v", "12", "34"},
		{"1234", "%2v%2v", "12", "34"},
	} {
		var x, y Big
		n, err := fmt.Sscanf(tc.in, tc.format, &x, &y)
		if err != nil || n != 2 || x.String() != tc.first || y.String() != tc.second {
			t.Errorf("Sscanf(%q, %q) = %d, %v, %s, %s", tc.in, tc.format, n, err, &x, &y)
		}
	}
	var x, y Big
	if n, err := fmt.Sscan("12 34", &x, &y); n != 2 || err != nil || x.String() != "12" || y.String() != "34" {
		t.Errorf("Sscan = %d, %v, %s, %s", n, err, &x, &y)
	}
}

func TestScanInvalidToken(t *testing.T) {
	for _, s := range []string{"bad", "Infinityx", "Infinityé", "12é", "12٣", "NaN９", "12界", "1.2.3", ",", ""} {
		x := New(42, 0)
		if n, err := fmt.Sscan(s, x); err == nil || n != 0 || x.String() != "42" {
			t.Errorf("Sscan(%q) = %d, %v, %s, want error and unchanged value", s, n, err, x)
		}
	}
}

func TestScanOutOfRange(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want Condition
	}{
		{"1e99999999999999999999", Overflow},
		{"-1e99999999999999999999", Overflow},
		{"1e-99999999999999999999", Underflow},
		{"0e99999999999999999999", Clamped},
	} {
		x := New(42, 0)
		n, err := fmt.Sscan(tc.in, x)
		got, ok := err.(Condition)
		if n != 0 || !ok || got&tc.want == 0 || x.String() != "42" || x.Context.Conditions != 0 {
			t.Errorf("Sscan(%q) = %d, %v, %s (%v), want %v and an unchanged value", tc.in, n, err, x, x.Context.Conditions, tc.want)
		}
		if text := new(Big).UnmarshalText([]byte(tc.in)); text != err {
			t.Errorf("UnmarshalText(%q) = %v, but Sscan returned %v", tc.in, text, err)
		}
	}
}

func TestRegexpInfinity(t *testing.T) {
	full := regexp.MustCompile("^(?:" + Regexp.String() + ")$")
	for _, s := range []string{"Inf", "+Inf", "-inf", "Infinity", "-INFINITY", "+Infinity", "Infinfinity", "Infinit", "++Inf"} {
		x, ok := new(Big).SetString(s)
		if full.MatchString(s) != (ok && x.IsInf(0)) {
			t.Errorf("Regexp and SetString disagree on %q", s)
		}
	}
}
