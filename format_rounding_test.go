package decimal

import (
	"fmt"
	"testing"
)

func TestFormatDiscardedDigits(t *testing.T) {
	for _, tt := range []struct {
		format, input, want string
		mode                RoundingMode
	}{
		{"%.2f", "1.2451", "1.25", ToNearestEven},
		{"%.2f", "1.245000", "1.24", ToNearestEven},
		{"%.2f", "1.255000", "1.26", ToNearestEven},
		{"%.2f", "-1.2450000000000000000001", "-1.25", ToNearestTowardZero},
		{"%.2f", "1.245", "1.24", ToNearestTowardZero},
		{"%.3g", "1.24501", "1.25", ToNearestEven},
		{"%.2f", "0.009", "0.01", ToNearestEven},
		{"%.2f", "-0.005", "-0.00", ToNearestEven},
		{"%.2f", "0.005", "0.01", ToNearestAway},
		{"%.2f", "0.005000000000000000000001", "0.01", ToNearestTowardZero},
		{"%.2f", "1e-5000", "0.01", AwayFromZero},
		{"%.2f", "0.0000", "0.00", AwayFromZero},
		{"%.2f", "-0.0009", "-0.01", ToNegativeInf},
		{"%.2f", "-0.0009", "-0.00", ToPositiveInf},
		{"%.0f", "-0.75", "-1", ToNearestEven},
		{"%.0F", "0.5", "0", ToNearestEven},
	} {
		x, _ := new(Big).SetString(tt.input)
		x.Context.RoundingMode = tt.mode
		before := x.String()
		if got := fmt.Sprintf(tt.format, x); got != tt.want {
			t.Errorf("%s(%s), %s = %q, want %q", tt.format, tt.input, tt.mode, got, tt.want)
		}
		if x.String() != before || x.Context.Conditions != 0 {
			t.Errorf("formatting %s changed input to %s (%s)", before, x, x.Context.Conditions)
		}
	}
}

func TestFormatZeroPadding(t *testing.T) {
	for _, tt := range []struct{ format, input, want string }{
		{"%05d", "-12", "-0012"},
		{"%+05d", "12", "+0012"},
		{"% 05d", "12", " 0012"},
		{"%+07.2f", "0.009", "+000.01"},
		{"%-05d", "-12", "-12  "},
		{"%05d", "12", "00012"},
		{"%5d", "-12", "  -12"},
	} {
		x, _ := new(Big).SetString(tt.input)
		if got := fmt.Sprintf(tt.format, x); got != tt.want {
			t.Errorf("%s(%s) = %q, want %q", tt.format, tt.input, got, tt.want)
		}
	}
}
