#!/usr/bin/env bash
# Fails below COVERAGE_MIN percent (default 80).
set -euo pipefail

min="${COVERAGE_MIN:-80}"

go test -race -count=1 -coverpkg=./... -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
report="$(go tool cover -func=coverage.out)"
echo "$report"
total="$(awk '/^total:/ { sub(/%/, "", $NF); print $NF }' <<<"$report")"

if ! awk -v total="$total" -v min="$min" 'BEGIN { exit !(total + 0 >= min + 0) }'; then
  echo "ERROR: coverage ${total}% is below the minimum of ${min}%" >&2
  exit 1
fi
