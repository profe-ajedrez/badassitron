# Release verification (maintainers)

The release tooling verifies the source and tests; it does **not** approve
historical copyright ownership or authorize publication.

## Verify a candidate

Run from the **exact source checkout** with Go 1.27.1 or newer and access to
the officially tagged `github.com/jokruger/dec128 v1.4.0` module:

```sh
GOWORK=off bash tools/release/verify.sh
```

The script checks dependency/module identity and retained upstream license
bytes, the single-backend architecture, public API signatures, tests,
vet, race behavior, frozen differential oracles, the external Go client,
repository hygiene, documentation links, example index coverage, and the
output of every runnable example. It fails if the required compiler or
module cannot be obtained. The script refreshes the tracked
[module audit report](../../reports/migration/m7h-official-module-audit.md).
Use a temporary copy if you want to preserve the working checkout during
verification.

To check documentation and example output independently:

```sh
python3 tools/check_doc_links.py
python3 tools/check_doc_navigation.py
GOWORK=off python3 tools/check_example_outputs.py
```

`go test ./examples/...` only compiles example programs. The output checker
executes each program and compares the result byte-for-byte with the
`Expected output` block in that program's README.

## Local quality audit

Run these commands from the repository with Go 1.27.1 or a newer 1.27 patch.

```sh
bash tools/quality.sh install
bash tools/quality.sh check
bash tools/quality.sh audit
```

`install` looks for the pinned tools in
`${XDG_CACHE_HOME:-$HOME/.cache}/badassitron/quality/bin` and on `PATH`.
Set `BADASSITRON_QUALITY_CACHE` to use a different cache directory. Missing
versions are installed in that cache by `install`.

`check` runs formatting, lint, Staticcheck, the Go vulnerability scan and tests
across the module. The vulnerability scan uses the official Go database and
reports a database access failure as an execution error.

`audit` adds test coverage, race detection and gosec. It prints the directory
containing the logs, tool versions, coverage profile and exit status for each
step. Gosec findings are advisory. See the
[initial quality audit](../../reports/quality/baseline.md) for the results and
triage.

## Optional benchmarks

```sh
BENCHTIME=250ms COUNT=7 bash tools/release/bench-backend.sh reports/backend-benchmark
```

These same-build results compare selected facade operations with directly
imported Jokruger. Record the Go version, CPU, sample size, and inputs alongside
the results.

## Candidate checks

Run the technical gate after source or packaging changes, including
documentation updates that affect examples. See the release checklist for
the separate provenance review and publication approval.

[Release checklist](../../docs/RELEASE_STATUS.md) ·
[Third-party notices](../../THIRD_PARTY_NOTICES.md) ·
[Engineering history](../../docs/MIGRATION_ARCHIVE.md)
