#!/usr/bin/env bash
set -euo pipefail
repo=$(cd "$(dirname "$0")/.." && pwd)
if [[ $# != 0 ]]; then
  echo 'Run the published-tag smoke test from the release checkout.' >&2
  exit 2
fi
cd "$repo/examples/assembled-app"
GOWORK=off go test -race ./...
