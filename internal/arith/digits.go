package arith

import "math/big"

// digitChunk is the number of digits that SetDigits leaves to math/big.
const digitChunk = 2500

// SetDigits sets z to the integer with the given decimal digits and returns z.
//
// The time that big.Int.SetString takes is quadratic in the number of digits.
// SetDigits converts chunks of the input and then joins neighbors, so that
// most of the work is done by big.Int.Mul, which is faster for large values.
func SetDigits(z *big.Int, digits []byte) *big.Int {
	if len(digits) <= digitChunk {
		z.SetString(string(digits), 10)
		return z
	}

	// The least significant chunk comes first. Only the last can be short.
	var parts []*big.Int
	for end := len(digits); end > 0; end -= digitChunk {
		start := end - digitChunk
		if start < 0 {
			start = 0
		}
		v, _ := new(big.Int).SetString(string(digits[start:end]), 10)
		parts = append(parts, v)
	}

	// Every part but the last represents digits below pow.
	pow := new(big.Int).Exp(big.NewInt(10), big.NewInt(digitChunk), nil)
	for {
		n := 0
		for i := 0; i < len(parts); i += 2 {
			v := parts[i]
			if i+1 < len(parts) {
				hi := parts[i+1]
				v.Add(v, hi.Mul(hi, pow))
			}
			parts[n] = v
			n++
		}
		if parts = parts[:n]; n == 1 {
			return z.Set(parts[0])
		}
		pow.Mul(pow, pow)
	}
}
