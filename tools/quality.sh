#!/usr/bin/env bash
set -euo pipefail

if [[ $# != 1 || ! "${1:-}" =~ ^(install|check|audit)$ ]]; then
  printf 'Usage: bash tools/quality.sh {install|check|audit}\n' >&2
  exit 2
fi
mode=$1
cd "$(dirname "$0")/.."

cache=${BADASSITRON_QUALITY_CACHE:-${XDG_CACHE_HOME:-$HOME/.cache}/badassitron/quality}
mkdir -p "$cache"
cache=$(cd "$cache" && pwd)
bin="$cache/bin"
export GOWORK=off GOFLAGS=-mod=readonly
export GOCACHE=${GOCACHE:-$cache/go-build}
export GOLANGCI_LINT_CACHE=${GOLANGCI_LINT_CACHE:-$cache/golangci-lint}
export STATICCHECK_CACHE=${STATICCHECK_CACHE:-$cache/staticcheck}

golangci_module=github.com/golangci/golangci-lint/v2
golangci_version=v2.15.0
staticcheck_module=honnef.co/go/tools
staticcheck_version=v0.8.2
govulncheck_module=golang.org/x/vuln
govulncheck_version=v1.10.0

go_version=$(go env GOVERSION)
if [[ ! "$go_version" =~ ^go1\.27\.[1-9][0-9]*$ ]]; then
  printf 'Quality checks require a Go 1.27 toolchain (1.27.1 or later). Found %s.\n' "$go_version" >&2
  exit 2
fi

find_tool() {
  local name=$1 module=$2 version=$3 candidate
  for candidate in "$bin/$name" "$(command -v "$name" || true)"; do
    if [[ -f "$candidate" && -x "$candidate" ]] &&
      go version -m "$candidate" | awk -v module="$module" -v version="$version" '
        $1 == "mod" && $2 == module && $3 == version { found = 1 }
        END { exit !found }
      '; then
      printf '%s\n' "$candidate"
      return
    fi
  done
  return 1
}

require_tool() {
  if ! find_tool "$@"; then
    printf 'Missing %s %s. Run bash tools/quality.sh install.\n' "$1" "$3" >&2
    return 1
  fi
}

versions() {
  go version
  printf 'golangci-lint %s (%s)\n' "$golangci_version" "$golangci"
  printf 'staticcheck %s (%s)\n' "$staticcheck_version" "$staticcheck"
  printf 'govulncheck %s (%s)\n' "$govulncheck_version" "$govulncheck"
}

if [[ "$mode" == install ]]; then
  mkdir -p "$bin"
  if ! find_tool golangci-lint "$golangci_module" "$golangci_version" >/dev/null; then
    curl -fsSL "https://raw.githubusercontent.com/golangci/golangci-lint/$golangci_version/install.sh" |
      sh -s -- -b "$bin" "$golangci_version"
  fi
  if ! find_tool staticcheck "$staticcheck_module" "$staticcheck_version" >/dev/null; then
    GOBIN="$bin" GOMODCACHE="$cache/mod" go install "$staticcheck_module/cmd/staticcheck@$staticcheck_version"
  fi
  if ! find_tool govulncheck "$govulncheck_module" "$govulncheck_version" >/dev/null; then
    GOBIN="$bin" GOMODCACHE="$cache/mod" go install "$govulncheck_module/cmd/govulncheck@$govulncheck_version"
  fi
fi

golangci=$(require_tool golangci-lint "$golangci_module" "$golangci_version")
staticcheck=$(require_tool staticcheck "$staticcheck_module" "$staticcheck_version")
govulncheck=$(require_tool govulncheck "$govulncheck_module" "$govulncheck_version")
versions
if [[ "$mode" == install ]]; then
  exit 0
fi

report=
if [[ "$mode" == audit ]]; then
  report=$(mktemp -d "${TMPDIR:-/tmp}/badassitron-quality.XXXXXX")
  versions > "$report/versions.txt"
  printf 'step\texit_code\tresult\n' > "$report/status.tsv"
fi

check_status=0
run_step() {
  local step=$1 findings_code=$2 blocking=$3 code=0 result
  shift 3
  printf '\n== %s ==\n' "$step"
  if [[ -n "$report" ]]; then
    "$@" > "$report/$step.log" 2>&1 || code=$?
  else
    "$@" || code=$?
  fi

  if (( code == 0 )); then
    result=pass
  elif (( code == findings_code )); then
    result=findings
    if [[ "$blocking" == yes ]]; then
      check_status=1
    fi
  else
    result=error
    check_status=1
  fi

  printf '%s (exit %s)\n' "$result" "$code"
  if [[ -n "$report" ]]; then
    printf '%s\t%s\t%s\n' "$step" "$code" "$result" >> "$report/status.tsv"
  fi
}

run_step lint-config 0 yes "$golangci" config verify -c golangci.yml
run_step lint 10 yes "$golangci" run -c golangci.yml --allow-serial-runners --timeout=5m --issues-exit-code=10 ./...
run_step staticcheck 1 yes "$staticcheck" -fail=all ./...
run_step govulncheck 3 yes "$govulncheck" -scan=symbol -show version ./...
if [[ -n "$report" ]]; then
  run_step test-coverage 0 yes go test ./... -count=1 -timeout=20m -coverpkg=./... -coverprofile="$report/coverage.out"
  run_step coverage 0 yes go tool cover -func="$report/coverage.out"
  run_step race 0 yes go test -race -p=2 ./... -count=1 -timeout=20m
  run_step gosec 10 no "$golangci" run --no-config --enable-only=gosec --modules-download-mode=readonly \
    --allow-serial-runners --timeout=5m --issues-exit-code=10 --max-issues-per-linter=0 --max-same-issues=0 --uniq-by-line=false \
    --output.json.path="$report/gosec.json" ./...
  printf '\nAudit results: %s\n' "$report"
else
  run_step test 0 yes go test ./... -count=1 -timeout=20m
fi
exit "$check_status"
