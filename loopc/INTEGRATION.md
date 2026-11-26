# Wiring Loop C into ARTEX

`loopc/` is now part of the parent module (`github.com/Autumn-27/artex/loopc/...`),
so the server imports it directly. No `replace` directive, no nested module.

## HTTP surface

All routes sit under the existing `/api` mux and therefore inherit JWT auth.

| Method | Path | Behaviour |
|---|---|---|
| GET | `/api/loopc/status` | Flag, data dir, capsule/receipt counts, round and remaining budget, scout root |
| GET | `/api/loopc/capsules` | Registry records, oldest first |
| POST | `/api/loopc/capsules` | Append a candidate capsule (`kind,title,behavior,repo,commit,confidence,evidence`); 409 on duplicate |
| GET | `/api/loopc/receipts` | Adoption ledger, hash-chained |
| POST | `/api/loopc/review` | Run the governor on `{proposal, bench, approval}`; returns the receipt, adopted or rejected |
| POST | `/api/loopc/scout` | Structural diff of `{baseline, fork}`, confined to the configured root |
| GET | `/api/loopc/verify` | Recompute both hash chains; 409 on tamper |
| POST | `/api/loopc/ingest` | Start an ingest job; `draft:true` drafts each unit while source text is in memory; 403 outside the scout root, 409 while busy |
| GET | `/api/loopc/jobs/{id}` | Job status, counters, draft counts |
| GET | `/api/loopc/units` | Stored reference units (novelty-gated) |
| GET | `/api/loopc/drafts` | Staged drafts under `<ARTEX_LOOPC_DIR>/staged/<slug>/` |
| POST | `/api/loopc/drafts` | Refused 400: drafting runs inside ingest while source text is in memory |
| GET | `/api/loopc/drafts/{id}` | `draft.json` plus the full SKILL.md |
| DELETE | `/api/loopc/drafts/{id}` | Delete a staged draft; never touches `skills/` |
| POST | `/api/loopc/drafts/{id}/promote` | Requires an adopted receipt; prepares `loopc/promote-<slug>` for the owner to merge |

## Environment

| Variable | Default | Meaning |
|---|---|---|
| `ARTEX_LOOPC` | off | Feature flag. `on`/`1`/`true` enables review; anything else leaves the gate refusing |
| `ARTEX_LOOPC_DIR` | `<BaseDir>/loopc` | Where `registry.jsonl` and `receipts.jsonl` live |
| `ARTEX_LOOPC_MAX_EDITS` | `3` | Edit budget for round 0; halves each round with a floor of 1 |
| `ARTEX_LOOPC_ROUND` | `0` | Annealing round |
| `ARTEX_LOOPC_OWNER` | unset | **Required when `ARTEX_LOOPC=on`**: without it every `/review` is refused 403; when set, an approval whose owner does not match is also refused |
| `ARTEX_LOOPC_SCOUT_ROOT` | unset | Without it, `/scout` refuses (403); paths are resolved inside this root only |
| `ARTEX_LOOPC_INGEST` | off | Enables GitHub ingest, server and CLI |
| `ARTEX_LOOPC_REPO` | unset | Repository that holds the promotion branch; without it `/promote` refuses 409 |

## Security properties

- **Off by default.** `ARTEX_LOOPC` unset means every review is rejected with
  `flag is disabled`, recorded in the ledger.
- **No execution.** Scout opens files only to hash them; nothing is executed and
  no file content enters a capsule.
- **Path confinement.** `/api/loopc/scout` resolves both paths against
  `ARTEX_LOOPC_SCOUT_ROOT` and refuses anything outside it (`..` included).
- **No self-approval.** The governor refuses when the approver equals the
  proposer, and the handler refuses a missing owner before the gate is called.
- **Append-only.** Capsules and receipts are JSONL; tampering breaks the chain and
  `/verify` reports it. The registry API cannot record `adopted`.

## Operator flow

```bash
export ARTEX_LOOPC=on
export ARTEX_LOOPC_OWNER=owner:you
export ARTEX_LOOPC_SCOUT_ROOT=/home/kali/ARTEX

# 1. inspect a fork structurally
curl -s -X POST localhost:8787/api/loopc/scout -d '{"baseline":"/home/kali/ARTEX/app","fork":"/home/kali/ARTEX/REVENANT"}' -H 'Authorization: Bearer <jwt>'

# 2. register a candidate described by hand
curl -s -X POST localhost:8787/api/loopc/capsules -H 'Authorization: Bearer <jwt>' \
  -d '{"kind":"technique","title":"...","behavior":"...","repo":"...","commit":"...","confidence":0.6}'

# 3. propose + review (bench evidence required)
curl -s -X POST localhost:8787/api/loopc/review -H 'Authorization: Bearer <jwt>' \
  -d '{"proposal":{...},"bench":{...},"approval":{"owner":"owner:you"}}'

# 4. verify the chains
curl -s localhost:8787/api/loopc/verify -H 'Authorization: Bearer <jwt>'
```

## What is still not wired

- **Builder**: turning an adopted capsule into a staged skill still needs a model
  and a review surface.
- **Benchmark adapter**: `bench.Compare` consumes metrics; producing them from
  held-out ARTEX tasks is the next integration.
- **UI**: no page yet. The API is reachable from the typed client once its
  endpoint map is extended with the seven routes above.

## Verifying the wiring

```bash
go build ./...                          # whole repo, including server
go test ./loopc/... -count=1            # 87 unit tests
go test ./server/ -run 'LoopC|Draft'    # 19 HTTP handler tests
```
## Registry of record

The capsule store at `ARTEX_LOOPC_DIR/registry.jsonl` is the registry of record.
The Phase 1 export (`techniques.jsonl`, 96 records) was imported once with
`revenant registry import` and is archived beside the live store
(`/home/kali/ARTEX/loopc-data/techniques.jsonl`); it is not written to again.
Re-running the import is idempotent: 0 added, 96 duplicates.


## Startup verification

On first use the runtime recomputes both hash chains (registry and receipts) and logs
the result. `/api/loopc/status` reports `chain_ok` and `chain_error`. If either chain
is broken, `/api/loopc/review` refuses with 409 and writes no receipt; nothing is
auto-repaired. Capsule appends and reviews are serialized by a per-store mutex, so
read-tail + append is one critical section.


## Regression gate

`loopc/check.sh` runs the build, vet, the Loop C suite and the server Loop C tests.
Baseline after Workstream A/B3 (2026-11-25): **48 loopc tests, 13 server Loop C tests**.
After Workstream E2 (2026-11-25): **60 loopc tests, 14 server Loop C tests** (adds the
five immutable-surface class tests, the malformed/budget/path-trick tests, and the E1
staged-draft loader regression).
After Workstream D (2026-11-25): **66 loopc tests, 14 server Loop C tests** (adds the
runner seam, the no-executor refusal, arm-labelling checks and the D2 falsification).
After Workstream F (2026-11-25): **87 loopc tests, 19 server Loop C tests** (adds the
build package's licence/overlap/secret/determinism/promotion tests and the draft HTTP
surface).
