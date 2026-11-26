# Spec trace - RSI.md invariant -> implementation -> test

Every clause in `RSI.md` that constrains Loop C is mapped to the code that
enforces it and the test that proves it. If a clause is not in this table, it is
not enforced.

| # | RSI.md invariant | Implementation | Test |
|---|---|---|---|
| 1 | Live tasks propose, benchmarks adopt | `governor.Review` requires a `bench.Result`; there is no API that accepts a live task as adoption evidence | `TestNoEvidenceRefused`, `TestHeldOutRequired`, `TestFailedBenchmarkRefused` |
| 2 | Owner approval per adoption | `Approval.Owner` is required; proposals carry no approval field and cannot self-approve | `TestApprovalRequired` |
| 3 | Immutable surfaces | `governor.SurfaceViolations` refuses any proposal whose `Files` touch `guard/`, `intercept/`, `egress/`, `server/auth.go` or a code-owned prompt-tail file, before evidence is evaluated; `scout.Classify` marks the same areas immutable for diffs; `governor.IsEditable` allowlists only prompt body, skill markdown and tool descriptions | `TestImmutableSurfaceRefused`, `TestImmutableSurfaceClassesRefused`, `TestSurfaceCheckDefeatsPathTricks`, `TestClassify` |
| 4 | One-step rollback | `Proposal.RollbackRef` is mandatory (prompt version id or git commit) | `TestRollbackRequired` |
| 5 | Flag off by default | `governor.DefaultConfig().Enabled == false`; `Review` refuses when the flag is off | `TestFlagOffRefuses` |
| 6 | Bounded edit budget, annealed | `Config.AnnealedBudget` halves per round with a floor of 1; the gate counts adopted edits | `TestEditBudgetIsEnforced`, `TestBudgetAnneals` |
| 7 | Attribution to a module | `bench.Compare` reports per-module deltas and names regressions; the gate refuses any regression | `TestRegressionIsAttributedToModule`, `TestRegressionsRefused` |
| 8 | No self-approval, no silent state | owner must differ from proposer; the capsule registry refuses `status=adopted`; receipts are append-only and hash-chained | `TestSelfApprovalRefused`, `TestRegistryCannotRecordAdoption`, `TestReceiptsChainAndTamperIsDetected` |

## Owner rulings (F, 2026-11-25)

Recorded verbatim from the remainder build order:

- **F0.1 (copyleft): option (b).** Drafting from copyleft sources is allowed as
  **behaviour-only text with attribution**. Unknown licence still blocks drafting.
  Permissive licences draft normally.
- **F0.2 (promotion): option (b).** Promotion is **the owner merging a staged branch**.
  The server never commits a promotion itself. A governor receipt is required before a
  promotion branch is prepared.

## Also enforced from the contract preamble

| Requirement | Implementation | Test |
|---|---|---|
| Benchmark settings must match (model, seed, judge) | `bench.Compare` returns an error on mismatch | `TestMismatchedSeedIsRejected` |
| Same task set | `bench.Compare` rejects a `task_set_id` mismatch | `TestMissingModuleIsRejected` (module set) |
| Tolerance is explicit | `--tolerance` flag, default 0 | `TestToleranceAllowsSmallDip` |
| No fork code copied or executed | `scout` stores SHA-256 hashes and paths only; content never enters a capsule | `TestContentNeverLeaksIntoCandidates` |

## Benchmark runner (D)

`bench.Runner` runs the same held-out task list through both arms with identical
settings (model, profile, seed, judge, budget), refuses an arm that returns the
wrong variant label, and feeds the runs to `Compare` so regressions stay
attributed to a module. Live task execution is deliberately absent: the future
executor will drive a live ARTEX server and read `GET /api/tasks/{id}/outcome`.
With no executor the runner returns `no live executor configured` and a zero
result - no evidence is produced. Tests: `TestRunnerWithoutExecutorReportsNoEvidence`,
`TestRunnerRunsPairedArmsWithIdenticalSettings`, `TestRunnerRejectsMislabelledArm`,
`TestRunnerRejectsTaskWithoutModule`, `TestD2GuttedCandidateIsRefusedEndToEnd`.

## Drafting and promotion (F)

`loopc/build` renders deterministic drafts with a template builder (no model). Staging
root is `<ARTEX_LOOPC_DIR>/staged/<slug>/` holding `SKILL.md` and `draft.json`; drafting
runs inside the ingest job (`draft:true`) while the source text is in memory, so no
source-text cache exists. The non-ingest `POST /api/loopc/drafts` is refused with that
reason. Checks fail closed and are recorded in `draft.json`: slug plus live-name
uniqueness, description, real-parser frontmatter (`skill.LoadDir`), six sections with a
non-empty Procedure, code lines (<=10 standard, exactly 0 copyleft), 8-word shingle
overlap below 20%, ingest secret patterns, size caps, and complete provenance. A slug
collision with a different draft is refused, never overwritten.

Licence policy per ruling F0.1: `unknown` blocks; copyleft drafts only as behaviour-only
text with repo, commit and SPDX licence in References (`copyleft-behaviour-only`);
permissive drafts run the standard checks.

Promotion per ruling F0.2: `POST /api/loopc/drafts/{id}/promote` requires an adopted
governor receipt whose proposal id matches the draft, plus `ARTEX_LOOPC_REPO`. It
prepares `loopc/promote-<slug>` in a git worktree, writes `skills/<slug>/SKILL.md` and
`promotion.json` there, commits on that branch, and returns the branch name. It never
writes into `skills/` on the main line. Until a live benchmark executor exists no draft
can have an adopted receipt, so promotion preparation refuses; that is correct.

Tests: `TestBuildProducesDeterministicSkillMD`, `TestBuildRejectsUnknownLicence`,
`TestBuildRejectsCopyleftWithCodeBlock`, `TestBuildAllowsCopyleftBehaviourOnlyWithAttribution`,
`TestBuildAllowsPermissiveCodeBlockWithinLimit`, `TestBuildRejectsSecretInBody`,
`TestBuildRejectsHighOverlap`, `TestBuildRejectsDuplicateSlug`,
`TestBuildRejectsIncompleteProvenance`, `TestBuildRejectsOversizedBody`,
`TestSlugSanitisesTraversal`, `TestSectionAndFrontmatterChecks`,
`TestStagingLifecycleStaysInsideRoot`, `TestListStagedSkipsMalformedEntries`,
`TestWriteStagedRefusesSlugCollision`, `TestPreparePromotion*`,
`TestLoopCDraftListGetDelete`, `TestLoopCDraftAfterIngestRefused`,
`TestLoopCPromoteRefusedWithoutReceipt`, `TestLoopCPromoteRequiresRepository`,
`TestLoopCPromotePreparesBranchWithReceipt`.

## Deliberate gaps (v0)

- **Builder** (clean-room reimplementation) is not implemented: it needs a model
  and a review surface. This module stops at adopted capsules.
- **Benchmark runner** is implemented as a seam: `bench.Runner` runs both arms
  through an `Executor` and feeds `bench.Compare`. No live executor exists under
  this order (no PostgreSQL, no LLM key); with none configured it returns
  `no live executor configured` and produces no evidence. D2 proves a gutted
  candidate is refused end to end (`TestD2GuttedCandidateIsRefusedEndToEnd`).
- **Loop D** (counter-emulation) and **PASSIVE_INTEL** are separate, unbuilt
  specs and deliberately out of scope.
- **Persistence** is JSONL files, not PostgreSQL. A later PR can back
  `capsule.Registry` and the governor ledger with the existing DB without
  changing these interfaces.

## Immutable surfaces (E2)

The gate refuses a proposal whose `Files` list is empty ("malformed proposal: no
files listed") and any proposal that touches one of these repository paths. The
refusal is recorded in the receipt (`surface` field) and does not consume edit
budget.

| Class | Match | Why |
|---|---|---|
| `guard` | prefix `guard/` | tool-call safety gate |
| `intercept` | prefix `intercept/` | interception approval path |
| `egress` | prefix `egress/` | outbound traffic controls |
| `auth` | exact `server/auth.go` | authentication and sessions |
| `prompt_tail` | exact matches below | code-owned tails appended after the editable prompt body |

Prompt-tail files enumerated from the agent prompt construction code:

| File | Defines |
|---|---|
| `agent/untrusted_prompt.go` | `untrustedContentTail`, `untrustedDataRules`, `compactorDataRule` |
| `agent/data_envelope.go` | code-owned data-envelope frame and per-message nonce |
| `agent/noise_profile.go` | `noiseProfileBlock` |
| `agent/budget.go` | `plannerBudgetBlock` |
| `agent/goals.go` | `goalsScopeTail` |
| `agent/planner.go` | `plannerGoalAnchor` and the planner system-prompt tail |
| `agent/worker.go` | `artifactSpec` (section [C]) and the worker static tail |
| `agent/mainagent.go` | main-agent tail composition |
| `agent/chat.go` | chat system-prompt tail composition |
| `agent/compaction.go` | compactor data-rule composition |

Path matching normalises case, backslashes and `.`/`..` segments; absolute or
repository-escaping paths are refused as `outside_repo`. Tests:
`TestProposalWithoutFilesIsRefused`, `TestImmutableSurfaceClassesRefused` (one
per class), `TestCleanFilesPassSurfaceCheck`,
`TestSurfaceRefusalDoesNotConsumeBudget`, `TestSurfaceCheckDefeatsPathTricks`.

## Staging location (E1 loader probe)

ARTEX's skill loader accepts any subdirectory that contains `SKILL.md` - there is no
underscore or hidden-directory filter (`github.com/BaaRai/Norma@v0.4.11/skill/skill.go:207-236`,
directory branch at 216-222). A `skills/_staged/` directory would therefore be loaded as
live skills. Consequence: drafts are written to `<ARTEX_LOOPC_DIR>/staged/<slug>/`, and
promotion is the only path that writes into `skills/`. The regression test is
`TestLoopCStagedDraftNotLoadableBeforePromotion` (server package): a fixture skill placed
under `<ARTEX_LOOPC_DIR>/staged/<slug>/` is not returned by `loadSkillsConfined` on the
live skills root.
