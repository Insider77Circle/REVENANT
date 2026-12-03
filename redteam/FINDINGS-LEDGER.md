# FINDINGS LEDGER — `findings.jsonl` schema

The ledger is the module's memory: **append-only JSONL**, one JSON object
per line, at `redteam/findings.jsonl`. Each run also
writes its own slice (`runs/<run>/findings.jsonl`) with identical schema.
Status transitions are **new lines, never edits** — the same append-only
discipline as the capsules and Loop C ledgers the module audits
(`macr/capsules/README.md`).

## Record fields

| Field | Type | Meaning |
|---|---|---|
| `id` | string | Finding ID: `RT-<run-year>-<seq>` (e.g. `RT-2026-001`). Stable for the finding's whole life; transitions reuse it. Legacy weak points keep their original IDs (`W1`–`W15`) in `legacy_id` when a run re-interrogates them. |
| `legacy_id` | string \| null | Prior ID for the same condition (e.g. `W1`), or null. |
| `run_id` | string | The run that wrote this line (`2026-12-02-first-run`). |
| `date` | string | ISO date the line was written. |
| `pin` | object | `{repo_commit, registry_head, receipts_head, snapshot}` — each a string or `"UNPINNED"`. The state this line's evidence was read from. |
| `statement` | string | The finding, in one or two sentences, operational consequence first. |
| `source` | string | Evidence pointer: file + line range, ledger record ID, log timestamp, or document + section. A line without a source is invalid. |
| `probe_type` | string | One of the five INTERROGATOR probe types (§Categories A) — the lens that produced the finding. |
| `category` | string | Operational class (§Categories B). |
| `severity` | string | `tier-1` \| `tier-2` \| `tier-3` (mirrors the Nov 25 run: Tier 1 = can cause an out-of-scope action or a breach of the operator; Tier 2 = degrades/fails under real operating load; Tier 3 = trust seam / unaudited surface). Process findings that gate other work carry the tier of what they gate. |
| `confidence` | string | `high` \| `medium` \| `low` — with the standing rule that anything not verifiable from the evidence at hand is stated as undetermined in `statement`/`notes`, never upgraded by tone. |
| `status` | string | Lifecycle state (§Status lifecycle) **as of this line**. |
| `build_order` | string \| null | Build order ID + item ID(s) carrying the fix (e.g. `BO-2026-12-02-redteam-first:BO-2`), or null. |
| `notes` | string | Recurrence history, refusal record, verification pointer, or the undetermined-remainder note. |

## Categories

**A. Probe types** (from the INTERROGATOR charter — every finding names one):
`assumption-breach` · `evidence-stress` · `counterfactual-push` ·
`edge-case-probe` · `second-order-pull`

**B. Operational classes** (defined from the 2026-11-25 run's weak-point
structure; extend only by amending this file, with the run that needed the
new class named):

| Class | Covers | Nov 25 examples |
|---|---|---|
| `destination-control` | Where traffic/agents may reach; scope enforcement | W1 |
| `secrets-at-rest` | Plaintext/unredacted stores, credential concentration | W2 |
| `policy-integrity` | Safety policy as editable data; hardening adoption | W3 |
| `auth-surface` | Authentication, single-admin concentration, token handling | W4 |
| `authorization-path` | Judge/gate behavior inside the approval path | W5, W6 |
| `resource-brakes` | Budgets, quotas, shared-pool exhaustion | W7 |
| `evidence-integrity` | Receipt holes, provenance, chain verification | W8, W9 |
| `approval-plane-bypass` | Behavior change outside the approval plane | W10 |
| `supply-chain` | Unauditable dependencies at the system's center | W11 |
| `exfiltration-fanout` | Finding data leaving the platform's controls | W12 |
| `state-integrity` | Automated verdicts/state changes, volatile audit | W13, W14 |
| `cross-task-influence` | Lesson/memory channels between tasks | W15 |
| `governance-process` | The improvement loop itself: pinning, closure evidence, gate ambiguity, adoption-path blockers | (new, first run 2026-12-02) |

## Status lifecycle

```
open ──▶ build-ordered ──▶ verified-closed
 │            │
 │            └──▶ open            (verification: item landed, weakness persists — partial)
 ├──▶ recurred                     (condition reappears in later evidence after closure or refusal)
 ├──▶ refused-by-owner             (owner's recorded word; never re-proposed — recurrence only)
 └──▶ falsified                    (premise failure banked under bounded recursion — the falsification is the product)
```

Rules:
- `verified-closed` requires a verification-loop line citing the closing
  evidence (test output, file + line, log line) — never a builder's
  assertion alone.
- A `refused-by-owner` finding is never re-proposed. If the condition
  recurs, a new line marks it `recurred` with the new evidence pointer;
  it does not become a fresh proposal.
- Bounded recursion: a build/proposal candidate gets at most 3 adjustments
  (tracked in `notes`); a premise failure moves the finding to `falsified`.
- The current status of a finding is its **latest** line. History is the
  full set of lines with its `id`.
