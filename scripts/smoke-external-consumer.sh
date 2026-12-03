#!/usr/bin/env bash
set -euo pipefail
repo=$(cd "$(dirname "$0")/.." && pwd)
if [[ $# != 0 ]]; then
  echo 'Run the smoke test from the checkout to verify.' >&2
  exit 2
fi

example="$repo/examples/assembled-app"
floor=$(awk '$1 == "go" { print $2; exit }' "$example/go.mod")
if [[ ! "$floor" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo "Expected an exact Go version in $example/go.mod" >&2
  exit 1
fi
export GOWORK=off GOTOOLCHAIN="go$floor"
actual=$(go env GOVERSION)
if [[ "$actual" != "$GOTOOLCHAIN" ]]; then
  echo "Expected $GOTOOLCHAIN, got $actual" >&2
  exit 1
fi

scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT
consumer="$scratch/examples/assembled-app"
mkdir -p "$consumer"
cp -R "$example/." "$consumer/"
# Mirror the checkout layout for the example's relative Go replacements.
for source in "$repo"/*/; do
  dir=$(basename "$source")
  if [[ "$dir" != examples ]]; then
    ln -s "${source%/}" "$scratch/$dir"
  fi
done
cd "$consumer"
printf '==> External consumer with %s (GOWORK=off)\n' "$actual"
go test -mod=readonly -race ./...
