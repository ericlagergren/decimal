package decimal

// checkMathLimits applies decNumber's optional mathematical function
// bounds before allocating working precision. See decNumber 3.68,
// pp. 34 and 38, including the older integer power range.
// https://speleotrove.com/decimal/decnumber.pdf
func (c *Context) checkMathLimits(z, x, y *Big) bool {
	if !c.DecNumberLimits {
		return false
	}
	// Only constrain the public call. Internal work may use a wider range.
	c.DecNumberLimits = false
	if y != nil && y.IsInt() {
		if n, ok := y.Int64(); ok && n >= -1999999997 && n <= 999999999 {
			return false
		}
	}
	const max = 999999
	if c.precision() > max || c.emax() > max || c.emin() < -max {
		c.OperatingMode.setNaN(z, InvalidContext, qnan, 0)
		return true
	}
	for _, v := range []*Big{x, y} {
		if v == nil || !v.IsFinite() || v.isZero() {
			continue
		}
		if v.Precision() > max || v.adjusted() > max || v.adjusted() < -2*max+1 {
			c.OperatingMode.setNaN(z, InvalidOperation, qnan, 0)
			return true
		}
	}
	return false
}
