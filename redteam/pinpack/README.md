# Pin pack generator — `pinpack.py`

REVENANT overlay tooling for the ARTEX RED TEAM module. Implements the
pin discipline of `redteam/MODULE.md` §3 and Build Order
BO-2026-12-02-redteam-first, item BO-2.

## What a pin is

Before a Mode 2 audit reads the Loop C ledgers, the state under review
is pinned: the REVENANT repo commit, the registry chain head, the
receipts chain head, and the snapshot time of every file read. Findings
cite the pin. A state that cannot be pinned first-hand is **UNPINNED**
and any findings against it are advisory only — pin discipline is not
satisfied by another agent's report of a commit hash.

## Usage

```
python3 pinpack.py build  --data-dir DIR --repo-commit <40-hex SHA> \
    [--repo-source "how the commit was established"] [--out pin.json]
python3 pinpack.py verify --pack pin.json --data-dir DIR
python3 -m unittest test_pinpack -v        # tests (this directory)
```

Exit codes: `0` = PINNED / pack matches; `1` = UNPINNED or mismatch
(the pack is still written — it is evidence); `2` = usage error or
refusal (for example, a repo commit that is not a full 40-hex SHA: a pin
names the exact commit or says UNPINNED, it never approximates).

## Pack format (JSON, `pack_version: 1`)

| Field | Meaning |
|---|---|
| `generated_at` | UTC time the pack was built |
| `generator` | this tool |
| `repo.commit` / `repo.source` | the pinned commit and how it was established |
| `data_dir` | the Loop C data directory read |
| `status` | `PINNED` or `UNPINNED` |
| `headline` | one line; on failure it IS the failure (fail-closed, MODULE.md rule 5) |
| `chains.registry.jsonl` / `chains.receipts.jsonl` | `present`, `records`, `head`, `verified`, `detail` per chain |
| `files[]` | per ledger (`registry.jsonl`, `receipts.jsonl`, `units.jsonl`): presence, byte count, whole-file SHA-256, snapshot (mtime) time |

`status` is `PINNED` only when the commit is a full SHA **and** both
chains are present, non-empty, and verify. `units.jsonl` carries no
chain head in the §3 pin; its presence, byte count, digest, and
snapshot time are recorded under `files[]` but it does not gate the pin.

## How chain verification works

The Go writers seal each record as `SHA-256(Go-JSON(record with hash
emptied))` — see `loopc/capsule/capsule.go` (`Capsule.Seal/Verify`) and
`loopc/governor/gate.go` (`Receipt.Seal/VerifyLedger`). `pinpack.py`
re-implements that marshaling in Python stdlib: struct field order,
`omitempty`, Go's HTML-safe string escaping (`<`, `>`, `&` become
`\u003c` etc.), and Go's float64 formatting. Verification walks the
chain exactly as the Go `Verify` does: each record's `prev_hash` must
equal the previous record's `hash`, and each `hash` must recompute.
Anything else — a missing file, an empty ledger, one unparsable line, a
single altered byte — makes the pack UNPINNED with the failure as its
headline. Ledgers are read, never written, truncated, or reformatted.

## Limits, stated plainly

- Verification is exact for records whose values marshal identically
  under the replicated encoding. The test suite pins the serializer
  against hand-derived signing bytes taken from the Go struct
  definitions, including escaping and float edge cases. Any residual
  doubt resolves toward UNPINNED — the safe direction: a false UNPINNED
  costs a re-run, a false PINNED would poison every finding citing it.
- The tool executes nothing from the tree it pins and needs no Go
  runtime; it also cannot attest a deployment it cannot read. A pin
  pack is produced from a data directory supplied by the operator of
  the deployment — which is where the ledgers live.
