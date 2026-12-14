# PIN PACK — BO-2 delivery, 2026-12-14

**Headline: UNPINNED.** The Loop C ledgers do not exist in any location
readable from this host, so no chain head can be established first-hand.
This is the fail-closed outcome BO-2's acceptance criteria provide for:
the verification failure is the pack's headline, and the pack carries no
usable pin. Machine-readable pack: `pin.json` alongside this file
(format: `redteam/pinpack/README.md`).

Generated 2026-12-14 by `redteam/pinpack/pinpack.py` (built under this
same build order; 15/15 tests pass), executing Build Order
BO-2026-12-02-redteam-first item BO-2 against the REVENANT tree at
current main HEAD.

## (a) Repo commit and the Loop C push

REVENANT main HEAD, read first-hand 2026-12-14 via the GitHub API
(`GET /repos/Insider77Circle/REVENANT/git/ref/heads/main`):

```
8ab52574d41ad386ca30bf18a1a81ebdd3d652a8
```

The Loop C push commits (the order asks for `git log --oneline` from the
tree; no local clone of REVENANT exists on this host, so the list below
was read first-hand from the GitHub API commits list for path `loopc/`
on 2026-12-14 — a named substitution, recorded in the completion
report). Author dates 2026-11-25/26; the push landed on REVENANT main
2026-12-01 (MODULE.md §10):

```
1df886494900315abb96921c2ece136cbdb7f1cb  2026-11-25  loopc: Loop C runtime (registry, governor, intake) wired into the server
19eb319f4e525a02f39e27535729e417e9516c35  2026-11-25  loopc: Phase 1 registry importer and 96-record import (C1/C2)
be2a121f7278c254ead217b8fedb754922283ca8  2026-11-25  loopc: A/B3 - serialized chains, startup verification, owner gate, event log, loopc-check
295bb2c746665db8b36ce97eddc87953e5d527ef  2026-11-25  loopc: B4 - real GitHub ingest, archive directory entries, text-based licence detection
12e30f99b93f1e082e8515162512831c26aaa26b  2026-11-26  loopc: E2 - immutable-surface refusal, Files blast radius, staged-draft loader regression
b133e5dfea0f44a18df946debd5d044a58063d52  2026-11-26  loopc: D - benchmark runner seam, no-live-executor refusal, D2 falsification
94d585bddaabf71d2621e9ff8a43fe6ce88a1da6  2026-11-26  loopc: F - deterministic drafting, licence policy, staging, receipt-gated promotion branch
```

## (b) Ledger files — per-file statements

Deployment data dir named for this check:
`/home/hatch/workspace/artex-macr/loopc-data` (the Loop C data directory
on the owner's workstation, where a local deployment would keep its
ledgers). **The directory does not exist.** Per file:

- `registry.jsonl` — **does not exist** in the data dir above.
- `receipts.jsonl` — **does not exist** in the data dir above.
- `units.jsonl` — **does not exist** in the data dir above.

Search record, all first-hand on 2026-12-14, so the absence is
established rather than assumed:

1. Overlay workspace listing (`~/workspace/artex-macr/`): holds
   `macr/` (capsules, governor, registry, builder, scout, benchmarks)
   and `redteam/` — no `loopc/` tree, no data dir, no ledger files
   anywhere in it. This matches the first run's record (2026-12-02):
   the ledgers have never been present on this workstation.
2. REVENANT repo tree at HEAD `8ab52574…` (GitHub API, recursive
   listing of `loopc/` and the root tree): `loopc/` contains Go code
   and docs only (capsule/, governor/, cmd/revenant/, check.sh,
   README/SPEC-TRACE/INGEST/INTEGRATION/DRAFTING-HANDOFF) — no
   `registry.jsonl`, `receipts.jsonl`, or `units.jsonl` anywhere in
   the tree. The ledgers are runtime data-dir files; a deployment
   creates them, and no deployment's data dir is present here.
3. Agent bridge (`~/workspace/agent-bridge/`): outbound orders only
   (1708 / 1759 / 1806, newest 2026-11-25) — no returned ledger copies.

Byte counts: 0 of 3 ledgers present to count; all three are explicitly
declared absent above, per BO-2's acceptance terms. No ledger copy was
edited, truncated, or reformatted — there is nothing to copy.

## (c) Chain-verification output (verbatim)

The generator's output for this pack, verbatim:

```
PIN PACK — UNPINNED
generated: 2026-12-14T08:11:21+00:00
repo commit: 8ab52574d41ad386ca30bf18a1a81ebdd3d652a8 (GitHub API GET /repos/Insider77Circle/REVENANT/git/ref/heads/main, read first-hand 2026-12-14)
data dir: /home/hatch/workspace/artex-macr/loopc-data
chain registry.jsonl: absent from data dir /home/hatch/workspace/artex-macr/loopc-data
chain receipts.jsonl: absent from data dir /home/hatch/workspace/artex-macr/loopc-data
file registry.jsonl: ABSENT (path /home/hatch/workspace/artex-macr/loopc-data/registry.jsonl)
file receipts.jsonl: ABSENT (path /home/hatch/workspace/artex-macr/loopc-data/receipts.jsonl)
file units.jsonl: ABSENT (path /home/hatch/workspace/artex-macr/loopc-data/units.jsonl)
headline: UNPINNED — registry.jsonl: absent from data dir /home/hatch/workspace/artex-macr/loopc-data; receipts.jsonl: absent from data dir /home/hatch/workspace/artex-macr/loopc-data.
```

## (d) Snapshot timestamps

- Pack generated: `2026-12-14T08:11:21+00:00`.
- Per-file snapshot times: not applicable — all three ledgers are
  absent, so no file mtime exists to record; the check time above is
  the timestamp of record for each absence statement. (When a ledger
  is present, the pack records its mtime as the snapshot time; see
  `pin.json` field `snapshot_mtime`.)

## What unblocks a PINNED pack

A Loop C deployment's data dir — from the lab deployment when it
stands up, or the Kali builder host's tree — supplied to the
generator:

```
python3 redteam/pinpack/pinpack.py build --data-dir <data dir> \
    --repo-commit <REVENANT main HEAD> --out pin.json
```

The generator verifies both chains itself and fails closed on any
break; a PINNED result then pins the state for a Mode 2 run. Until
then, Mode 2 runs from this host remain UNPINNED and advisory
(MODULE.md §3), and finding RT-2026-002 stays open.
