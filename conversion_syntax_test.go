package decimal

import (
	"io"
	"testing"
)

func TestConversionSyntaxNaN(t *testing.T) {
	for _, s := range []string{
		"", "+", "-", "Infi", "-Infinit", "+sNa",
		"1..2", "-12e++", "123.4.5", "9Inf", "NaN123e+1", "-sNaN72.45",
		"NaN18446744073709551616x", "18446744073709551615000e--2",
	} {
		for _, parse := range []func(*Big, string) (*Big, bool){(*Big).SetString, Context64.SetString} {
			z := New(-321, 2)
			z.Context.Conditions = Rounded
			got, ok := parse(z, s)
			if !ok || got != z || !z.IsNaN(1) || z.Signbit() || z.PayloadDigits() != "" || z.Context.Conditions != Rounded|ConversionSyntax {
				t.Errorf("SetString(%q) = %v, %t, flags %v, want NaN, true, rounded and conversion syntax", s, got, ok, z.Context.Conditions)
			}
		}
	}
}

func TestConversionSyntaxText(t *testing.T) {
	var z Big
	for _, s := range []string{"NaN123x", "1..2", "12e++"} {
		z.Context.Conditions = 0
		if err := z.UnmarshalText([]byte(s)); err != nil || z.String() != "NaN" || z.Context.Conditions != ConversionSyntax {
			t.Errorf("UnmarshalText(%q) = %s, %v, %v", s, &z, z.Context.Conditions, err)
		}
	}
	// UnmarshalText still reports short reads to its caller.
	for s, want := range map[string]error{"": io.EOF, "-": io.EOF, "Infi": io.ErrUnexpectedEOF, "sNa": io.ErrUnexpectedEOF} {
		if err := z.UnmarshalText([]byte(s)); err != want {
			t.Errorf("UnmarshalText(%q) error = %v, want %v", s, err, want)
		}
	}
	if v, ok := z.SetString("-sNaN123"); !ok || v != &z || z.String() != "-sNaN123" || z.Context.Conditions != ConversionSyntax {
		t.Errorf("valid payload after syntax error = %v, %t, flags %v", v, ok, z.Context.Conditions)
	}
}
