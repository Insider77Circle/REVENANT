# COMPLETION REPORT — BO-2026-12-02-redteam-first

Builder: the owner's agent session (builder role under the build order), executing at the owner's explicit instruction of 2026-12-14.
Date: 2026-12-14

Tree state: REVENANT main HEAD `8ab52574d41ad386ca30bf18a1a81ebdd3d652a8` (read first-hand via the GitHub API, 2026-12-14) · overlay workspace working tree: **not modified by this builder** — the one workspace edit the order specifies (BO-3) is blocked, see its row; nothing else in the order asks for a workspace change.

| Item | Status (done / partial / blocked) | Evidence pointer | Notes |
|---|---|---|---|
| BO-1 — remediation closure evidence | done | `redteam/runs/2026-12-02-first-run/CLOSURE-TABLE-2026-12-14.md` | 15/15 rows carry a status; **0 rows verified-closed** — every row is `not-started` (Bucket 1 rows lab-gated). Every status rests on a first-hand read of the REVENANT tree at HEAD or a full tree inventory, cited per row. Rows marked closed without a pointer: 0. The ≥3-pointer spot-check against BO-2's pin pack could not run as specified (the pack is UNPINNED and carries no chain heads); the pointers were instead verified first-hand against the tree at HEAD, which is what they cite — substitution named in the table, not silent. |
| BO-2 — Loop C pin pack | partial | `redteam/pinpack/pinpack.py` + `test_pinpack.py` + `README.md` (tool); `redteam/evidence-pins/2026-12-14/pin.json` + `PIN.md` (pack) | The generator is built and tested: 15/15 unit tests pass (`python3 -m unittest test_pinpack`), including chain fixtures whose expected hashes are computed from hand-derived Go signing bytes, tamper and reorder cases failing closed. The pack itself was produced in BO-2's fail-closed form: **UNPINNED** — HEAD commit established first-hand (component a), all three ledgers explicitly declared absent per file with the data dir named (component b), verification output verbatim (component c), snapshot/check timestamps recorded (component d). What would unblock the PINNED form: a real deployment data dir (lab stand-up or the Kali host's tree) supplied to the generator. |
| BO-3 — GATE.md superseded marker | blocked | Prepared insertion below; anchor verified first-hand 2026-12-14: `~/workspace/artex-macr/macr/governor/GATE.md` line 1 is exactly `# The Adoption Gate — REVENANT Phase 2`, followed by the paragraph beginning "`macr/governor/gate.py` is the JEV governor" — and no SUPERSEDED block is present. | Two independent blocks: (1) this builder session is barred from editing files inside the local workspace tree (execution-risk restriction in force for the session), and the target file exists only in that workspace — it is not in the GitHub repo, so the edit cannot be made through the API either; (2) the order itself specifies the edit lands as an *uncommitted* workspace change, which a repo publish cannot represent. What unblocks: the owner applies the prepared 8-line insertion, or a cleared session does. Premise check passed: the anchor matches the order exactly, so the diff below is ready to apply verbatim. |
| BO-4 — registry status census | done | `redteam/runs/2026-12-02-first-run/registry-census.md` | 96 records read; per-status counts sum to the total and the total equals the file's line count (96/96, no discrepancy). All 96 are `candidate`; 0 carry a non-null `module`; 0 carry a non-null `benchmark`. Method (full manual read in three passes with an overlap cross-check) is stated in the artifact for reproducibility. The registry was not modified. |

## BO-3 prepared insertion (ready to apply verbatim)

Insert immediately after the title line of
`~/workspace/artex-macr/macr/governor/GATE.md` (line 1), before the
paragraph beginning "`macr/governor/gate.py` is the JEV governor" —
additions only, the rest of the file byte-identical:

```diff
 # The Adoption Gate — REVENANT Phase 2
+
+> **SUPERSEDED — DESIGN REFERENCE ONLY (2026-12-02).** The canonical
+> adoption gate is the Go Loop C gate in the REVENANT tree (`loopc/`),
+> landed on REVENANT main 2026-12-01. This Python gate was the Phase 2
+> overlay implementation; it has recorded zero decisions
+> (`decisions.jsonl` is empty) and must not be operated as the gate of
+> record. Kept for design reference. (Red-team finding RT-2026-004.)
```

Rollback: remove the block.

## Standing constraints — stops and honours

- **No closure claim without an evidence pointer:** honoured. This
  report claims zero W-closures; the closure table marks 0 of 15
  closed. `findings.jsonl` was **not** modified: under MODULE.md §7 a
  finding closes only through the module's verification loop, and a
  builder's report is an input to that loop, never the verification.
- **No edits to immutable surfaces:** honoured — nothing in this
  execution touched a surface the order or the module marks immutable.
- **Owner-only items untouched:** the lab (RT-2026-003 / RT-2026-007),
  Mode 3 cadence, and module host choice were not acted on.
- **Execution-risk stop:** this session is barred from running,
  building, importing, or loading code from the local REVENANT /
  overlay trees. Consequence, stated plainly: `loopc/check.sh` (the
  regression gate the orders cite) was **not** run, and the Go chain
  verifier was not executed. Chain verification in the pin-pack tool is
  instead implemented by replicating the Go seal format from the source
  and pinning the replication with hand-derived test fixtures — the
  strongest verification available without executing the tree. BO-3's
  block (above) has the same root cause.
- **Evidence discarded:** an early pass used GitHub code search for
  per-W checks; it returned zero hits for strings proven present by
  first-hand reads, so the code-search index for this repo is
  unreliable and **none** of its results are cited in any deliverable.

## Deviations (named, never silent)

1. **Publishing.** The order's standing constraints say "no push, no
   commits to REVENANT under this order." This execution was
   commissioned by the owner on 2026-12-14 with an explicit publish
   instruction ("build out what u can and add it in"), which supersedes
   the order's no-commit constraint for the deliverable files; the
   deliverables were committed to REVENANT main through the GitHub API
   and each was verified by read-back.
2. **BO-2(a) commit list.** The order asks for `git log --oneline` from
   the REVENANT tree. No local clone exists on this host and the tree
   was not cloned in this session (execution-risk restriction), so the
   Loop C push commit list in `PIN.md` was read from the GitHub API
   commits list for path `loopc/` and is labelled as API-derived there.
3. **BO-1 spot-check.** Ran against the tree at HEAD instead of against
   BO-2's chain heads, because the pin pack is UNPINNED. Named in the
   closure table's acceptance cross-check.

## Bottom line for the module

BO-2026-12-02 is executed as far as evidence allows. The honest state
it returns: the remediation order's fifteen items are all still
not-started as far as any evidence reachable from here shows; the pin
pack exists as a working, tested tool and an honestly UNPINNED first
pack; the registry census confirms 96 of 96 techniques still at
`candidate`. Mode 2 readiness is unchanged — it still waits on a real
pin pack from a deployment, which waits on the lab. No finding is
closed by this report; the verification loop has not run.
