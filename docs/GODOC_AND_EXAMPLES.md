# GoDoc and executable examples

GoDoc is generated from package comments, exported declarations, and
`Example` functions in `_test.go` files. An example containing an
`// Output:` directive is executed and checked by `go test`.

## Package reference

| Package | Common entry points | Examples |
| --- | --- | --- |
| [optimus](../optimus) | `NewFromString`, `Optimus.DivRound`, `Optimus.RescaleRoundWithStatus`, `SQLDecimal` | [Optimus examples](../optimus/example_doc01_test.go) |
| [dec128](../dec128) | `Dec128`, `NewFromString`, `ScanDestination` | [Dec128 examples](../dec128/example_doc01_test.go) |
| [dec256](../dec256) | `Dec256`, `NewFromString` | [Dec256 examples](../dec256/example_doc01_test.go) |
| [dec512](../dec512) | `Dec512`, `NewFromString` | [Dec512 examples](../dec512/example_doc01_test.go) |
| [Unsigned integers](UNSIGNED_INTEGERS.md) | `uint128.Uint128`, `uint256.Uint256`, `uint512.Uint512` | [Uint128 program](../examples/12_uint128/README.md) |

## Query the API from a checkout

From the repository root, ask for the package, a function, a method, or a type.

```sh
go doc ./optimus
go doc ./optimus NewFromString
go doc ./optimus Optimus.DivRound
go doc ./dec512 Dec512
```

From an application module that already depends on Badassitron, use the
full import path. `go doc` then reads the version selected by that module.

```sh
go doc github.com/profe-ajedrez/badassitron/optimus Optimus.DivRound
```

## Runnable GoDoc examples

Optimus has runnable examples for checked parsing, multiplication, rounding,
explicit division, loss detection, exact narrowing, and SQL NULL handling.
The fixed-width packages each have checked parsing and rounding examples.

```sh
go test ./optimus ./dec128 ./dec256 ./dec512 -run '^Example' -count=1 -v
```

For complete programs outside GoDoc, see
[the examples directory](../examples/README.md) and the
[recipe book](RECIPES.md). Each program has a
README with usage, values, and expected output.
