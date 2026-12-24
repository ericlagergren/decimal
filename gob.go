package decimal

import (
	"errors"
	"fmt"
)

// gobVersion is the first byte of an encoded Big. The rest is its text.
const gobVersion = 1

// GobEncode implements gob.GobEncoder. Like the text and JSON encodings, it
// holds the value of x and not its Context.
//
// As with math/big's types, gob can only encode a Big that is not a pointer if
// it is addressable. Pass gob a pointer to a struct that has such a field.
func (x *Big) GobEncode() ([]byte, error) {
	if x == nil {
		return nil, nil
	}
	v := *x
	v.Context = Context{} // Go mode omits the sign of a NaN.
	text, err := v.MarshalText()
	if err != nil {
		return nil, err
	}
	return append([]byte{gobVersion}, text...), nil
}

// GobDecode implements gob.GobDecoder. It keeps z's Context. Invalid input
// returns an error without changing z.
func (z *Big) GobDecode(data []byte) error {
	if z == nil {
		// A type that embeds a nil *Big reaches this method, but has no
		// Big to store a value in. It can only stay nil.
		if len(data) == 0 {
			return nil
		}
		return errors.New("decimal: GobDecode of a nil *Big")
	}
	if len(data) == 0 {
		// The other side sent a nil *Big.
		z.Copy(new(Big))
		return nil
	}
	if data[0] != gobVersion {
		return fmt.Errorf("decimal: unknown Big encoding version %d", data[0])
	}
	v, ok := new(Big).SetString(string(data[1:]))
	if !ok {
		return ConversionSyntax
	}
	if v.Context.Conditions != 0 {
		return v.Context.Conditions
	}
	z.Copy(v)
	return nil
}
