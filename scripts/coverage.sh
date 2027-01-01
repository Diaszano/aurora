#!/usr/bin/env bash
# Fails below COVERAGE_MIN percent (default 80).
set -euo pipefail

min="${COVERAGE_MIN:-80}"
profile="$(mktemp)"
trap 'rm -f "$profile"' EXIT

go test -race -count=1 -coverpkg=./... -coverprofile="$profile" ./...
if [[ "${COVERAGE_HTML:-0}" == "1" ]]; then
  go tool cover -html="$profile" -o coverage.html
fi
report="$(go tool cover -func="$profile")"
echo "$report"
total="$(awk '/^total:/ { sub(/%/, "", $NF); print $NF }' <<<"$report")"

if ! awk -v total="$total" -v min="$min" 'BEGIN { exit !(total + 0 >= min + 0) }'; then
  echo "ERROR: coverage ${total}% is below the minimum of ${min}%" >&2
  exit 1
fi
