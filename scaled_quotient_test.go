package decimal

import (
	"math/big"
	"testing"
)

func TestScaledQuotientAgainstRat(t *testing.T) {
	op := ratOperation{"Quo", Context.Quo, (*big.Rat).Quo}
	for _, pair := range [][2]string{
		{"1234567890123456", "9876543210987654"},
		{"1", "18446744073709551614"}, // shift up to 38 for compact results
		{"18446744073709551614", "18446744073709551613"},
		{"123.45", "123.456789"},
		{"3689348814741910323", "2"}, // 20-digit coefficient at the sentinel
		{"99999999999999995", "10000000000000000"},
		{"1234567890123456", "9007199254740992"},
	} {
		for _, sign := range [][2]string{{"", ""}, {"-", ""}, {"", "-"}, {"-", "-"}} {
			op.checkPair(t, sign[0]+pair[0], sign[1]+pair[1])
		}
	}
}

func TestScaledQuotientExact(t *testing.T) {
	for _, tc := range []struct{ x, y, want string }{
		{"1234567890123456.00", "1234567890123456", "1.00"},
		{"-1", "1048576", "-9.5367431640625E-7"},
		{"4503599627370496", "-2251799813685248", "-2"},
	} {
		for i := 0; i < 3; i++ {
			x, _ := new(Big).SetString(tc.x)
			y, _ := new(Big).SetString(tc.y)
			z := []*Big{new(Big), x, y}[i]
			z.Context.Conditions = Clamped
			Context64.Quo(z, x, y)
			if z.String() != tc.want || z.Context.Conditions != Clamped {
				t.Errorf("%s / %s dest %d = %s (%s), want %s with only prior flags", tc.x, tc.y, i, z, z.Context.Conditions, tc.want)
			}
		}
	}
}

func BenchmarkScaledQuotient(b *testing.B) {
	for _, tc := range []struct {
		name, x, y string
		p          int
	}{
		{"compact", "123.45", "67.89", 16},
		{"mixedScale", "123.45", "123.456789", 16},
		{"full16", "1234567890123456", "9876543210987654", 16},
		{"shift38", "1", "18446744073709551614", 19},
		{"exact", "1234567890123456.00", "1234567890123456", 16},
		{"fallback", "123.45", "67.89", 34},
	} {
		b.Run(tc.name, func(b *testing.B) {
			x, _ := new(Big).SetString(tc.x)
			y, _ := new(Big).SetString(tc.y)
			c := Context{Precision: tc.p}
			var z Big
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				c.Quo(&z, x, y)
			}
		})
	}
}
