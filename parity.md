### Note: not all operations necessarily have identical names. For example,
`minus` is implemented via `Neg`. The operations are spread throughout the
different packages.

## Arithmetic operations

- [x] abs
- [x] add
- [x] compare
- [x] compare-signal
- [x] divide
- [x] divide-integer
- [x] exp
- [x] fused-multiply-add
- [x] ln
- [x] log10
- [x] max
- [x] max-magnitude
- [x] min
- [x] min-magnitude
- [x] minus # Neg
- [x] multiply
- [x] next-minus
- [x] next-plus
- [x] next-toward
- [x] plus # Plus
- [x] power
- [x] quantize
- [x] reduce
- [x] remainder
- [x] remainder-near
- [x] round-to-integral-exact # RoundToInt
- [x] round-to-integral-value # RoundToIntegralValue
- [x] square-root
- [x] subtract

## Miscellaneous operations

- [x] and
- [x] canonical
- [x] class
- [x] compare-total
- [x] compare-total-magnitude
- [x] copy
- [x] copy-abs
- [x] copy-negate
- [x] copy-sign
- [x] invert
- [x] is-canonical
- [x] is-finite
- [x] is-infinite
- [x] is-NaN
- [x] is-normal
- [x] is-qNaN
- [x] is-signed
- [x] is-sNaN
- [x] is-subnormal
- [x] is-zero
- [x] logb
- [x] or
- [x] radix
- [x] rotate
- [x] same-quantum
- [x] scaleb
- [x] shift
- [x] xor

## Fixture coverage

The 64-bit runner checks all 65,127 records in the pinned General Decimal
Arithmetic 2.62 corpus. The four index files contain directives only.
See [the runner instructions](testdata/dectest/README.md) for the reference
math limits, format-dependent cases and how to require the full corpus.
