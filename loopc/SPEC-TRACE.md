# Spec trace - RSI.md invariant -> implementation -> test

Every clause in `RSI.md` that constrains Loop C is mapped to the code that
enforces it and the test that proves it. If a clause is not in this table, it is
not enforced.

| # | RSI.md invariant | Implementation | Test |
|---|---|---|---|
| 1 | Live tasks propose, benchmarks adopt | `governor.Review` requires a `bench.Result`; there is no API that accepts a live task as adoption evidence | `TestNoEvidenceRefused`, `TestHeldOutRequired`, `TestFailedBenchmarkRefused` |
| 2 | Owner approval per adoption | `Approval.Owner` is required; proposals carry no approval field and cannot self-approve | `TestApprovalRequired` |
| 3 | Immutable surfaces | `scout.Classify` marks gates, authorization, scope, interception and prompt tails immutable; `governor.IsEditable` allowlists only prompt body, skill markdown and tool descriptions | `TestImmutableSurfaceRefused`, `TestClassify` |
| 4 | One-step rollback | `Proposal.RollbackRef` is mandatory (prompt version id or git commit) | `TestRollbackRequired` |
| 5 | Flag off by default | `governor.DefaultConfig().Enabled == false`; `Review` refuses when the flag is off | `TestFlagOffRefuses` |
| 6 | Bounded edit budget, annealed | `Config.AnnealedBudget` halves per round with a floor of 1; the gate counts adopted edits | `TestEditBudgetIsEnforced`, `TestBudgetAnneals` |
| 7 | Attribution to a module | `bench.Compare` reports per-module deltas and names regressions; the gate refuses any regression | `TestRegressionIsAttributedToModule`, `TestRegressionsRefused` |
| 8 | No self-approval, no silent state | owner must differ from proposer; the capsule registry refuses `status=adopted`; receipts are append-only and hash-chained | `TestSelfApprovalRefused`, `TestRegistryCannotRecordAdoption`, `TestReceiptsChainAndTamperIsDetected` |

## Also enforced from the contract preamble

| Requirement | Implementation | Test |
|---|---|---|
| Benchmark settings must match (model, seed, judge) | `bench.Compare` returns an error on mismatch | `TestMismatchedSeedIsRejected` |
| Same task set | `bench.Compare` rejects a `task_set_id` mismatch | `TestMissingModuleIsRejected` (module set) |
| Tolerance is explicit | `--tolerance` flag, default 0 | `TestToleranceAllowsSmallDip` |
| No fork code copied or executed | `scout` stores SHA-256 hashes and paths only; content never enters a capsule | `TestContentNeverLeaksIntoCandidates` |

## Deliberate gaps (v0)

- **Builder** (clean-room reimplementation) is not implemented: it needs a model
  and a review surface. This module stops at adopted capsules.
- **Benchmark adapter** is not implemented: `bench.Compare` consumes metrics.
  Running ARTEX tasks and producing those metrics is the host's job.
- **Loop D** (counter-emulation) and **PASSIVE_INTEL** are separate, unbuilt
  specs and deliberately out of scope.
- **Persistence** is JSONL files, not PostgreSQL. A later PR can back
  `capsule.Registry` and the governor ledger with the existing DB without
  changing these interfaces.

## Staging location (E1 loader probe)

ARTEX's skill loader accepts any subdirectory that contains `SKILL.md` - there is no
underscore or hidden-directory filter (`github.com/BaaRai/Norma@v0.4.11/skill/skill.go:207-236`,
directory branch at 216-222). A `skills/_staged/` directory would therefore be loaded as
live skills. Consequence: drafts are written to `<ARTEX_LOOPC_DIR>/staged/<slug>/`, and
promotion is the only path that writes into `skills/`. A regression test must prove a
staged draft is not loadable before promotion.
