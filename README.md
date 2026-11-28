# Badassitron

**Decimal arithmetic for Go with explicit rounding and bounded precision.**

Use `optimus` for decimal calculations with adaptive coefficient width, or
choose a fixed-width type when an integration requires one. Pass decimal text
or integers to avoid an intermediate `float64` conversion.

**[Get started](docs/GETTING_STARTED.md) · [Recipes](docs/RECIPES.md) ·
[Runnable examples](examples/README.md) · [Documentation index](docs/README.md)**

## Quick start

Use **Go 1.27 or newer**. From your application's module directory, install
the `optimus` package at the version used by this example. In a new project,
run `go mod init example.org/decimal-demo` first.

```sh
go get github.com/profe-ajedrez/badassitron/optimus@v0.5.0
```

Save this as `main.go` and run `go run .`.

```go
package main

import (
    "fmt"
    "log"

    "github.com/profe-ajedrez/badassitron/optimus"
)

func main() {
    price, err := optimus.NewFromString("12.345")
    if err != nil {
        log.Fatal(err)
    }

    total := price.MulRound(optimus.FromInt(3), 2, optimus.RoundingHalfEven)
    if total.IsNaN() {
        log.Fatal(total.ErrorDetails())
    }
    fmt.Println(total.StringFixed())
}
```

The product `37.035` rounds to `37.04` at two decimal places using half-even rounding.

`NewFromString` returns a Go error for invalid input. Arithmetic methods
such as `MulRound` signal failure with `NaN`. Check `IsNaN()` and read
`ErrorDetails()` before using the result. `StringFixed()` displays the stored
decimal places. Use `MulRoundWithStatus` to detect discarded nonzero digits.

To try the current checkout from the repository root, run
`go run ./examples/01_optimus_basics`. The [getting started guide](docs/GETTING_STARTED.md)
also shows how to use a local checkout from your own module.

## Choose a type

| Package | Decimal scale limit | Use it for |
| --- | ---: | --- |
| [`optimus.Optimus`](optimus) | 154 | General-purpose arithmetic with adaptive 64–512-bit coefficients |
| [`dec128.Dec128`](dec128) | 19 | Fixed 128-bit coefficients |
| [`dec256.Dec256`](dec256) | 77 | Fixed 256-bit coefficients |
| [`dec512.Dec512`](dec512) | 154 | Fixed 512-bit coefficients |

The decimal *scale* counts stored fractional digits. A result must fit the
coefficient as well as the scale. Each type has its own overflow and division
rules. See [Choosing a type](docs/DECIMAL_TYPES.md) and
[Decimal behavior](docs/DECIMAL_BEHAVIOR.md).

## Shared rounding and errors

All four decimal types accept [`rounding.Mode`](rounding) and report common
arithmetic failures through [`decimalerrors`](decimalerrors). See
[Rounding and errors](docs/ROUNDING_AND_ERRORS.md) for error handling and
choosing when to round.

## Learn by example

| I want to… | Example |
| --- | --- |
| Parse text, add, multiply, and format | [Optimus basics](examples/01_optimus_basics/README.md) |
| Round a value or divide with a chosen scale | [Rounding](examples/02_rounding/README.md) |
| Apply a stated discount and tax policy | [Invoice illustration](examples/03_invoice/README.md) |
| Compare per-line rounding with total rounding | [Rounding boundaries](examples/13_rounding_boundaries/README.md) |
| Read or write JSON | [JSON](examples/04_json/README.md) |
| Handle nullable SQL decimals | [SQL](examples/05_sql/README.md) |
| Convert between widths exactly | [Conversions](examples/09_conversions/README.md) |
| Work with unsigned integers | [128-, 256-, and 512-bit helpers](docs/UNSIGNED_INTEGERS.md) |

The calling application defines its rates, rounding stages, and business rules.

## Reference

- [GoDoc and API examples](docs/GODOC_AND_EXAMPLES.md)
- [Documentation index](docs/README.md)
- [Changelog](CHANGELOG.md)
- [License](LICENSE), [third-party notices](THIRD_PARTY_NOTICES.md), and
  [source provenance status](NOTICE.md)

Maintainers can find the verification commands and approval status in the
[release checklist](docs/RELEASE_STATUS.md).

## Static analysis reports

The November 28, 2026 audit ran with Go 1.27.4 on Linux amd64. The
[full audit report](reports/quality/baseline.md) records the fixes,
compatibility exceptions, and review of the gosec findings.

| Tool | Finding | Baseline | After fixes |
| --- | --- | ---: | ---: |
| golangci-lint v2.15.0 | Formatting and lint findings | 10 | 0 |
| Staticcheck v0.8.2 | Static analysis findings | 16 | 0 |
| govulncheck v1.10.0 | Reachable vulnerabilities | 0 | 0 |
| gosec via golangci-lint | Advisory findings | 231 | 231 |

Run from the repository root with Go 1.27.1 or a newer 1.27 patch. Tool
downloads and the Go vulnerability database require network access.

```sh
bash tools/quality.sh install  # Install missing pinned tool versions
bash tools/quality.sh check    # Run lint, Staticcheck, govulncheck, and tests
bash tools/quality.sh audit    # Add gosec, coverage, and race detection
```

`audit` prints the results directory. It contains `lint.log`,
`staticcheck.log`, `govulncheck.log`, `gosec.json`, and `status.tsv` with
the outcome of each step. See [local quality audit](tools/release/README.md#local-quality-audit)
for cache settings and exit behavior.
