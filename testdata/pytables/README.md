# Python decimal reference tables

Run these commands from the repository root with Python 3 and Go installed.

```sh
python3 -B -m unittest discover -s testdata/pytables
bash testdata/pytables/generate.bash
DECIMAL_REQUIRE_FIXTURES=1 go test -count=1 -v -run '^TestPytables$' .
```

The generator writes 2,500 gzip-compressed cases per supported operation.
The 25 tables cover all seven rounding modes in a fixed rotation. Shift and
base-b logarithm lack corresponding Big methods and are omitted. Generated
tables are ignored by Git. Regenerate old tables to remove stale conditions
from operand preparation, including square-root row 1922.

Use a case count followed by an optional operation token for a smaller run.

```sh
bash testdata/pytables/generate.bash 70 '+'
go test -count=1 -v -run '^TestPytables$/^addition$' .
```

Each operation has its own fixed random seed. The same Python and decimal
versions produce the same rows for an operation alone or in the full run.
To reproduce a reported row, generate at least that many cases and inspect
its one-based line number with `gzip -dc` and `sed -n`.

Missing files skip their subtests by default. Set
`DECIMAL_REQUIRE_FIXTURES=1` to make missing files fail. An empty, unreadable
or corrupt table always fails. Run `go test -run '^TestPython' .` to check
the reader without generating tables.

The runner compares values, signs, precision, scale and conditions, including
conditions on special results. Python groups DivisionUndefined and
DivisionImpossible under InvalidOperation. Generated invalid-operation NaNs
may carry Go diagnostic IDs. Propagated NaN payloads must match.

Only inexact powers may differ by one unit in the last place of the Python
reference, with matching flags. The runner counts those separately. Exp,
Log and Log10 are strict comparisons against Python, which rounds those
operations to nearest with ties to even regardless of the requested mode.
A difference here records a disagreement with Python and may still be
within the arithmetic specification's error bound.

Each table reports its checked, failed, tolerated and skipped counts and
prints up to five mismatches. Legacy NaN inputs to Cmp and Sign are counted
as skips because their results are undefined. New tables avoid those inputs.

## Checking directed rounding

Python's native exp, ln and log10 use nearest-even. Some versions of Python's
C decimal implementation also clamp extreme powers to zero under outward
rounding. To test directed rounding separately, regenerate these four
tables with the same inputs and modes.

```sh
for op in exp log log10 pow; do
    DECIMAL_DIRECTED_REFERENCE=1 bash testdata/pytables/generate.bash 2500 "$op"
done
go test -count=1 -v -run '^TestPytables$/(exponential-function|natural-logarithm|common-logarithm|power)$' .
```

For exp, ln and log10 the generator uses the neighbors of a
higher-precision, nearest-even result as bounds. Both endpoints must
round to the same representation and flags in the target context.
Ambiguous bounds trigger more precision, then a generation error if still
unresolved. For positive exp results beyond the wider exponent range,
the target context rounds an explicit
overflow or underflow instead. Exact results, special inputs and the
three nearest modes retain Python's native behavior.

For power, if a finite nonzero base and finite exponent produce an
underflowed zero, the exact result is nonzero. In directed modes the
generator divides a signed minimum subnormal by ten in the requested
context to obtain the endpoint and flags. This
preserves signed zero and Clamped for inward rounding. The default run
still compares against Python's native power implementation.

For inexact normal powers with a positive finite base and a positive
integer exponent below 2^64, repeated multiplication rounded down and up
bounds the result. The generator uses the common rounded value when both
endpoints agree and otherwise retains the native reference. The existing
one-ULP tolerance for inexact powers is unchanged.

This overwrites the four generated tables. Run the default generator
again to restore native comparisons. A directed rounding mismatch alone
does not establish a GDA conformance failure.
