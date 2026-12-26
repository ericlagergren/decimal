// Package postgres provides a simple wrapper around a decimal.Big type, allowing
// it to be used in PostgreSQL queries. It ensures the decimal fits inside the
// limits of the DECIMAL type.
package postgres

import (
	"database/sql/driver"
	"errors"
	"fmt"

	"github.com/ericlagergren/decimal/v4"
)

const (
	MaxIntegralDigits   = 131072 // max digits before the decimal point
	MaxFractionalDigits = 16383  // max digits after the decimal point
)

// LengthError is returned from Decimal.Value when either its integral (digits
// before the decimal point) or fractional (digits after the decimal point)
// parts are too long for PostgresSQL.
type LengthError struct {
	Part string // "integral" or "fractional"
	N    int    // length of invalid part
	max  int
}

func (e LengthError) Error() string {
	return fmt.Sprintf("%s (%d digits) is too long (%d max)", e.Part, e.N, e.max)
}

// Decimal is a PostgreSQL DECIMAL. Its zero value is valid for use with both
// Value and Scan.
type Decimal struct {
	V     *decimal.Big
	Round bool // round excess fractional digits when calling Value
	Zero  bool // return "0" if V == nil
}

// Value implements driver.Valuer. A nil Decimal is NULL.
func (d *Decimal) Value() (driver.Value, error) {
	if d == nil {
		return nil, nil
	}
	if d.V == nil {
		if d.Zero {
			return "0", nil
		}
		return nil, nil
	}
	v := d.V
	if v.IsNaN(0) {
		return "NaN", nil
	}
	if v.IsInf(0) {
		return nil, errors.New("Decimal.Value: DECIMAL does not accept Infinities")
	}

	if s := v.Scale(); s < 0 && s == -s {
		// The scale of an exponent of MinInt overflows. The nearest scale
		// that fits lies just as far beyond the limits.
		v = new(decimal.Big).Copy(v).SetScale(int(^uint(0) >> 1))
	}

	if err := checkIntegral(v); err != nil {
		return nil, err
	}
	if d.Round && v.Scale() > MaxFractionalDigits {
		// Leave space for a carry even when both parts are at their limits.
		ctx := decimal.Context{
			Precision:    MaxIntegralDigits + MaxFractionalDigits + 1,
			RoundingMode: v.Context.RoundingMode,
		}
		v = new(decimal.Big).Copy(v)
		if v.Scale()-MaxFractionalDigits > v.Precision() {
			// All significant digits lie beyond the rounding digit. Keep
			// that digit zero without constructing an enormous power of ten.
			v.SetScale(MaxFractionalDigits + v.Precision() + 1)
		}
		ctx.Quantize(v, MaxFractionalDigits)
		if !v.IsFinite() {
			return nil, fmt.Errorf("Decimal.Value: rounding failed: %w", v.Context.Conditions)
		}
		if err := checkIntegral(v); err != nil {
			return nil, err
		}
	}
	if v.Scale() > MaxFractionalDigits {
		return nil, &LengthError{Part: "fractional", N: v.Scale(), max: MaxFractionalDigits}
	}
	return v.String(), nil
}

func checkIntegral(v *decimal.Big) error {
	if v.Scale() < v.Precision()-MaxIntegralDigits {
		n := v.Precision() - v.Scale()
		if n < 0 { // The length itself overflows int.
			n = int(^uint(0) >> 1)
		}
		return &LengthError{Part: "integral", N: n, max: MaxIntegralDigits}
	}
	return nil
}

// Scan implements sql.Scanner. SQL NULL and invalid decimal syntax return
// errors and leave the destination unchanged.
func (d *Decimal) Scan(val interface{}) error {
	if d == nil {
		return errors.New("Decimal.Scan: nil receiver")
	}
	// ConversionSyntax is sticky, so check a fresh value before updating d.V.
	var v decimal.Big
	switch t := val.(type) {
	case string:
		if _, ok := v.SetString(t); !ok {
			return fmt.Errorf("Decimal.Scan: invalid syntax: %q", t)
		}
	case []byte:
		if err := v.UnmarshalText(t); err != nil {
			return err
		}
	default:
		return fmt.Errorf("Decimal.Scan: unknown value: %#v", val)
	}
	if v.Context.Conditions != 0 {
		return fmt.Errorf("Decimal.Scan: %w", v.Context.Conditions)
	}
	if d.V == nil {
		d.V = &v
	} else {
		d.V.Copy(&v)
	}
	return nil
}
