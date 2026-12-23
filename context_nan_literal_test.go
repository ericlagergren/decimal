package decimal

import "testing"

func TestContextNaNLiterals(t *testing.T) {
	for _, tc := range []struct {
		prec          int
		literal, want string
		flags         Condition
	}{
		{4, "-sNaN007234", "-sNaN7234", 0},
		{4, "NaN001234", "NaN1234", 0},
		{4, "+sNaN00000", "sNaN", 0},
		{4, "NaN12345", "NaN", ConversionSyntax},
		{4, "-sNaN72345", "NaN", ConversionSyntax},
		{4, "qNaN", "NaN", ConversionSyntax},
		{4, "-QnAn7", "NaN", ConversionSyntax},
		{4, "+qNaN", "NaN", ConversionSyntax},
		{0, "NaN12345678901234567", "NaN", ConversionSyntax},
		{19, "NaN18446744073709551615", "NaN", ConversionSyntax},
		{20, "NaN18446744073709551615", "NaN18446744073709551615", 0},
		{UnlimitedPrecision, "NaN18446744073709551615", "NaN18446744073709551615", 0},
	} {
		c := Context{Precision: tc.prec}
		z := WithContext(Context{Precision: 1})
		z.Context.Conditions = Rounded
		got, ok := c.SetString(z, tc.literal)
		if !ok || got != z || z.String() != tc.want || z.Context.Conditions != Rounded|tc.flags || z.Context.Precision != 1 {
			t.Errorf("precision %d, %q = %v (%v), ok %t, want %s (%v)", tc.prec, tc.literal, got, z.Context.Conditions, ok, tc.want, Rounded|tc.flags)
		}
	}
}

func TestExtendedNaNLiterals(t *testing.T) {
	c := Context{OperatingMode: Go, Precision: 1}
	for _, parse := range []func(*Big, string) (*Big, bool){(*Big).SetString, c.SetString} {
		z := WithContext(Context{Precision: 1})
		if got, ok := parse(z, "-qNaN123"); !ok || got != z || !z.IsNaN(1) || !z.Signbit() || z.Payload() != 123 || z.Context.Conditions != 0 {
			t.Errorf("extended NaN = %v (%v), ok %t", got, z.Context.Conditions, ok)
		}
	}
}
