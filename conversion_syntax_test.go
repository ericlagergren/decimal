package decimal

import (
	"encoding/xml"
	"strings"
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
	c := Context{Precision: 5, Conditions: Rounded}
	for _, s := range []string{
		"NaN123x", "1..2", "12e++", "junk", " 1", "1 ", "", "-", "Infi", "sNa",
		"1E+99999999999999999999", "1E-99999999999999999999",
	} {
		// Failure must not change the number, its digits or its context.
		z, _ := WithContext(c).SetString("123456789012345678901234567890")
		want := ConversionSyntax
		if strings.HasPrefix(s, "1E+") {
			want = Overflow | Inexact | Rounded
		} else if strings.HasPrefix(s, "1E-") {
			want = Underflow | Inexact | Rounded | Subnormal
		}
		if err := z.UnmarshalText([]byte(s)); err != want || z.String() != "123456789012345678901234567890" || z.Context != c {
			t.Errorf("UnmarshalText(%q) = %s, %v, context %+v, want error %v", s, z, err, z.Context, want)
		}
	}

	// Earlier flags on z do not make valid text fail.
	z := WithContext(Context{Precision: 5, Conditions: ConversionSyntax})
	for _, s := range []string{"1.23456789", "-sNaN123", "123456789012345678901234567890", "-Infinity", "NaN"} {
		if err := z.UnmarshalText([]byte(s)); err != nil || z.String() != s || z.Context.Conditions != ConversionSyntax {
			t.Errorf("UnmarshalText(%q) = %s, %v, %v", s, z, z.Context.Conditions, err)
		}
	}
	if v, ok := z.SetString("-sNaN123"); !ok || v != z || z.String() != "-sNaN123" || z.Context.Conditions != ConversionSyntax {
		t.Errorf("valid payload after syntax error = %v, %t, flags %v", v, ok, z.Context.Conditions)
	}
}

func TestUnmarshalXMLSyntax(t *testing.T) {
	var v struct {
		A Big  `xml:"a,attr"`
		P *Big `xml:"p"`
	}
	for _, s := range []string{`<r a="junk"/>`, `<r a=""/>`, `<r a="1"><p>junk</p></r>`, `<r a="1"><p></p></r>`} {
		if err := xml.Unmarshal([]byte(s), &v); err == nil {
			t.Errorf("%s: no error", s)
		}
	}
	if err := xml.Unmarshal([]byte(`<r a="1.5"><p>-2</p></r>`), &v); err != nil || v.A.String() != "1.5" || v.P.String() != "-2" {
		t.Errorf("got %s, %s, %v", &v.A, v.P, err)
	}
}
