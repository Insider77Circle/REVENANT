# FRONTIER — information-gain frontier scoring

> **Status: DESIGN (2026-12-09)** — a governed candidate module under REVENANT's Loop C adoption gate. Not built, not enabled. This document is the design contract a build must satisfy.
>
> **Defensive research only.** FRONTIER is a component of REVENANT, a defensive-research overlay for ARTEX. See the disclaimer in the [repository README](../../README.md).

## The problem it removes

Stock ARTEX dispatches intents by planner intuition. On a wide asset graph, early budget spent on low-yield branches is the silent killer: findings arrive late, and the run's budget dies in the shallows before the deep graph is reached. Nothing in the dispatch decision is measured, so nothing in it can improve.

## Mechanism

FRONTIER scores every unexplored node on the frontier of the asset graph — assets and surfaces adjacent to what is already known — and re-ranks the intent queue by **expected information gain**:

- **Bridge / articulation score** — nodes whose exploration connects otherwise separate regions of the graph.
- **Betweenness** — nodes lying on many shortest paths between known assets; compromising or characterizing them unlocks disproportionate reach.
- **Unexplored-neighborhood mass** — how much unknown graph a single intent is expected to reveal.
- **Asset criticality prior** — what the node is (identity, data store, edge device), from the asset record, not from the planner's mood.

Every re-ranked intent carries its score and the terms that produced it. The planner's intuition becomes arithmetic — and arithmetic can be audited, benchmarked, and improved.

## Integration contract

- **Reads (read-only):** the asset graph and the exploration graph.
- **Writes:** intent priority annotations only. FRONTIER never creates or deletes intents, never widens scope, and never touches scope, authorization, or allowlist surfaces — those are immutable under the RSI contract.
- **Flag:** `FRONTIER_ENABLED`, default **off**. With the flag off, dispatch is byte-identical to baseline ARTEX.

## Governance

FRONTIER is a policy module, and policy changes confound technique benchmarks: a technique can look better merely because it was dispatched earlier against a warmer graph. Adoption therefore requires **factorial benchmarking** on held-out lab targets — planner {baseline, FRONTIER} × technique {baseline, candidate}, same seeds — so the policy effect and the technique effect are measured separately. Adoption additionally requires the standard gate: passing benchmark + recorded owner approval + hash-chained receipt.

## Metrics and falsifiers

Primary metrics, baseline planner vs FRONTIER, held-out suite, paired seeds:

- **Time-to-first-finding** (wall-clock and tokens).
- **Findings per 1,000 tokens** at fixed budget.
- **Coverage** — fraction of the reachable asset graph characterized at budget exhaustion.

**Kill criteria (pre-registered):** FRONTIER stays a candidate and this design is archived with its results if, across the benchmark suite, it improves neither primary efficiency metric by at least 10%, **or** it regresses coverage by more than 5%. A module that cannot beat intuition measurably has no claim on the dispatch path.

## What FRONTIER is not

It does not raise the capability ceiling — it finds the high-value paths sooner. Capability growth is REVENANT's job; not re-testing ruled-out space is NEGATIVE GRAPH's job. FRONTIER decides where the next unit of budget earns the most.
