package dpd

import (
	"strings"
	"testing"
)

func TestDeclets(t *testing.T) {
	// Every possible bit pattern must decode, including all 24
	// redundant patterns. Only the high two bits can be redundant.
	aliases := 0
	for raw, digits := range unpack {
		for _, d := range digits {
			if d < '0' || d > '9' {
				t.Fatalf("%010b decoded to %q", raw, digits)
			}
		}
		code := pack(int(digits[0]-'0'), int(digits[1]-'0'), int(digits[2]-'0'))
		if code == raw {
			continue
		}
		aliases++
		if raw&255 != code || digits[0] < '8' || digits[1] < '8' || digits[2] < '8' {
			t.Errorf("%010b decoded to %s, re-encoded as %010b", raw, digits, code)
		}
	}
	if aliases != 24 {
		t.Fatalf("%d redundant encodings", aliases)
	}
}

func TestInterchange(t *testing.T) {
	// Examples from the General Decimal Arithmetic 2.62 interchange
	// files. Check each direction against the example independently.
	for _, tc := range []struct{ raw, literal, decoded string }{
		{"a23003d0", "-7.50", "-750E-2"},
		{"a2300000000003d0", "-7.50", "-750E-2"},
		{"a20780000000000000000000000003d0", "-7.50", "-750E-2"},
		{"2654d2e7", "1234567", "1234567E0"},
		{"263934b9c1e28e56", "1234567890123456", "1234567890123456E0"},
		{"2608134b9c1e28e56f3c127177823534", "1234567890123456789012345678901234", "1234567890123456789012345678901234E0"},
		{"77f3fcff", "9.999999E+96", "9999999E90"},
		{"77fcff3fcff3fcff", "9.999999999999999E+384", "9999999999999999E369"},
		{"77ffcff3fcff3fcff3fcff3fcff3fcff", "9.999999999999999999999999999999999E+6144", "9999999999999999999999999999999999E6111"},
		{"80000000", "-0E-101", "-0E-101"},
		{"0000000000000001", "1E-398", "1E-398"},
		{"80000000000000000000000000000000", "-0E-6176", "-0E-6176"},
		{"f8000000", "-Infinity", "-Infinity"},
		{"7c03dff7fdff7fdf", "NaN799799799799799", "NaN799799799799799"},
		{"fe000ff3fcff3fcff3fcff3fcff3fcff", "-sNaN999999999999999999999999999999999", "-sNaN999999999999999999999999999999999"},
	} {
		got, err := Encode(tc.literal, len(tc.raw)*4)
		if err != nil || got != tc.raw {
			t.Errorf("Encode(%s) = %s, %v, want %s", tc.literal, got, err, tc.raw)
		}
		got, err = Decode(strings.ToUpper(tc.raw))
		if err != nil || got != tc.decoded {
			t.Errorf("Decode(%s) = %s, %v, want %s", tc.raw, got, err, tc.decoded)
		}
	}
}

func TestConcreteFormats(t *testing.T) {
	for _, tc := range []struct {
		bits int
		want string
	}{
		{64, "1000000000000000E369"}, {128, "1E384"},
	} {
		got, err := Convert("1E+384", tc.bits)
		if err != nil || got != tc.want {
			t.Errorf("decimal%d: got %s, %v", tc.bits, got, err)
		}
	}
	for _, s := range []string{"", "1.2.3", "--1", "E3", "1E", "NaNa", "sNaN1234567", "1E-102", "1E91", "12345678", "0E+96"} {
		if _, err := Encode(s, 32); err == nil {
			t.Errorf("encoded invalid decimal32 %q", s)
		}
	}
	for _, s := range []string{"", "1234", "zzzzzzzz", "123456789"} {
		if _, err := Decode(s); err == nil {
			t.Errorf("decoded invalid hex %q", s)
		}
	}
	if _, err := Convert("1E+97", 32); err == nil {
		t.Error("accepted overflow")
	}
}

func TestRedundantFields(t *testing.T) {
	for _, tc := range []struct{ raw, canonical string }{
		{"77ffff3fcff3fcff", "77fcff3fcff3fcff"},
		{"7b7b7b7b7b7b7b7b", "7800000000000000"},
		{"7fffffffffffffff", "7e00ff3fcff3fcff"},
	} {
		decimal, err := Decode(tc.raw)
		if err != nil {
			t.Fatal(err)
		}
		got, err := Encode(decimal, 64)
		if err != nil || got != tc.canonical {
			t.Errorf("%s became %s, %v", tc.raw, got, err)
		}
		got, err = CopySign(tc.raw, true)
		if err != nil || got != "f"+tc.raw[1:] {
			t.Errorf("copy changed %s to %s, %v", tc.raw, got, err)
		}
	}
}
