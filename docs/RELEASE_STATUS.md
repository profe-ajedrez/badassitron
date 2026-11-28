# Release readiness (maintainers)

**Next candidate — NOT APPROVED FOR PUBLICATION.** The latest tag documented
here is `v0.5.0`. Changes under `Unreleased` in the [changelog](../CHANGELOG.md)
are in the working source.

## Current source

- The root `go.mod` declares **Go 1.27** and imports
  **`github.com/jokruger/dec128 v1.4.0`**.
- `dec128` and `dec128/uint128` delegate 128-bit arithmetic to the imported
  dependency. There is no included alternate 128-bit backend or `vendor` tree.
- The API check verifies **1,030** historical public identifiers and all
  **66** historical `uint128` signatures. It reports later additions,
  including the shared `rounding` and `decimalerrors` packages.

## Evidence available

- The 2026-11-28 quality audit passed `tools/release/verify.sh` on a copy
  of the audited source with Go 1.27.4 and the published Jokruger v1.4.0
  dependency. It verified module checksums and retained upstream notices,
  the public API, tests and race detection, 5,243 frozen oracle cases, an
  external client, and 13 example outputs. See the
  [quality baseline](../reports/quality/baseline.md).
- The baseline audit recorded pre-existing mismatches in `SHA256SUMS`.
  Record fresh checksums when freezing the next distributable.
- Earlier toolchains, performance comparisons, and source checkpoints are
  documented in the [engineering history](MIGRATION_ARCHIVE.md).

## Required before publication

1. Use Go **1.27.1 or newer** on the exact candidate checkout and resolve
   the **officially published Jokruger v1.4.0 module**.
2. Run the full technical verification command:

   ```sh
   GOWORK=off bash tools/release/verify.sh
   ```

   It tests the packages, race behavior, API, independent oracles, module
   identity, documentation links, and runnable example output.
3. Freeze the distributable, record its checksums, and retain the complete
   verification logs for that candidate.
4. Complete the **historical source provenance, attribution, and
   redistribution-rights review**. The MIT declaration and existing
   third-party notices do not independently prove all historical authorship.
5. Obtain explicit publication approval only after the technical and
   provenance requirements are satisfied.

[Technical verification instructions](../tools/release/README.md) ·
[Provenance ledger](PROVENANCE_REVIEW.md) ·
[Attribution notice](../NOTICE.md) ·
[Engineering records](MIGRATION_ARCHIVE.md)
