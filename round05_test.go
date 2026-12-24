package decimal

import (
	"fmt"
	"testing"
)

func TestRound05Up(t *testing.T) {
	if Round05Up.String() != "Round05Up" {
		t.Fatal(Round05Up.String())
	}
	const changed = Inexact | Rounded
	for _, tc := range []struct {
		input  string
		places int
		want   string
		flags  Condition
	}{
		{"0.000001", 2, "0.01", changed},
		{"-0.000001", 2, "-0.01", changed},
		{"0.000001", 0, "1", changed},
		{"-0.000", 2, "-0.00", 0},
		{"1.500", 1, "1.5", Rounded},
		{"1.509", 1, "1.6", changed},
		{"-3.0001", 1, "-3.1", changed},
		{"1.999", 1, "1.9", changed},
		{"-1234567890123456789012345.01", 0, "-1234567890123456789012346", changed},
		{"1234567890123456789012346.99", 0, "1234567890123456789012346", changed},
	} {
		c := Context{Precision: 34, RoundingMode: Round05Up}
		x, _ := WithContext(c).SetString(tc.input)
		if got := fmt.Sprintf("%.*f", tc.places, x); got != tc.want {
			t.Errorf("format %s: got %s, want %s", tc.input, got, tc.want)
		}
		c.Quantize(x, tc.places)
		if x.String() != tc.want || x.Context.Conditions != tc.flags {
			t.Errorf("quantize %s: got %s (%v), want %s (%v)", tc.input, x, x.Context.Conditions, tc.want, tc.flags)
		}
	}
}

func TestRound05UpExp(t *testing.T) {
	for _, tc := range []struct {
		p    int
		sign int64
		want string
	}{
		{1, 1, "1"},
		{3, 1, "1.01"},
		{1, -1, "0.9"},
		{3, -1, "0.999"},
	} {
		c := Context{Precision: tc.p, RoundingMode: Round05Up, OperatingMode: Go}
		z := c.Exp(new(Big), New(tc.sign, 10))
		if z.String() != tc.want || z.Context.Conditions != Inexact|Rounded {
			t.Errorf("precision %d: exp(%de-10) = %s (%v), want %s", tc.p, tc.sign, z, z.Context.Conditions, tc.want)
		}
	}
}
