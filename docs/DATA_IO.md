# JSON, SQL, and decimal conversions

## Parse exact decimal text

Use `NewFromString` to parse decimal text with Go error handling. Decimal
text avoids the rounding that an intermediate `float64` conversion can
introduce. Optimus may still round values that exceed its capacity.

`String()` prints a normalized decimal and `StringFixed()` retains the
stored number of fractional digits. These are display choices; they do
not define an economic rounding rule.

## JSON

The decimal packages provide JSON marshaling and unmarshaling. Optimus
encodes a value as a quoted decimal string and omits trailing fractional
zeros. Decode directly into the decimal field to avoid an intermediate
`float64`. Store the original display scale separately when it needs to
survive a round trip.

Use the [JSON example](../examples/04_json/README.md) for the concrete
transport behavior and accepted inputs. A consuming API may impose
stricter JSON rules than the numeric packages themselves.

## SQL and NULL

`optimus.SQLDecimal` implements nullable SQL decimal handling. It
separates a SQL NULL from numeric zero. Its scanner rejects `float64`
input to avoid silently accepting a rounded value:

```go
var amount optimus.SQLDecimal
if err := amount.Scan("123.4500"); err != nil {
    return err
}
if amount.Valid {
    fmt.Println(amount.Decimal.StringFixed())
}
```

The fragment above assumes a surrounding function returning `error`.
See the executable [`ExampleSQLDecimal`](../optimus/example_doc01_test.go).

`Optimus.Scan` maps SQL NULL to zero and accepts floating-point input.
Use `SQLDecimal` to distinguish NULL from zero and reject inputs that cannot
be represented exactly.

Driver support and column types still matter. If the database provides
rounded floating point text or numbers, the decimal library cannot
recover the original digits. See [SQL example](../examples/05_sql/README.md)
and [Dec128 SQL scanning](../dec128/SQL_SCANNING.md).

## Convert between decimal types

Widening to Optimus uses `optimus.FromDec128`, `FromDec256`, or
`FromDec512`. Narrowing uses `Dec128Exact`, `Dec256Exact`, or
`Dec512Exact` and returns an error when a precise representation
cannot be found. Handle that error explicitly.

See [`ExampleOptimus_Dec128Exact`](../optimus/example_doc01_test.go)
and [conversions](../examples/09_conversions/README.md).
