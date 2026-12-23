package decimal

import (
	"math/big"
	"testing"
)

// roundRat rounds a finite rational to p significant decimal digits. The
// inputs here are well within the exponent limits. Keep the reference
// independent of Big, including the choice of which neighbor wins a tie.
func roundRat(x *big.Rat, p int, mode RoundingMode) *big.Rat {
	if x.Sign() == 0 {
		return new(big.Rat)
	}

	// Express |x| in units of the last retained decimal place.
	ten := big.NewRat(10, 1)
	unit := big.NewRat(1, 1)
	units := new(big.Rat).Abs(x)
	upper := new(big.Rat).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(p)), nil))
	lower := new(big.Rat).Quo(upper, ten)
	for units.Cmp(upper) >= 0 {
		units.Quo(units, ten)
		unit.Mul(unit, ten)
	}
	for units.Cmp(lower) < 0 {
		units.Mul(units, ten)
		unit.Quo(unit, ten)
	}

	q, rem := new(big.Int).QuoRem(units.Num(), units.Denom(), new(big.Int))
	if rem.Sign() != 0 {
		half := rem.Lsh(rem, 1).Cmp(units.Denom())
		var up bool
		switch mode {
		case Round05Up:
			digit := new(big.Int).Mod(q, big.NewInt(10)).Uint64()
			up = digit == 0 || digit == 5
		case ToZero:
			up = false
		case AwayFromZero:
			up = true
		case ToNegativeInf:
			up = x.Sign() < 0
		case ToPositiveInf:
			up = x.Sign() > 0
		case ToNearestEven:
			up = half > 0 || half == 0 && q.Bit(0) != 0
		case ToNearestAway:
			up = half >= 0
		case ToNearestTowardZero:
			up = half > 0
		default:
			panic("unsupported rounding mode")
		}
		if up {
			q.Add(q, big.NewInt(1))
		}
	}
	if x.Sign() < 0 {
		q.Neg(q)
	}
	return unit.Mul(unit, new(big.Rat).SetInt(q))
}

func TestArithmeticAgainstRat(t *testing.T) {
	// Include exact half units with even and odd last digits, nearby
	// non-ties, carries, cancellation, and coefficients on either side
	// of the uint64 sentinel used for inflated decimals.
	pairs := [][2]string{
		{"1", "8"}, {"3", "8"}, {"9.995", "1"}, {"1.005", "1"},
		{"1.00500000000000000001", "1"}, {"1.00499999999999999999", "1"},
		{"0.99999999999999999999", "1"}, {"2.40", "2.40"},
		{"18446744073709551614", "3"}, {"18446744073709551615", "7"},
		{"18446744073709551616", "18446744073709551614"},
		{"30000000000000000001", "1"}, {"1", "30000000000000000001"},
		{"12345678901234567890.123", "0.000987654321098765432109"},
	}
	for _, op := range []ratOperation{
		{"Add", Context.Add, (*big.Rat).Add},
		{"Sub", Context.Sub, (*big.Rat).Sub},
		{"Mul", Context.Mul, (*big.Rat).Mul},
		{"Quo", Context.Quo, (*big.Rat).Quo},
	} {
		t.Run(op.name, func(t *testing.T) {
			for _, pair := range pairs {
				for _, signs := range [][2]string{{"", ""}, {"-", ""}, {"", "-"}, {"-", "-"}} {
					op.checkPair(t, signs[0]+pair[0], signs[1]+pair[1])
				}
			}
		})
	}
}

type ratOperation struct {
	name     string
	decimal  func(Context, *Big, *Big, *Big) *Big
	rational func(*big.Rat, *big.Rat, *big.Rat) *big.Rat
}

func (op ratOperation) checkPair(t *testing.T, a, b string) {
	rx, okX := new(big.Rat).SetString(a)
	ry, okY := new(big.Rat).SetString(b)
	x, decX := new(Big).SetString(a)
	y, decY := new(Big).SetString(b)
	if !okX || !okY || !decX || !decY {
		t.Fatalf("invalid operands %q, %q", a, b)
	}
	exact := op.rational(new(big.Rat), rx, ry)
	modes := []RoundingMode{
		ToNearestEven, ToNearestAway, ToNearestTowardZero,
		ToNegativeInf, ToPositiveInf, ToZero, AwayFromZero, Round05Up,
	}
	for _, p := range []int{1, 2, 3, 7, 16, 19, 20, 34} {
		for _, m := range modes {
			c := Context{Precision: p, RoundingMode: m}
			want := roundRat(exact, p, m)
			inexact := want.Cmp(exact) != 0
			fresh := new(Big)
			for i, dest := range []string{"fresh", "x", "y"} {
				left, right := new(Big).Copy(x), new(Big).Copy(y)
				z := []*Big{fresh, left, right}[i]
				op.decimal(c, z, left, right)
				// Dropping trailing zeros can signal Rounded on exact results.
				flags := z.Context.Conditions
				if !z.IsFinite() || z.Precision() > p || z.Rat(nil).Cmp(want) != 0 ||
					!inexact && flags&^Rounded != 0 || inexact && flags != Inexact|Rounded {
					t.Fatalf("%s(%s, %s) p=%d %s dest=%s: got %s (%s), want %s (inexact=%t)",
						op.name, a, b, p, m, dest, z, flags, want.RatString(), inexact)
				}
				// A rational cannot distinguish signed zeros or trailing zeros.
				// Check those representations against the fresh result too.
				if i != 0 && (z.Signbit() != fresh.Signbit() || z.Scale() != fresh.Scale() || flags != fresh.Context.Conditions) {
					t.Fatalf("%s(%s, %s) p=%d %s dest=%s: got %s (%s), fresh %s (%s)",
						op.name, a, b, p, m, dest, z, flags, fresh, fresh.Context.Conditions)
				}
			}
		}
	}
}
