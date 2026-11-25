# REVENANT - Loop C runtime (v0)

Implementation of the harness self-improvement contract in ARTEX's `RSI.md`:
Scout -> Registry -> Governor -> Benchmark, with no execution and no
self-approval.

Loop C is part of the parent ARTEX module (`github.com/Autumn-27/artex/loopc/...`)
and is wired into the server at `/api/loopc/*`; see `INTEGRATION.md`. It depends
only on the Go standard library, so it builds and tests without the rest of
ARTEX's dependency graph.

## Packages

| Package | Responsibility |
|---|---|
| `capsule` | Immutable, hash-chained registry records (append-only JSONL) |
| `scout` | Fork-vs-baseline structural diff -> candidate capsules (hashes only, never file contents) |
| `bench` | Paired baseline/candidate comparison with per-module attribution |
| `governor` | Adoption gate enforcing the eight RSI invariants; hash-chained receipts |

## What it does not do

- No execution of fork code, ever. Scout hashes and classifies paths only.
- No model calls, no network. The Builder is out of scope for v0.
- No mutation of capsules: adoption is a receipt in the governor ledger.
- Loop D (counter-emulation) and PASSIVE_INTEL are separate, unbuilt specs.

## Quick start

```bash
go test ./...

go run ./cmd/revenant registry verify --registry registry.jsonl
go run ./cmd/revenant scout --baseline ./app --fork ./REVENANT --out candidates.jsonl
go run ./cmd/revenant bench --baseline b.json --candidate c.json --tolerance 0
```

Adoption requires all of: flag on, editable surface, budget left, held-out
benchmark that passed with no regressions, a named owner who is not the
proposer, a rollback reference, and a capsule hash that matches.