# Changelog

## Unreleased

- Added shared `rounding` and `decimalerrors` packages for all decimal backends.
- Preserved the existing rounding names and the `dec128/errors` import path through aliases.
- Added a compatibility test and taught the API audit to recognise the inherited error methods.
- No arithmetic or rounding algorithms were changed.

## Unreleased source — 2026-11-18

- Reorganized user documentation around getting started, task-based recipes,
  complete runnable examples, and an accessible documentation index.
- Added example programs showing checked unsigned 128-bit parsing and the
  difference between rounding individual lines and rounding a total.
- Removed engineering checkpoint labels from the normal reading path and
  separated historical implementation notes from user instructions.
- Kept the existing production Go source and Go module declarations unchanged.

This is a **source snapshot**, not an announcement of a published version.
The historical source-ownership review and an official-toolchain verification
of the final package remain outstanding. See [release review](docs/RELEASE_STATUS.md)
and [provenance notice](NOTICE.md).

The detailed, dated engineering record is preserved in
[Engineering changelog](reports/migration/ENGINEERING_CHANGELOG.md).
