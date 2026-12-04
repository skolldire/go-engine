#!/usr/bin/env bash
set -euo pipefail
repo=$(cd "$(dirname "$0")/.." && pwd)
ref=${1:-a561bc526c80a955395d33d88fb0ed56906f2510}
matrix="$repo/docs/internal/modularization/parity.md"
if [[ ! -f "$matrix" ]]; then
  printf 'Missing local legacy parity matrix: %s\n' "$matrix" >&2
  exit 1
fi
archive=$(mktemp -d)
trap 'rm -rf "$archive"' EXIT
git -C "$repo" archive "$ref" | tar -xf - -C "$archive"
cd "$repo/harness/legacy-inventory"
GOWORK=off go run . check "$archive" "$matrix"
GOWORK=off go run . guides "$repo" "$matrix"
GOWORK=off go run . aws-api "$repo"
