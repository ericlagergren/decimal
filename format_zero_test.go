package decimal

import (
	"fmt"
	"testing"
)

func TestFormatGoZero(t *testing.T) {
	for _, tc := range []struct{ format, input, want string }{
		{"%s", "0.00", "0"},
		{"%v", "-0E+5", "0"},
		{"%+d", "0", "+0"},
		{"%5s", "0", "    0"},
		{"%-5s|", "0", "0    |"},
		{"%05d", "0", "00000"},
		{"%.2f", "0", "0.00"},
		{"%.2f", "0E+7", "0.00"},
		{"%.0f", "0.0", "0"},
		{"%8.2f", "0", "    0.00"},
		{"%08.2f", "0", "00000.00"},
		{"%8.2f", "1.5", "    1.50"},
	} {
		x, _ := WithContext(Context{OperatingMode: Go}).SetString(tc.input)
		if got := fmt.Sprintf(tc.format, x); got != tc.want {
			t.Errorf("%s of %s = %q, want %q", tc.format, tc.input, got, tc.want)
		}
	}
}

func TestFormatZeroPrecision(t *testing.T) {
	for _, tc := range []struct{ format, input, want string }{
		{"%.0e", "123", "1e+2"},
		{"%.0e", "-9.6", "-1e+1"},
		{"%.0g", "123", "100"},
		{"%.0s", "0.0160", "0.02"},
		{"%.0f", "0.4", "0"},
		{"%.0F", "123.4", "123"},
	} {
		x, _ := new(Big).SetString(tc.input)
		if got := fmt.Sprintf(tc.format, x); got != tc.want {
			t.Errorf("%s of %s = %q, want %q", tc.format, tc.input, got, tc.want)
		}
	}
}
