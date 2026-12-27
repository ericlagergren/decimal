package arith

import (
	"math/big"
	"math/bits"
	"strconv"
)

const (
	// partDigits is the most digits that always fit in a uint64.
	partDigits = 19

	// maxAppendWords is the size of the largest integer that AppendBig
	// converts itself. Dividing by one word at a time is quadratic, so
	// math/big's recursive conversion eventually wins.
	maxAppendWords = 32
)

const digitPairs = "" +
	"00010203040506070809" +
	"10111213141516171819" +
	"20212223242526272829" +
	"30313233343536373839" +
	"40414243444546474849" +
	"50515253545556575859" +
	"60616263646566676869" +
	"70717273747576777879" +
	"80818283848586878889" +
	"90919293949596979899"

// AppendBig appends the decimal digits of x, which is not negative, to b.
// Unlike x.Append it does not allocate if x is small and b has enough room.
func AppendBig(b []byte, x *big.Int) []byte {
	words := x.Bits()
	if bits.UintSize != 64 || len(words) == 0 || len(words) > maxAppendWords {
		if len(b) == 0 {
			// This never fails, and unlike Append it does not copy the
			// digits once more.
			text, _ := x.MarshalText()
			return text
		}
		return x.Append(b, 10)
	}

	// Split x into base 10**19 digits, starting with the least significant.
	// A word holds more than 19 digits, so that there can be more parts than
	// words, but less than 19.3 of them.
	var (
		q     [maxAppendWords]big.Word
		parts [maxAppendWords + 2]uint64
		n     int
	)
	for m := copy(q[:], words); m > 0; n++ {
		var r uint64
		for i := m - 1; i >= 0; i-- {
			var d uint64
			d, r = bits.Div64(r, uint64(q[i]), 1e19)
			q[i] = big.Word(d)
		}
		parts[n] = r
		if q[m-1] == 0 {
			m--
		}
	}

	if size := len(b) + n*partDigits; size > cap(b) {
		b = append(make([]byte, 0, size), b...)
	}
	n--
	b = strconv.AppendUint(b, parts[n], 10)
	for n--; n >= 0; n-- {
		b = append(b, "0000000000000000000"...)
		putDigits(b[len(b)-partDigits:], parts[n])
	}
	return b
}

// putDigits sets the 19 bytes of b to the digits of x < 10**19.
func putDigits(b []byte, x uint64) {
	_ = b[partDigits-1]
	hi := x / 1e10
	lo := x - hi*1e10
	b[0] = '0' + byte(hi/1e8)
	put8(b[1:9], uint32(hi%1e8))
	put2(b[9:11], uint32(lo/1e8))
	put8(b[11:19], uint32(lo%1e8))
}

func put8(b []byte, x uint32) {
	_ = b[7]
	hi, lo := x/1e4, x%1e4
	put2(b[0:2], hi/100)
	put2(b[2:4], hi%100)
	put2(b[4:6], lo/100)
	put2(b[6:8], lo%100)
}

func put2(b []byte, x uint32) {
	_ = b[1]
	b[0] = digitPairs[2*x]
	b[1] = digitPairs[2*x+1]
}
