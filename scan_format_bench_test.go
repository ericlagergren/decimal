package decimal

import (
	"fmt"
	"strings"
	"testing"
)

// Zeros are written in chunks. Check lengths around the chunk size.
func TestFormatZeroRuns(t *testing.T) {
	for n := 0; n <= 200; n++ {
		if got, want := fmt.Sprintf("%f", New(7, -n)), "7"+strings.Repeat("0", n); got != want {
			t.Errorf("7E+%d: got %s, want %s", n, got, want)
		}
		if got, want := fmt.Sprintf("%.*f", n+1, New(7, n+1)), "0."+strings.Repeat("0", n)+"7"; got != want {
			t.Errorf("7E-%d: got %s, want %s", n+1, got, want)
		}
	}
}

func BenchmarkScanFormat(b *testing.B) {
	for _, s := range []string{
		"1.23", "123456789.987654321E+123", "1234567890123456789012345678901234567890.5",
	} {
		x, _ := new(Big).SetString(s)
		text := []byte(s)
		b.Run(fmt.Sprintf("SetString/%d", len(s)), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				var z Big
				z.SetString(s)
			}
		})
		b.Run(fmt.Sprintf("UnmarshalText/%d", len(s)), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				var z Big
				z.UnmarshalText(text)
			}
		})
		b.Run(fmt.Sprintf("String/%d", len(s)), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				_ = x.String()
			}
		})
	}
	for _, x := range []*Big{New(7, 100), New(7, -100)} {
		b.Run(fmt.Sprintf("Sprintf/%s", x), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				_ = fmt.Sprintf("%.100f", x)
			}
		})
	}
}
