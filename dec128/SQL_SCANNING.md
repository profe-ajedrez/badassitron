# Scan SQL values into `Dec128`

Use `ScanDestination` to update a `Dec128` from `database/sql`.

```go
var amount dec128.Dec128
err := rows.Scan(dec128.ScanDestination(&amount))
```

Use `ScanInto` if you already have the driver value.

```go
var amount dec128.Dec128
if err := dec128.ScanInto(&amount, []byte("123.456")); err != nil {
    // Handle invalid decimal or unsupported SQL driver type.
}
```

`ScanInto` accepts `nil` (sets zero), `string`, `[]byte`, `int`, `int64`,
`float32`, and `float64`. Inputs are parsed as decimals; binary floating-point
inputs cannot recover digits already lost in the source float. When parsing
fails, the previous destination value is preserved. A nil destination returns
an error. SQL NULL maps to zero. Use [`optimus.SQLDecimal`](../docs/DATA_IO.md)
or a nullable wrapper when the application needs to preserve NULL.

`Dec128.Scan` has a value receiver. Passing `&value` directly to `rows.Scan`
invokes that method on a copy. `ScanDestination(&value)` directs the scan to
your variable.
