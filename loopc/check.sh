#!/usr/bin/env bash
# loopc-check: the Loop C regression gate (Build Order Workstream B3).
set -euo pipefail
cd "$(dirname "$0")/.."

echo "== go build ./..."
go build ./...

echo "== go vet ./loopc/..."
go vet ./loopc/...

echo "== go test ./loopc/..."
go test ./loopc/... -count=1

echo "== go test ./server/ -run 'LoopC|Draft'"
go test ./server/ -run 'LoopC|Draft' -count=1

echo "loopc-check ok"