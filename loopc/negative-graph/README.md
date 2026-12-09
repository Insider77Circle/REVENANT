# NEGATIVE GRAPH — failure-constraint propagation

> **Status: DESIGN (2026-12-09)** — a governed candidate module under REVENANT's Loop C adoption gate. Not built, not enabled. This document is the design contract a build must satisfy.
>
> **Defensive research only.** NEGATIVE GRAPH is a component of REVENANT, a defensive-research overlay for ARTEX. See the disclaimer in the [repository README](../../README.md).

## The problem it removes

ARTEX records what it tried. It does not *generalize* failure. A filter that kills one encoded payload will be re-tested with forty more; a dead service class will be probed again on every new asset that resembles the last one. In long engagements, redundant attempts against already-ruled-out space are plausibly the single largest waste of budget — and the waste grows with run length, because every un-generalized failure leaves its whole subtree open.

## Mechanism

Borrowed from constraint-satisfaction solvers: a failure is not an endpoint, it is a **constraint**.

1. **Failure records.** Every failed intent produces a structured record: asset, technique class, failure mode (blocked, filtered, absent, refused, timeout), and the evidence for that classification.
2. **Generalization.** A generalizer clusters failure records into *constraint candidates* — e.g. "this filter class kills encoded payloads" — each with a scope (asset class × technique class × failure mode), an evidence count, and a confidence.
3. **Propagation.** Adopted constraints annotate the exploration graph; matching frontier branches are pruned before dispatch, with the pruning decision and its constraint cited in the run record.
4. **Defeasibility.** Constraints are not dogma. New contradicting evidence reopens the pruned space automatically; every constraint carries a TTL and is revalidated against fresh observations.

## The starvation problem — and the probation quota

The sharp failure mode of any pruning system is a wrong early conclusion silently blocking a capability that would have worked — worst of all, a *newly adopted technique* that has never been exercised in the pruned class. NEGATIVE GRAPH therefore enforces a **probation quota**: every newly adopted technique receives a protected exploration budget that no constraint may prune. Constraints can only spend the budget of techniques that have already had their fair trial.

## Governance

Constraints are candidates, exactly like techniques. A constraint is adopted only through the same gate — held-out benchmark + recorded owner approval — and the benchmark question is specific: *does this constraint save tokens without losing findings?* Every suppression a constraint causes is written to the hash-chained receipt log (constraint id, intent suppressed, rationale), so the governor can audit not only what the system did, but what it decided never to try. Constraints never apply to scope, authorization, or allowlist surfaces.

## Metrics and falsifiers

Measured on the held-out benchmark suite, paired seeds, long-run scenarios emphasized:

- **Token savings** vs baseline on identical goals.
- **Findings lost** — findings the baseline reached that the constrained run did not.
- **Replay audit** — suppressed intents replayed offline; fraction that would have succeeded.

**Kill criteria (pre-registered):** NEGATIVE GRAPH stays a candidate and this design is archived with its results if findings lost exceed 2% on the benchmark suite, **or** token savings fall below 15% in long-run scenarios, **or** the replay audit shows adopted constraints suppressing would-have-succeeded paths above the registered threshold. A memory that costs findings is worse than no memory.

## What NEGATIVE GRAPH is not

It does not decide where to look — that is FRONTIER. It does not add capability — that is REVENANT. It makes sure the system never pays twice for the same lesson, and it keeps the receipts to prove the lesson was real.
