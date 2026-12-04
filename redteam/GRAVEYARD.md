# THE GRAVEYARD — claims the critic killed

REVENANT ships with a module most projects don't build: a red team whose
target is REVENANT itself. The ARTEX RED TEAM module sits outside the
system, holds no credentials, works read-only from pinned evidence — and
its first job was to interrogate the claims the project was making about
itself.

These are the claims that didn't survive. Run: `2026-12-02-first-run`
(full findings: [`redteam/runs/2026-12-02-first-run/FINDINGS.md`](redteam/runs/2026-12-02-first-run/FINDINGS.md)).

---

### CLAIM: "The November 25 remediation fixed the fifteen weak points."
**KILLED — RT-2026-001 / RT-2026-006.**
The remediation order made a closure table its acceptance instrument:
15 weak points, each to be marked closed with an evidence pointer. The
table was never returned. No builder completion report exists.
**Status of W1–W15: build-ordered, none verified-closed.** Belief is not
closure — and a scope check confirmed the later Loop C push touches none
of the fifteen, so the push landing changed no W-status either.

### CLAIM: "The governor has gated adoptions."
**KILLED — RT-2026-004.**
The governor's decisions capsule — its receipt book — is empty. Zero
receipts. The gate has never gated anything. (The documents also pointed
operators at the retired Python gate; the canonical gate is the Go Loop C
gate. Docs fixed by build order, not by assertion.)

### CLAIM: "The learning loop works."
**KILLED — RT-2026-005 / RT-2026-003.**
Registry: 96 techniques. Status of every one: `candidate`. Staging:
empty. Adoptions: zero. The benchmark runner's live executor is unbuilt
— blocked on a lab (PostgreSQL + LLM key), an owner decision, recorded
as OWNER-ONLY. The honest sentence: **REVENANT's learning loop is a built
engine that has never fired.**

### CLAIM: "The critic can pin its runs."
**KILLED — RT-2026-002.**
The pin discipline requires repo commit + registry chain head + receipts
chain head. The Loop C layer is not on the auditing host — every statement
about its pushed state rests on reporting, not on evidence the module
read. Findings about it are advisory until a pin pack exists (BO-2).

---

## Why publish the kills?

Because the paperwork of improvement — orders issued, pushes landed,
tests reported — is not improvement. A red team that only audits other
people's systems is marketing. This one audits its own, publishes the
verdicts, and lets the falsifications stand in the ledger where the wins
would go.

*Ledger discipline: findings are append-only; `verified-closed` requires
a verification line citing closing evidence — never a builder's assertion
alone. Build order BO-2026-12-02 carries the fixes; nothing on this page
moves until the evidence does.*
