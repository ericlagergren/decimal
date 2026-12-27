package decimal

import (
	"encoding/hex"
	"math/rand"
	"strings"
	"testing"
)

// The encodings come from the Decimal128 test corpus of the BSON
// specification, in little-endian order.
func TestBSONDecimal128(t *testing.T) {
	for _, test := range []struct{ s, data string }{
		{"NaN", "0000000000000000000000000000007c"},
		{"Infinity", "00000000000000000000000000000078"},
		{"-Infinity", "000000000000000000000000000000f8"},
		{"0", "00000000000000000000000000004030"},
		{"-0", "000000000000000000000000000040b0"},
		{"1", "01000000000000000000000000004030"},
		{"0.1", "01000000000000000000000000003e30"},
		{"0.001234", "d2040000000000000000000000003430"},
		{"0.1234567890123456789012345678901234", "f2af967ed05c82de3297ff6fde3cfc2f"},
		{"9.999999999999999999999999999999999E+6144", "ffffffff638e8d37c087adbe09edff5f"},
		{"1E-6176", "01000000000000000000000000000000"},
	} {
		x, _ := new(Big).SetString(test.s)
		typ, data, err := x.MarshalBSONValue()
		if got := hex.EncodeToString(data); err != nil || typ != 0x13 || got != test.data {
			t.Errorf("%s: type %#x, data %s, %v, want %s", test.s, typ, got, err, test.data)
		}
		var z Big
		if err := z.UnmarshalBSONValue(typ, data); err != nil || z.String() != test.s {
			t.Errorf("%s: decoded as %s, %v", test.s, &z, err)
		}
	}
}

func TestBSONFit(t *testing.T) {
	nines := strings.Repeat("9", 34)
	for _, test := range []struct{ s, want string }{
		{nines, nines},
		{nines + "000", nines[:1] + "." + nines[1:] + "E+36"},
		{"-1." + strings.Repeat("0", 60), "-1." + strings.Repeat("0", 33)},
		{"1E+6112", "1.0E+6112"},
		{"1E+6144", "1." + strings.Repeat("0", 33) + "E+6144"},
		{"1.0E-6176", "1E-6176"},
		{"0E+9000", "0E+6111"},
		{"-0E-9000", "-0E-6176"},
		{"-sNaN12", "NaN"},
		// Everything below would have to be rounded.
		{"1" + nines, ""},
		{"1." + nines, ""},
		{"1E+6145", ""},
		{"1.1E-6176", ""},
		{"1E-6177", ""},
		{"1E+99999999", ""},
		{"1E-99999999", ""},
	} {
		x, _ := new(Big).SetString(test.s)
		typ, data, err := x.MarshalBSONValue()
		if test.want == "" {
			if err == nil {
				t.Errorf("%s: no error", test.s)
			}
			continue
		}
		var z Big
		if err != nil {
			t.Errorf("%s: %v", test.s, err)
		} else if err := z.UnmarshalBSONValue(typ, data); err != nil || z.String() != test.want {
			t.Errorf("%s: got %s, %v, want %s", test.s, &z, err, test.want)
		}
	}
}

func TestBSONRoundTrip(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for i := 0; i < 20000; i++ {
		digits := make([]byte, 1+r.Intn(34))
		for i := range digits {
			digits[i] = byte('0' + r.Intn(10))
		}
		x, _ := new(Big).SetString(string(digits))
		x.SetScale(r.Intn(6111+6176+1) - 6111).SetSignbit(r.Intn(2) == 0)
		typ, data, err := x.MarshalBSONValue()
		var z Big
		if err == nil {
			err = z.UnmarshalBSONValue(typ, data)
		}
		if err != nil || z.CmpTotal(x) != 0 {
			t.Fatalf("%s: got %s, %v", x, &z, err)
		}
	}
}

func TestUnmarshalBSON(t *testing.T) {
	for _, test := range []struct {
		typ  byte
		data string
		want string // empty for an error
	}{
		{0x01, "9a9999999999b93f", "0.1"},
		{0x01, "000000000000f07f", "Infinity"},
		{0x01, "000000000000f0ff", "-Infinity"},
		{0x01, "010000000000f87f", "NaN"},
		{0x0a, "", "42"}, // null
		{0x10, "feffffff", "-2"},
		{0x12, "ffffffffffffff7f", "9223372036854775807"},
		{0x12, "0000000000000080", "-9223372036854775808"},
		// Coefficients of more than 34 digits, in either layout.
		{0x13, "0000000064" + "8e8d37c087adbe09ed4130", "0"},
		{0x13, "0000000000000000000000000000106c", "0"},
		{0x13, "0100", ""},
		{0x10, "", ""},
		{0x02, "02000000310000", ""}, // string
		{0x03, "0500000000", ""},     // document
	} {
		data, err := hex.DecodeString(test.data)
		if err != nil {
			t.Fatal(err)
		}
		z := New(42, 0)
		err = z.UnmarshalBSONValue(test.typ, data)
		switch {
		case test.want == "":
			if err == nil || z.String() != "42" {
				t.Errorf("type %#x: got %s, %v, want an error", test.typ, z, err)
			}
		case err != nil || z.String() != test.want:
			t.Errorf("type %#x, %s: got %s, %v, want %s", test.typ, test.data, z, err, test.want)
		}
	}
}

func TestBSONCoefficientBoundary(t *testing.T) {
	for _, s := range []string{"-0.00", "18446744073709551614", "-18446744073709551615", "18446744073709551616"} {
		x, _ := new(Big).SetString(s)
		typ, data, err := x.MarshalBSONValue()
		if err != nil {
			t.Fatal(err)
		}
		var z Big
		if err := z.UnmarshalBSONValue(typ, data); err != nil || z.CmpTotal(x) != 0 {
			t.Fatalf("%s decoded as %v (%v)", s, &z, err)
		}
	}
}

func BenchmarkUnmarshalDecimal128(b *testing.B) {
	for _, tc := range []struct{ name, s string }{
		{"compact", "123.45"},
		{"wide", "1234567890123456789012345678901234"},
	} {
		x, _ := new(Big).SetString(tc.s)
		typ, data, err := x.MarshalBSONValue()
		if err != nil {
			b.Fatal(err)
		}
		b.Run(tc.name, func(b *testing.B) {
			var z Big
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if err := z.UnmarshalBSONValue(typ, data); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
