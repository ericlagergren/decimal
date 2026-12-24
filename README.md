# decimal [![Test](https://github.com/ericlagergren/decimal/actions/workflows/test.yml/badge.svg?branch=master)](https://github.com/ericlagergren/decimal/actions/workflows/test.yml) [![GoDoc](https://godoc.org/github.com/ericlagergren/decimal?status.svg)](https://godoc.org/github.com/ericlagergren/decimal)

`decimal` implements arbitrary precision, decimal floating-point numbers, per 
the [General Decimal Arithmetic](http://speleotrove.com/decimal/) specification.

## Features

 * Useful zero values.
   The zero value of a `decimal.Big` is 0, just like `math/big`.

 * Multiple operating modes.
   The default `GDA` mode generates a bare `NaN` for invalid operations.
   For example, zero times infinity returns `NaN` with `InvalidOperation`.
   If your code relies on the previous `NaN20` result, set
   `ctx.OperatingMode = decimal.GDAWithDiagnostics`. Both modes preserve
   payloads from NaN operands up to the working precision. The `Go`
   mode panics on NaNs.

 * High performance.
   `decimal` is consistently one of the fastest arbitrary-precision decimal 
   floating-point libraries, regardless of language.

 * An extensive math library.
   The `math/` subpackage implements elementary and trigonometric functions,
   continued fractions, and more.

 * A familiar, idiomatic API.
   `decimal`'s API follows `math/big`'s API, so there isn't a steep learning 
   curve.

## Installation

`go get github.com/ericlagergren/decimal`

## Documentation

[GoDoc](http://godoc.org/github.com/ericlagergren/decimal)

## Versioning

`decimal` uses Semantic Versioning. See the
[tags](https://github.com/ericlagergren/decimal/tags) for released versions.

`decimal` only explicitly supports the two most recent major Go 1.X versions.

## License

[BSD 3-clause](https://github.com/ericlagergren/decimal/blob/master/LICENSE)
