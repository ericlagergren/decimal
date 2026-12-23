// Package dpd converts the decimal32, decimal64 and decimal128 hex
// strings in decTest fixtures to and from decimal text. It performs
// no arithmetic or rounding. See https://speleotrove.com/decimal/dbspec.html.
package dpd

import (
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

type format struct {
	precision    int
	bias         int
	continuation int // bits after the two leading exponent bits
}

func layout(bits int) (format, error) {
	switch bits {
	case 32:
		return format{7, 101, 6}, nil
	case 64:
		return format{16, 398, 8}, nil
	case 128:
		return format{34, 6176, 12}, nil
	default:
		return format{}, fmt.Errorf("unsupported decimal width %d", bits)
	}
}

// A cursor visits fields from the sign bit down to the last declet.
// Hex in a decTest file is always most significant byte first.
type cursor struct {
	b   []byte
	pos int
}

func (c *cursor) read(n int) int {
	v := 0
	for ; n > 0; n-- {
		v = v<<1 | int(c.b[c.pos/8]>>(7-c.pos%8)&1)
		c.pos++
	}
	return v
}

func (c *cursor) write(n, v int) {
	for ; n > 0; n-- {
		c.b[c.pos/8] |= byte(v>>(n-1)&1) << (7 - c.pos%8)
		c.pos++
	}
}

// Decode returns a decimal literal for a hex string without a leading #.
// It accepts redundant declets and ignores reserved bits on special values.
func Decode(s string) (string, error) {
	f, err := layout(4 * len(s))
	if err != nil {
		return "", err
	}
	b, err := hex.DecodeString(s)
	if err != nil {
		return "", err
	}
	cur := cursor{b: b}
	sign := ""
	if cur.read(1) != 0 {
		sign = "-"
	}
	comb := cur.read(5)
	if comb == 30 {
		return sign + "Infinity", nil
	}
	tail := cur.read(f.continuation)
	var digits strings.Builder
	hi, lead := comb>>3, comb&7
	if comb >= 24 {
		hi, lead = comb>>1&3, 8+(comb&1)
	}
	if comb != 31 {
		digits.WriteByte('0' + byte(lead))
	}
	for cur.pos < len(b)*8 {
		group := unpack[cur.read(10)]
		digits.Write(group[:])
	}
	d := strings.TrimLeft(digits.String(), "0")
	if comb == 31 {
		if tail>>(f.continuation-1) != 0 {
			return sign + "sNaN" + d, nil
		}
		return sign + "NaN" + d, nil
	}
	if d == "" {
		d = "0"
	}
	exp := (hi<<f.continuation | tail) - f.bias
	return sign + d + "E" + strconv.Itoa(exp), nil
}

// Encode returns canonical hexadecimal DPD without a #. The input is
// decimal text in the form produced by Big.String. The exponent and
// coefficient must already be representable, even for zero.
func Encode(s string, bits int) (string, error) {
	return encode(s, bits, false)
}

// Convert converts a typed decTest literal to its concrete representation.
// It allows exact folding of large exponents, as in 64#1E+384.
func Convert(s string, bits int) (string, error) {
	raw, err := encode(s, bits, true)
	if err != nil {
		return "", err
	}
	return Decode(raw)
}

func encode(s string, bits int, fold bool) (string, error) {
	f, err := layout(bits)
	if err != nil {
		return "", err
	}
	cur := cursor{b: make([]byte, bits/8)}
	if strings.HasPrefix(s, "-") {
		cur.write(1, 1)
		s = s[1:]
	} else {
		cur.write(1, 0)
		s = strings.TrimPrefix(s, "+")
	}
	var digits string
	switch {
	case s == "Infinity":
		cur.write(5, 30)
		return hex.EncodeToString(cur.b), nil
	case strings.HasPrefix(s, "sNaN"), strings.HasPrefix(s, "NaN"):
		cur.write(5, 31)
		if s[0] == 's' {
			cur.write(f.continuation, 1<<(f.continuation-1))
			s = s[1:]
		} else {
			cur.write(f.continuation, 0)
		}
		digits = strings.TrimLeft(s[3:], "0")
	default:
		var exp int
		digits, exp, err = finite(s)
		if err != nil {
			return "", err
		}
		top := (3 << f.continuation) - 1 - f.bias
		if fold && exp > top {
			if digits != "0" {
				if exp-top > f.precision-len(digits) {
					return "", fmt.Errorf("coefficient too long for decimal%d", bits)
				}
				digits += strings.Repeat("0", exp-top)
			}
			exp = top
		}
		if len(digits) > f.precision || exp < -f.bias || exp > top {
			return "", fmt.Errorf("%s is not representable in decimal%d", s, bits)
		}
		exp += f.bias
		hi := exp >> f.continuation
		lead := 0
		if len(digits) == f.precision {
			lead = int(digits[0] - '0')
			digits = digits[1:]
		}
		if lead < 8 {
			cur.write(5, hi<<3|lead)
		} else {
			cur.write(5, 24|hi<<1|lead&1)
		}
		cur.write(f.continuation, exp)
	}
	if len(digits) > f.precision-1 {
		return "", fmt.Errorf("payload too long for decimal%d", bits)
	}
	digits = strings.Repeat("0", f.precision-1-len(digits)) + digits
	for i := 0; i < len(digits); i += 3 {
		a, b, c := digits[i]-'0', digits[i+1]-'0', digits[i+2]-'0'
		if a > 9 || b > 9 || c > 9 {
			return "", fmt.Errorf("invalid digit in %q", digits)
		}
		cur.write(10, pack(int(a), int(b), int(c)))
	}
	return hex.EncodeToString(cur.b), nil
}

// finite keeps the quantum of the input, including trailing zeros.
func finite(s string) (string, int, error) {
	var exp int64
	if i := strings.IndexAny(s, "Ee"); i >= 0 {
		e, err := strconv.ParseInt(s[i+1:], 10, 32)
		if err != nil {
			return "", 0, err
		}
		exp = e
		s = s[:i]
	}
	if i := strings.IndexByte(s, '.'); i >= 0 {
		places := len(s) - 1 - i
		exp -= int64(places)
		s = s[:i] + s[i+1:]
	}
	if len(s) == 0 || strings.Trim(s, "0123456789") != "" {
		return "", 0, fmt.Errorf("invalid coefficient %q", s)
	}
	s = strings.TrimLeft(s, "0")
	if s == "" {
		s = "0"
	}
	if int64(int(exp)) != exp {
		return "", 0, fmt.Errorf("decimal exponent out of range")
	}
	return s, int(exp), nil
}

// CopySign replaces just the sign of a concrete encoding, preserving
// redundant declets and unused bits in infinities and NaNs.
func CopySign(s string, negative bool) (string, error) {
	if _, err := layout(4 * len(s)); err != nil {
		return "", err
	}
	b, err := hex.DecodeString(s)
	if err != nil {
		return "", err
	}
	b[0] &= 0x7f
	if negative {
		b[0] |= 0x80
	}
	return hex.EncodeToString(b), nil
}
