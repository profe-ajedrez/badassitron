# Calculation handlers for existing integrations

The `withdec128` package and its `handler` subpackage provide a staged
calculation workflow around Dec128 values.

It uses `Enterable` for input, `Outputable` for output, and
`CalculationConfiger` for options. A handler receives those three interfaces
and the remaining handlers. `handler.Next` calls the next handler in order.

## Read the current handler flow

The [runnable example](../examples/11_decimal_pipeline/README.md) uses
these handlers in order.

```go
err := handler.Next(
    opts, input, output,
    handler.EntryValidation,
    handler.Bootstrap,
    handler.Netter,
    handler.Taxer,
    handler.Grosser,
)
```

The handlers have distinct responsibilities.

1. `EntryValidation` checks required values and quantity, and clamps the
   discount to the range 0–100.
2. `Bootstrap` copies the starting values to output and can normalize the unit value.
3. `Netter` calculates net values and the applied discount.
4. `Taxer` computes taxes from configured tax stages.
5. `Grosser` adds the tax to net values and calculates gross values.

The order matters. `Taxer` needs net values produced by `Netter`.

## Limits in the current implementation

`withdec128.Output.WithTaxes` panics. The documented handler chain fills
aggregate totals and leaves the itemized tax list unpopulated. Some package
tests supply a custom output implementation.

`withfloat64` provides a parallel pipeline for applications using binary
floating-point values.

For new exact arithmetic code, start with `optimus` or a fixed width decimal
type. Keep discount, tax, and document rules in the calling application.

See [the README](../README.md) for the numeric package entry points and
[Decimal behavior](DECIMAL_BEHAVIOR.md) for the current numeric contracts.
