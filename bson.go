package decimal

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/big"
	"strconv"

	"github.com/ericlagergren/decimal/v4/internal/arith"
)

// BSON types, from https://bsonspec.org/spec.html.
const (
	bsonDouble     = 0x01
	bsonNull       = 0x0A
	bsonInt32      = 0x10
	bsonInt64      = 0x12
	bsonDecimal128 = 0x13
)

// A finite Decimal128 is a 113-bit integer coefficient of at most 34 digits
// and a biased exponent, below the sign bit.
const (
	d128Digits  = 34
	d128MinExp  = -6176
	d128MaxExp  = 6111
	d128ExpBits = 49 // position in the high word

	d128Inf = 0x78 << 56
	d128NaN = 0x7C << 56
)

// MarshalBSONValue implements the ValueMarshaler interface of version 2 of the
// MongoDB driver. It encodes x as a Decimal128.
//
// A Decimal128 has at most 34 digits and an exponent in [-6176, 6111]. If x
// cannot be represented exactly, MarshalBSONValue returns an error rather than
// rounding. Trailing zeros may be added or removed to make x fit. A NaN loses
// its sign, payload and signal.
//
// Its receiver is a value for the same reason as MarshalText's. The driver
// encodes a nil *Big itself, but calling MarshalBSONValue on one panics.
// So does encoding a type that embeds a nil *Big, unless it has a
// MarshalBSONValue of its own.
func (v Big) MarshalBSONValue() (typ byte, data []byte, err error) {
	x := &v
	if debug {
		x.validate()
	}

	var hi, lo uint64
	switch {
	case x.IsNaN(0):
		hi = d128NaN
	case x.IsInf(0):
		hi = d128Inf
	default:
		if x.exp < d128MinExp || x.exp > d128MaxExp || x.Precision() > d128Digits {
			if x = fitDecimal128(x); x == nil {
				return 0, nil, fmt.Errorf("decimal: %s does not fit in a BSON Decimal128", briefly(&v))
			}
		}
		if x.isCompact() {
			lo = x.compact
		} else {
			var word big.Int
			lo = word.And(&x.unscaled, word.SetUint64(math.MaxUint64)).Uint64()
			hi = word.Rsh(&x.unscaled, 64).Uint64()
		}
		hi |= uint64(x.exp-d128MinExp) << d128ExpBits
	}
	if v.Signbit() && !v.IsNaN(0) {
		hi |= 1 << 63
	}

	data = make([]byte, 16)
	binary.LittleEndian.PutUint64(data, lo)
	binary.LittleEndian.PutUint64(data[8:], hi)
	return bsonDecimal128, data, nil
}

// fitDecimal128 returns a copy of the finite x with the same value whose
// coefficient and exponent fit in a Decimal128, or nil if there is none.
func fitDecimal128(x *Big) *Big {
	z := new(Big)
	if x.isZero() {
		return z.setZero(x.form&signbit, max(d128MinExp, min(d128MaxExp, x.exp)))
	}
	// Check the magnitude first so as not to expand an enormous exponent.
	if adj := x.adjusted(); adj < d128MinExp || adj > d128MaxExp+d128Digits-1 {
		return nil
	}

	// Move the exponent toward the range, and drop digits only if they are
	// zeros.
	exp := min(x.exp, d128MaxExp)
	exp = max(exp, d128MinExp)
	exp = max(exp, x.exp+x.Precision()-d128Digits)
	ctx := Context{Precision: UnlimitedPrecision}
	ctx.Quantize(z.Copy(x), -exp)
	if z.Context = (Context{}); z.Cmp(x) != 0 || z.exp > d128MaxExp || z.Precision() > d128Digits {
		return nil
	}
	return z
}

// briefly formats x for an error message.
func briefly(x *Big) string {
	if x.Precision() <= 50 {
		return x.String()
	}
	return fmt.Sprintf("a number with %d digits", x.Precision())
}

// UnmarshalBSONValue implements the ValueUnmarshaler interface of version 2 of
// the MongoDB driver. It accepts a Decimal128, an integer or a double. A
// double becomes the shortest decimal that identifies it, such as 0.1. Null
// leaves z unchanged. Invalid input returns an error without changing z.
func (z *Big) UnmarshalBSONValue(typ byte, data []byte) error {
	size := map[byte]int{
		bsonDouble: 8, bsonNull: 0, bsonInt32: 4, bsonInt64: 8, bsonDecimal128: 16,
	}
	if n, ok := size[typ]; !ok {
		return fmt.Errorf("decimal: cannot decode BSON type %#02x", typ)
	} else if len(data) != n {
		return fmt.Errorf("decimal: BSON type %#02x has %d bytes, want %d", typ, len(data), n)
	}

	var v Big
	switch typ {
	case bsonNull:
		return nil
	case bsonInt32:
		v.SetMantScale(int64(int32(binary.LittleEndian.Uint32(data))), 0)
	case bsonInt64:
		v.SetMantScale(int64(binary.LittleEndian.Uint64(data)), 0)
	case bsonDouble:
		f := math.Float64frombits(binary.LittleEndian.Uint64(data))
		if math.IsNaN(f) {
			v.SetNaN(false)
		} else {
			v.SetString(strconv.FormatFloat(f, 'g', -1, 64))
		}
	case bsonDecimal128:
		v.setDecimal128(binary.LittleEndian.Uint64(data[8:]), binary.LittleEndian.Uint64(data))
	}
	z.Copy(&v)
	return nil
}

// setDecimal128 sets z to the Decimal128 with the given high and low words.
func (z *Big) setDecimal128(hi, lo uint64) {
	neg := hi>>63 != 0
	switch {
	case hi&d128NaN == d128NaN:
		z.SetNaN(false)
		return
	case hi&d128NaN == d128Inf:
		z.SetInf(neg)
		return
	}

	exp := int(hi >> d128ExpBits & (1<<14 - 1))
	upper := hi & (1<<d128ExpBits - 1)
	if hi>>61&3 == 3 {
		// The other layout always encodes a noncanonical coefficient.
		exp = int(hi >> (d128ExpBits - 2) & (1<<14 - 1))
		upper, lo = 0, 0
	}
	if upper == 0 {
		z.SetUint64(lo).SetScale(-(exp + d128MinExp)).SetSignbit(neg)
		return
	}
	mant := new(big.Int).SetUint64(upper)
	mant.Lsh(mant, 64).Or(mant, new(big.Int).SetUint64(lo))
	// A coefficient of more than 34 digits is not canonical and means zero.
	if mant.Cmp(arith.BigPow10(d128Digits)) >= 0 {
		mant.SetInt64(0)
	}
	z.SetBigMantScale(mant, -(exp + d128MinExp)).SetSignbit(neg)
}
