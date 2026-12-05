# Changelog

## Unreleased

- Added a local quality check and audit for formatting, lint, Staticcheck,
  reachable vulnerabilities, tests, and race detection.
- Clarified installation, numeric limits, and compatibility guidance in the
  user documentation.
- Dec256 decimal text parsing and formatting no longer allocate wide `math/big`
  intermediates; Uint256 parses digits in checked chunks.
- Added `AppendFixed` to Dec128 and Dec256, and `NewStoredZero` / `StoredNegative`
  to Dec256. Existing text output and parsing conventions are unchanged.

## v0.5.0 — 2026-11-28

- Added shared `rounding` and `decimalerrors` packages for all decimal backends.
- Preserved the existing rounding names and the `dec128/errors` import path through aliases.

## v0.4.0 — 2026-11-18

- Reorganized user documentation around getting started, task-based recipes,
  complete runnable examples, and an accessible documentation index.
- Added example programs showing checked unsigned 128-bit parsing and the
  difference between rounding individual lines and rounding a total.

[Engineering changelog](reports/migration/ENGINEERING_CHANGELOG.md) ·
[Release checklist](docs/RELEASE_STATUS.md)
