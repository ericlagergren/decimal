package dectest

import . "github.com/ericlagergren/decimal/v4"

// decTest names the specific condition for 0/0. The Go operations
// record that condition and its invalid-operation signal. Require both
// bits, leaving the original fixture intact for error messages.
func resultConditions(c *Case) Condition {
	switch c.Op {
	case OpDivide, OpDivideInt, OpRemainder, OpRemainderNear:
		if c.Conditions&DivisionUndefined != 0 {
			return c.Conditions | InvalidOperation
		}
	}
	return c.Conditions
}
