package decimal

import (
	"database/sql/driver"
	"fmt"
	"math/big"
)

// Value implements driver.Valuer. It returns nil if x is nil and otherwise a
// string, which NUMERIC and DECIMAL columns accept.
func (x *Big) Value() (driver.Value, error) {
	switch {
	case x == nil:
		return nil, nil
	case x.IsNaN(0):
		// Databases have no signaling NaNs, signs or payloads.
		return "NaN", nil
	case x.IsInf(+1):
		return "Infinity", nil
	case x.IsInf(-1):
		return "-Infinity", nil
	}
	return x.String(), nil
}

// Compose sets z to a value in the parts that database/sql uses for a decimal
// from a driver. The form is 0 for finite, 1 for infinite and 2 for NaN. A
// finite value is coefficient * 10**exponent, where coefficient is a
// big-endian integer. An empty coefficient is zero.
//
// There is no Decompose method. With one, database/sql would pass a Big to the
// driver as it is instead of calling Value, and few drivers accept that.
func (z *Big) Compose(form byte, negative bool, coefficient []byte, exponent int32) error {
	switch form {
	default:
		return fmt.Errorf("unknown form: %v", form)
	case 0:
		// Finite form below.
	case 1:
		z.SetInf(negative)
		return nil
	case 2:
		z.SetNaN(false).SetSignbit(negative)
		return nil
	}
	// Composition is exact regardless of the receiver's arithmetic context.
	// Set the exponent directly to avoid negating MinInt32 on 32-bit hosts.
	var mant big.Int
	z.SetBigMantScale(mant.SetBytes(coefficient), 0)
	z.exp = int(exponent)
	z.SetSignbit(negative)
	return nil
}
