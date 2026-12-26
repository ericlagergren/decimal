package decimal_test

import (
	"testing"

	d "github.com/ericlagergren/decimal/v4"
	"github.com/ericlagergren/decimal/v4/misc"
)

func orderValue(t *testing.T, s string) *d.Big {
	t.Helper()
	x, ok := new(d.Big).SetString(s)
	if !ok || x.Context.Conditions != 0 {
		t.Fatalf("invalid test input %q", s)
	}
	return x
}

func TestTotalOrderRepresentations(t *testing.T) {
	values := []string{
		"-NaN2", "-NaN1", "-sNaN3", "-sNaN", "-Infinity",
		"-123456789012345678901", "-12.3", "-12.30", "-0", "-0.00",
		"0.00", "0", "12.30", "12.3", "123456789012345678901",
		"Infinity", "sNaN", "sNaN3", "NaN1", "NaN2",
	}
	for i, a := range values {
		x := orderValue(t, a)
		for j, b := range values {
			y := orderValue(t, b)
			want := 0
			if i < j {
				want = -1
			} else if i > j {
				want = 1
			}
			if got := x.CmpTotal(y); got != want {
				t.Fatalf("CmpTotal(%s,%s) = %d, want %d", a, b, got, want)
			}
			abs := new(d.Big).CopyAbs(x).CmpTotal(new(d.Big).CopyAbs(y))
			if got := x.CmpTotalAbs(y); got != abs {
				t.Fatalf("CmpTotalAbs(%s,%s) = %d, want %d", a, b, got, abs)
			}
			if x.Context.Conditions != 0 || y.Context.Conditions != 0 {
				t.Fatal("comparison raised a condition")
			}
		}
	}
}

func TestZeroClassificationAndQuantum(t *testing.T) {
	for _, tc := range []struct {
		s                 string
		normal, subnormal bool
	}{
		{"0", false, false},
		{"-0E-100", false, false},
		{"1E-95", true, false},
		{"-1E-96", false, true},
		{"Infinity", false, false},
		{"NaN", false, false},
	} {
		x := orderValue(t, tc.s)
		x.Context = d.Context32
		if x.IsNormal() != tc.normal || x.IsSubnormal() != tc.subnormal {
			t.Errorf("classification of %s: normal=%t subnormal=%t", x, x.IsNormal(), x.IsSubnormal())
		}
	}
	for _, tc := range []struct {
		a, b string
		want bool
	}{
		{"0", "Infinity", false},
		{"Infinity", "NaN", false},
		{"NaN", "1", false},
		{"NaN", "-sNaN2", true},
		{"-Infinity", "Infinity", true},
		{"1.0", "1", false},
		{"0.0", "2.0", true},
	} {
		x, y := orderValue(t, tc.a), orderValue(t, tc.b)
		if x.SameQuantum(y) != tc.want || y.SameQuantum(x) != tc.want {
			t.Errorf("SameQuantum(%s,%s), want %t", x, y, tc.want)
		}
	}
}

func TestExtremaSelection(t *testing.T) {
	for _, tc := range []struct {
		a, b                     string
		min, max, minAbs, maxAbs int
	}{
		{"-0", "0", 0, 1, 0, 1},
		{"-0.0", "-0", 1, 0, 1, 0},
		{"12.3", "12.30", 1, 0, 1, 0},
		{"-12.3", "-12.30", 0, 1, 0, 1},
		{"-2", "2.0", 0, 1, 0, 1},
		{"-4", "3", 0, 1, 1, 0},
		{"-Infinity", "Infinity", 0, 1, 0, 1},
		{"NaN2", "3", 1, 1, 1, 1},
		{"NaN2", "-sNaN1", 1, 1, 1, 1},
		{"-sNaN1", "3", 0, 0, 0, 0},
	} {
		x := []*d.Big{orderValue(t, tc.a), orderValue(t, tc.b)}
		for i := 0; i < 2; i++ {
			a, b := x[i], x[1-i]
			for _, test := range []struct {
				name string
				got  *d.Big
				want int
			}{
				{"Min", d.Min(a, b), tc.min},
				{"Max", d.Max(a, b), tc.max},
				{"MinAbs", d.MinAbs(a, b), tc.minAbs},
				{"MaxAbs", d.MaxAbs(a, b), tc.maxAbs},
				{"misc.Min", misc.Min(a, b), tc.min},
				{"misc.Max", misc.Max(a, b), tc.max},
				{"misc.MinAbs", misc.MinAbs(a, b), tc.minAbs},
				{"misc.MaxAbs", misc.MaxAbs(a, b), tc.maxAbs},
			} {
				if test.got != x[test.want] {
					t.Errorf("%s(%s,%s) = %s, want %s", test.name, a, b, test.got, x[test.want])
				}
			}
		}
		if x[0].String() != tc.a || x[1].String() != tc.b || x[0].Context.Conditions != 0 || x[1].Context.Conditions != 0 {
			t.Error("selection changed an operand")
		}
	}
	for _, s := range []string{"NaN", "sNaN", "1.0"} {
		a, b := orderValue(t, s), orderValue(t, s)
		if d.Max(a, b) != a || d.Min(a, b) != a || d.MaxAbs(a, b) != a || d.MinAbs(a, b) != a {
			t.Errorf("unstable tie for %s", s)
		}
	}
}
