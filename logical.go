package decimal

import (
	"math"
	"strconv"
)

// And sets z to the digit-wise logical AND of x and y and returns z.
// Both operands must be unsigned finite decimals of exponent zero whose
// digits are all zero or one. Invalid operands signal InvalidOperation.
// Digits align on the right. Only the low c.Precision digits are kept,
// without rounding.
func (c Context) And(z, x, y *Big) *Big {
	if y == nil {
		return c.invalidOperand(z)
	}
	return c.logical(z, x, y, func(a, b byte) byte { return a & b })
}

// And sets z to the digit-wise logical AND of x and y. See Context.And.
func (z *Big) And(x, y *Big) *Big {
	return z.Context.And(z, x, y)
}

// Or sets z to the digit-wise logical OR of x and y and returns z.
// The operand and precision rules are the same as for And.
func (c Context) Or(z, x, y *Big) *Big {
	if y == nil {
		return c.invalidOperand(z)
	}
	return c.logical(z, x, y, func(a, b byte) byte { return a | b })
}

// Or sets z to the digit-wise logical OR of x and y. See Context.Or.
func (z *Big) Or(x, y *Big) *Big {
	return z.Context.Or(z, x, y)
}

// Xor sets z to the digit-wise exclusive OR of x and y and returns z.
// The operand and precision rules are the same as for And.
func (c Context) Xor(z, x, y *Big) *Big {
	if y == nil {
		return c.invalidOperand(z)
	}
	return c.logical(z, x, y, func(a, b byte) byte { return a ^ b })
}

// Xor sets z to the digit-wise exclusive OR of x and y. See Context.Xor.
func (z *Big) Xor(x, y *Big) *Big {
	return z.Context.Xor(z, x, y)
}

// Invert complements each digit of the logical operand x, including
// leading zeros up to the working precision, and returns z. The operand
// rules are the same as for And. Invert requires a finite precision.
func (c Context) Invert(z, x *Big) *Big {
	return c.logical(z, x, nil, func(a, _ byte) byte { return a ^ 1 })
}

// Invert sets z to the logical complement of x. See Context.Invert.
func (z *Big) Invert(x *Big) *Big {
	return z.Context.Invert(z, x)
}

// logicalDigits validates the entire coefficient, including any digits
// to the left of the working precision. A NaN is an invalid logical
// operand even when quiet, so its sign and payload are never propagated.
func logicalDigits(x *Big) string {
	if x == nil || x.form != finite || x.exp != 0 {
		return ""
	}
	var s string
	if x.isCompact() {
		s = strconv.FormatUint(x.compact, 10)
	} else {
		s = x.unscaled.Text(10)
	}
	for i := range s {
		if s[i] != '0' && s[i] != '1' {
			return ""
		}
	}
	return s
}

func (c Context) logical(z, x, y *Big, op func(a, b byte) byte) *Big {
	if z.invalidContext(c) {
		return z
	}
	a := logicalDigits(x)
	var b string
	if y != nil {
		b = logicalDigits(y)
	}
	if a == "" || (y != nil && b == "") {
		return c.OperatingMode.setNaN(z, InvalidOperation, qnan, 0)
	}

	n := c.precision()
	if y != nil {
		// Implicit leading zeros produce zero for all binary operations.
		n = min(n, max(len(a), len(b)))
	} else if n == UnlimitedPrecision {
		return c.OperatingMode.setNaN(z, InvalidContext, qnan, 0)
	} else if n > math.MaxInt32 {
		// Complementing the implicit leading zeros would require a
		// multi-gigabyte digit buffer even for a single input digit.
		return c.OperatingMode.setNaN(z, InsufficientStorage, qnan, 0)
	}

	var small [20]byte
	digits := small[:]
	if n > len(digits) {
		digits = make([]byte, n)
	}
	for i := 0; i < n; i++ {
		var u, v byte
		if i < len(a) {
			u = a[len(a)-1-i] - '0'
		}
		if i < len(b) {
			v = b[len(b)-1-i] - '0'
		}
		digits[n-1-i] = '0' + op(u, v)
	}
	if n <= len(small) {
		// Even twenty ones fit in a uint64.
		value, _ := strconv.ParseUint(string(digits[:n]), 10, 64)
		return z.SetUint64(value)
	}
	z.unscaled.SetString(string(digits), 10)
	return z.SetBigMantScale(&z.unscaled, 0)
}
