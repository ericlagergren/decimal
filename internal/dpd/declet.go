package dpd

// A declet carries three decimal digits in ten bits. The patterns
// below follow the eight cases in Cowlishaw's Densely Packed Decimal
// encoding table, https://speleotrove.com/decimal/DPDecimal.html.
func pack(a, b, c int) int {
	// The low bit of each digit always has the same position. The two
	// middle bits of a small digit can occupy a large digit's slots.
	low := (a&1)<<7 | (b&1)<<4 | c&1
	switch {
	case a < 8 && b < 8 && c < 8:
		return low | (a&6)<<7 | (b&6)<<4 | c&6
	case a < 8 && b < 8:
		return low | (a&6)<<7 | (b&6)<<4 | 0x08
	case a < 8 && c < 8:
		return low | (a&6)<<7 | (c&6)<<4 | 0x0a
	case b < 8 && c < 8:
		return low | (c&6)<<7 | (b&6)<<4 | 0x0c
	case c < 8:
		return low | (c&6)<<7 | 0x0e
	case b < 8:
		return low | (b&6)<<7 | 0x2e
	case a < 8:
		return low | (a&6)<<7 | 0x4e
	default:
		return low | 0x6e
	}
}

// When all three digits are 8 or 9, the upper two bits are ignored
// on input and always clear on output. This accounts for the 24 extra
// encodings among the 1024 possible declets.
var unpack = func() [1024][3]byte {
	var table [1024][3]byte
	for n := 0; n < 1000; n++ {
		a, b, c := n/100, n/10%10, n%10
		code := pack(a, b, c)
		digits := [3]byte{'0' + byte(a), '0' + byte(b), '0' + byte(c)}
		table[code] = digits
		if a >= 8 && b >= 8 && c >= 8 {
			for i := 1; i < 4; i++ {
				table[code|i<<8] = digits
			}
		}
	}
	return table
}()
