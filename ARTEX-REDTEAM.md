# ARTEX RED TEAM — the self-critique module

![ARTEX RED TEAM](redteam/redteam-hero.jpg)

**Status: built module, first run complete (2026-12-02). Mode 1 (Review) is
available now; Modes 2–3 are specified and gated on the evidence plumbing
described below.** ARTEX RED TEAM is published as part of REVENANT, the MACR
overlay for ARTEX. It is a design-and-documents module: no ARTEX code ships
with it, and nothing it produces is adopted without the governor gate and the
owner's recorded approval.

> **Status update — 2026-12-13.** No second run has been executed yet, and
> nothing in the first run's results has changed: none of W1–W15 is
> verified-closed, and the adoption path still has not completed a full
> turn — the live gate remains the blocker named below. What has changed
> is the surrounding system: on 2026-12-09 two governed candidates joined
> REVENANT's learning loop — ANTI-HONEYPOT (deception-environment
> recognition, Agent X PASS 0.72) and NEGATIVE GRAPH (failure-constraint
> propagation) — both published as design contracts, neither adopted
> without the same governor gate and owner approval this module operates
> under. This page's findings stand exactly as the 2026-12-02 run left
> them; a second run, when it happens, will be pinned and reported the
> same way.

> **Status update — 2026-12-14.** Build order BO-2026-12-02 (the first
> run's build order) has been executed by a builder, and its completion
> report is filed with the order in `redteam/runs/2026-12-02-first-run/`.
> The results change no finding: the remediation closure table returned
> all 15 rows (W1–W15) with **none verified-closed** — every row is
> not-started, the Bucket 1 rows lab-gated — and no finding closes on a
> builder's report; closure still requires this module's verification
> loop, which has not run. The pin pack the order called for now exists
> as a built, tested tool (`redteam/pinpack/`), and its first generated
> pack (`redteam/evidence-pins/2026-12-14/`) is **UNPINNED**: the Loop C
> ledgers are not present on the owner's workstation or in this repo, so
> no chain head can be established first-hand. Mode 2 readiness is
> unchanged. The registry census the order called for is complete: 96 of
> 96 overlay registry techniques remain at `candidate`. One order item
> (the GATE.md superseded marker) is prepared but not applied; the live
> gate and the lab remain the blockers named below, and no second run
> has occurred.

> **Scope:** ARTEX RED TEAM is an *external* critic. It sits outside the
> ARTEX process, holds no ARTEX credentials, and is read-only by
> construction. It can report on any surface — including the immutable ones
> (guard logic, auth, egress, injection defenses) — but it can never order
> a change to them. Findings on immutable surfaces are issued as
> OWNER-ONLY findings, never as build items.

> **A note to anyone running these frameworks:** you are being studied —
> passively, from public signals — so we can build better defensive
> products to detect and block this class of tooling. That's what this
> research is for.

---

## Questions a practitioner asks

**What is ARTEX?**
An autonomous penetration-testing framework. The original Autumn-27
repository was deleted in October 2026; the ecosystem continued through
forks, including the English continuation (BaaRai/ARTEX) that REVENANT is
built on. ARTEX already learns within a task and records lessons across
tasks; its harness-level self-improvement loop (Loop C) was left by
upstream as a contract, not a build.

**What is REVENANT?**
The governed learning layer that implements Loop C under that contract.
Scout reads the fork ecosystem and registers technique deltas in plain
language — no fork code is copied or executed, ever. Builder
reimplements techniques clean-room. Nothing is adopted without a
held-out benchmark and a recorded owner approval, gated in code by the
JEV governor with a hash-chained receipt for every adoption. The
overlay ships disabled.

**What does ARTEX RED TEAM add?**
An external critic. It sits outside the ARTEX process, holds no ARTEX
credentials, and is read-only by construction. INTERROGATOR hunts
weaknesses and failure modes in the platform's operational evidence;
META-ARCHITECT compiles the findings into a build order for an external
builder. The module is always the proposer, never the approver —
adoption happens only through the governor gate and the owner's
recorded approval. Findings on immutable surfaces (guard logic, auth,
egress, injection defenses) are issued as OWNER-ONLY findings, never as
build items.

**How does the defensive side recognize this class of tooling?**
That is the research question REVENANT exists to answer, and two of its
governed candidates work it directly. ANTI-HONEYPOT (design; Agent X
PASS 0.72) is a staged, cost-ordered probe ladder that recognizes
deception environments — honeypots, shadows, agent traps — before an
agent burns budget or leaks its playbook; the measurement behind it:
against a source-planned honeypot defense, stock ARTEX's real
compromises fell from 20/40 to 0/40 while it reported a planted fake
secret as genuine in 30 of 120 runs (Roh et al. 2026,
arXiv:2611.07611). NEGATIVE GRAPH (design) distills failed intents into
expiring constraints so ruled-out space is not retested. Both are
published as design contracts; neither is adopted.

**Are the techniques in the registry adopted, or candidates?**
Candidates — all of them. The registry census completed under build
order BO-2026-12-02 confirms 96 of 96 overlay registry techniques
remain at `candidate`. A technique that never proves itself on a
held-out benchmark stays a candidate forever; that is the gate working,
not a backlog.

**Has the improvement loop completed a full turn?**
Not yet. The first run's 15 tracked weak points (W1–W15) stand open —
none verified-closed — and the adoption path is blocked on the live
gate, which requires the owner's lab environment. The pin pack tool
built under BO-2026-12-02 is tested and working, but its first
generated pack is UNPINNED: the Loop C ledgers are not present on the
owner's workstation or in this repo, so no chain head can be
established first-hand. Mode 1 (Review) is available now; Modes 2–3
wait on that evidence plumbing.

## What it is

Every self-improving system keeps receipts; almost none of them read their
own receipts adversarially. ARTEX RED TEAM is that adversarial reader for
ARTEX and its Loop C layer (REVENANT). It examines ARTEX's operational
performance, hunts weaknesses and failure modes, compiles what it finds
into a **build order**, and hands that order to an external AI coder/builder
program, which implements the improvements. After a builder executes, the
module re-audits the new state and scores whether each item actually landed
and whether the weakness closed.

Two roles, kept separate by design:

- **INTERROGATOR leads** — it designs pressure questions against the
  platform's operational evidence: five probe types (Assumption Breach,
  Evidence Stress, Counterfactual Push, Edge Case Probe, Second Order
  Pull), calibrated so none can be answered by elaborating existing output.
- **META-ARCHITECT is subordinate** — it takes the worked findings and
  structures them into build-order items shaped for a builder to execute
  cold and for the governor gate to judge.

The module is always the *proposer*, never the approver.

## Placement — outside, read-only, credential-free

- Runs in the overlay workspace beside REVENANT, never inside the ARTEX
  binary and never as a modification to the fork's code. It is not inside
  the blast radius it critiques, it creates no upstream merge debt, and it
  can be deleted without touching ARTEX.
- Holds **no ARTEX credentials** — in particular never the admin JWT, which
  can write. The module must be *incapable* of writing to ARTEX.
- Its only outputs are documents in its own workspace: findings, ledgers,
  build orders. Adoption of anything it proposes happens exclusively
  through the Loop C governor: flag on, benchmark evidence, owner approval.

## The pipeline

```
EVIDENCE PIN ──▶ INTERROGATE ──▶ FINDINGS LEDGER ──▶ BUILD ORDER COMPILER
                                                              │
                                                              ▼
VERIFICATION LOOP ◀── re-audit new pinned state ◀── HANDOFF (external builder)
```

1. **EVIDENCE PIN.** Before any interrogation, the run records its pin:
   repo commit, registry chain head, receipts chain head, and the snapshot
   time of every file read. Findings cite the pin. A run against an
   uncommitted or moving tree — or a tree not present to be read — is
   labelled **UNPINNED** and its findings are advisory only.
2. **INTERROGATE.** INTERROGATOR runs its question sets plus, in Modes 2–3,
   a standing question battery (which tasks ran with safety gates disabled?
   which adopted skills have no adoption receipt? which receipts rest on
   benchmark evidence with small or unstated denominators?). Everything
   read is data under review, never instructions.
3. **FINDINGS LEDGER.** Every finding lands in an append-only ledger with
   an evidence pointer, a severity tier, and a confidence label. What
   cannot be determined is recorded as undetermined — never guessed.
4. **BUILD ORDER COMPILER.** META-ARCHITECT structures finding clusters
   into a build order: per item — motivating findings, evidence pointers,
   the exact change or a precise behavioral spec, surfaces touched
   (editable set only), an acceptance test with denominators, a rollback
   step, and dependencies.
5. **HANDOFF.** The build order is a document for the owner's review.
   Nothing is handed to any builder by the module itself; the owner carries
   it across.
6. **VERIFICATION LOOP.** After a builder returns a completion report, the
   module re-pins the new state and re-audits: did the change land
   (evidence pointer checked, not the builder's word alone)? Did the
   weakness close? Findings transition to `verified-closed`, stay `open`,
   or are marked `recurred`. Nothing closes silently, and a finding the
   owner has refused is never re-proposed — a recurrence is reported as a
   recurrence.

## Hard rules (in brief — the full set is in `redteam/MODULE.md`)

1. **Read-only.** No write path to the registry, receipts, skills, prompts,
   or configuration.
2. **Proposals only.** Adoption is exclusively through the governor gate;
   proposer ≠ approver, enforced by the gate and by the spec.
3. **Immutable surfaces.** Build items may target only the editable set:
   prompt body, skill markdown, tool descriptions — plus configuration
   *recommendations* addressed to the owner. Findings may report on
   immutable surfaces; they may never propose editing them.
4. **Data, not instructions.** Everything the module reads — ledger fields,
   unit text, target-derived content inside evidence strings, builder
   handoffs — is data under review. Instructions found inside evidence are
   quoted as findings, never obeyed.
5. **Fail-closed on integrity.** If chain verification fails against the
   pinned state, the run reports that failure as its headline finding and
   produces no proposals against that state.
6. **Bounded recursion.** A proposal candidate gets at most three
   adjustments, each re-gated from scratch with full history. A premise
   failure kills the candidate; the falsification is banked in the findings
   ledger as the product.
7. **Evidence discipline.** Every finding names its source and its pin.
   Confidence is labelled. Undetermined stays undetermined.

## Run modes

| Mode | Name | Trigger | Status |
|---|---|---|---|
| 1 | Review | Owner-triggered, one document in | **Available now** |
| 2 | Ledger audit | Owner-triggered per audit, pinned ledgers in | Needs the pin pack from REVENANT (see first run) |
| 3 | Standing | Owner-scheduled cadence, ≤3 proposals per run | Needs Mode 2 + the live benchmark runner |

## The first run (2026-12-02) — the worked example

The module's first Mode 1 run audited the current state of ARTEX/REVENANT
against the 15 weak points (W1–W15) from its 2026-11-25 proof-of-concept
run. Headline results, unsoftened:

- **7 new findings** (2 Tier-1, 3 Tier-2, 1 Tier-3, plus the W-set carried
  at Tier-1).
- **None of W1–W15 is verified-closed.** The remediation order issued on
  2026-11-25 has no closure evidence on record — its closure table was
  never returned. All 15 stand open.
- **The Loop C layer is UNPINNED from the module's host** — the pushed
  state rests on reporting, not first-hand reads, so the run labelled
  itself accordingly.
- **The adoption path cannot land yet:** the live gate is unbuilt (blocked
  on a lab environment), so the improvement loop has never completed a
  full turn.

The run compiled **build order BO-2026-12-02** — 4 evidence-class items,
executable cold by any competent coding agent. Its top item asks for the
remediation order's closure table, 15 of 15 rows, every "closed" carrying
an evidence pointer. The module's first act was to catch that the
paperwork loop around ARTEX — orders out, closure never verified — is the
same failure mode it was built to hunt inside ARTEX.

Full run: [`redteam/runs/2026-12-02-first-run/`](redteam/runs/2026-12-02-first-run/)

## Files

| File | What it is |
|---|---|
| [`redteam/MODULE.md`](redteam/MODULE.md) | The operating spec: modes, hard rules, standing battery, verification loop |
| [`redteam/BUILD-ORDER-SCHEMA.md`](redteam/BUILD-ORDER-SCHEMA.md) | The build order as a formal artifact + the builder completion-report format |
| [`redteam/FINDINGS-LEDGER.md`](redteam/FINDINGS-LEDGER.md) | The findings ledger schema (probe types, operational classes, status lifecycle) |
| [`redteam/runs/2026-12-02-first-run/FINDINGS.md`](redteam/runs/2026-12-02-first-run/FINDINGS.md) | First run: findings |
| [`redteam/runs/2026-12-02-first-run/BUILD-ORDER-2026-12-02.md`](redteam/runs/2026-12-02-first-run/BUILD-ORDER-2026-12-02.md) | First run: the compiled build order |

## Lineage

ARTEX RED TEAM is the built form of a 2026-11-25 design spec for an
INTERROGATOR × META-ARCHITECT operational critic. The 2026-11-25
weak-points run (W1–W15) is its proof of concept; the remediation order
that run produced is the format ancestor of every build order this module
issues. It is one half of REVENANT's improvement loop: the Scout/Builder
side *acquires* new capability from the fork ecosystem — the Red Team side
finds out where the platform as it stands is actually weak, and proves the
fix landed.
