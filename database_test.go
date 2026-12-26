package decimal

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"testing"
)

// recorder is a driver that records the argument it receives from
// database/sql.
type recorder struct{ got driver.Value }

func (r *recorder) Connect(context.Context) (driver.Conn, error) { return r, nil }
func (r *recorder) Driver() driver.Driver                        { return r }
func (r *recorder) Open(string) (driver.Conn, error)             { return r, nil }
func (r *recorder) Prepare(string) (driver.Stmt, error)          { return r, nil }
func (r *recorder) Begin() (driver.Tx, error)                    { return nil, driver.ErrSkip }
func (r *recorder) Close() error                                 { return nil }
func (r *recorder) NumInput() int                                { return 1 }

func (r *recorder) Exec(args []driver.Value) (driver.Result, error) {
	r.got = args[0]
	return driver.RowsAffected(1), nil
}

func (r *recorder) Query([]driver.Value) (driver.Rows, error) {
	return nil, driver.ErrSkip
}

type embedded struct{ *Big }

// overridden has a Value of its own, like sqlboiler's types.Decimal.
type overridden struct{ *Big }

func (d overridden) Value() (driver.Value, error) { return "own " + d.Big.String(), nil }

// Drivers have to receive one of the standard types. A Decompose method
// would make database/sql pass the decimal itself, whatever Value says.
func TestDatabaseArgument(t *testing.T) {
	r := new(recorder)
	db := sql.OpenDB(r)
	defer db.Close()

	parse := func(s string) *Big {
		x, ok := new(Big).SetString(s)
		if !ok {
			t.Fatal(s)
		}
		return x
	}
	inf := new(Big).SetInf(false)
	inf.Context.OperatingMode = Go
	for _, test := range []struct {
		arg  interface{}
		want driver.Value
	}{
		{parse("1.25"), "1.25"},
		{parse("-0.00"), "-0.00"},
		{parse("1E+30"), "1E+30"},
		{parse("-12345678901234567890123.456"), "-12345678901234567890123.456"},
		{parse("NaN"), "NaN"},
		{parse("-sNaN12"), "NaN"},
		{parse("Infinity"), "Infinity"},
		{parse("-Infinity"), "-Infinity"},
		{inf, "Infinity"},
		{(*Big)(nil), nil},
		{embedded{parse("1.25")}, "1.25"},
		{embedded{}, nil},
		{overridden{parse("1.25")}, "own 1.25"},
	} {
		r.got = "not called"
		if _, err := db.Exec("", test.arg); err != nil || r.got != test.want {
			t.Errorf("%T %v: driver received %T %v, %v, want %v", test.arg, test.arg, r.got, r.got, err, test.want)
		}
	}
}
