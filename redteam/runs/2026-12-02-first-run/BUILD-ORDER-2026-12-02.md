# BUILD ORDER — Red-team first run: closure evidence, pin pack, gate disambiguation

**ORDER ID:** BO-2026-12-02-redteam-first
**ISSUED BY:** ARTEX Red Team module (INTERROGATOR × META-ARCHITECT), run `2026-12-02-first-run`
**ISSUED:** 2026-12-02
**FOR:** Any competent coding agent. Expected first recipient: the Kali builder (the agent that executed the Loop C blend/remainder orders). This order is executable cold from this document alone.
**OWNER:** Darell (approval authority; the builder takes no direction from the issuing module beyond this document, and hands nothing back except the completion report in §5)
**TARGET SYSTEM:** The REVENANT tree (ARTEX + Loop C, on the builder's host; GitHub `Insider77Circle/REVENANT` main) and the overlay workspace (on the owner's workstation)
**PIN:** Baseline ARTEX commit `565f448` (v0.7.0). REVENANT main HEAD: **UNPINNED** (not readable from the issuing host — supplying it is item BO-2 of this order). Registry chain head: UNPINNED. Receipts chain head: UNPINNED. Snapshot times: evidence files as cited per item, read 2026-12-02.
**SOURCE FINDINGS:** `redteam/runs/2026-12-02-first-run/FINDINGS.md`; ledger IDs RT-2026-001 … RT-2026-007, W1–W15.
**SUPERSEDES / STACKS ON:** Stacks on `TO-KALI-BUILDER_2026-11-25_1806_weakpoint-remediation.md` (the remediation order). It does not replace or re-issue that order's items; item BO-1 below asks for that order's closure evidence.

> **Status note for the owner:** this order is a document for Darell's review. It is handed to a builder only on his word.

## Sequencing & standing constraints — read first

1. BO-1 and BO-2 are evidence-return items: they produce documents and file
   copies, **no code changes**. BO-3 is a one-file documentation edit in the
   overlay workspace. BO-4 is a read-only census with a written artifact.
   Nothing in this order modifies ARTEX/REVENANT code.
2. No push, no commits to REVENANT under this order. BO-3's edit lands in the
   overlay workspace only, as an uncommitted file change the owner reviews.
3. **No closure claim without an evidence pointer** (test name + output,
   file + line, log line, or commit SHA). A claim without a pointer is
   reported by the verification loop as *unverified*, not closed.
4. Stop-and-report: if any item's premise turns out false on the builder's
   host (e.g., a filled closure table already exists there), stop on that
   item, say so, and attach the pointer to what actually exists. A stop with
   evidence is a successful outcome.
5. **Immutable surfaces:** this order contains no build items against
   `guard/`, intercept logic, `egress/`, auth, scope/authorization checks,
   prompt-injection defenses, tool allowlists, or code-owned prompt tails.
   Items needing those surfaces, or an owner decision, are in §4
   (OWNER-ONLY) — the builder does not act on §4.

---

## Work items

### BO-1 — Return the remediation order's closure evidence
- **Motivating findings:** RT-2026-001, RT-2026-006 (W1–W15 all stand open for lack of it)
- **Evidence:** `agent-bridge/` on the issuing host contains only outbound orders (1708/1759/1806), no return traffic; remediation order §5 defines the closure table as its acceptance instrument.
- **Severity / consequence:** Tier 1 process gap. Fifteen weak points — including the Tier-1 compound W1 (opt-in destination control) + W4 (single-admin auth) + W2 (plaintext secrets stores) — have unknown true status. Until this returns, ARTEX's operational posture must be assumed unchanged since 2026-11-25.
- **Surfaces touched:** documents only — the completion report (§5 format) plus the filled closure table. No code, no config.
- **The change (precise behavioral spec):** For the remediation order `TO-KALI-BUILDER_2026-11-25_1806`, produce its §5 closure table with **all 15 rows** filled: per weak point (W1–W15) — Fix ID(s), Status (`closed` / `partial` / `accepted` / `not-started`), and an Evidence pointer per row (test name + command output, file + line in the tree, deployment-log line, or commit SHA). Rows for Bucket 1 items (H1–H7) that can only execute at lab deployment are marked `not-started — lab-gated` if no lab deployment has occurred; that is a truthful status, not a failure. If the remediation order has not been started on the builder's host, the table says so in one line per bucket — do not reconstruct or approximate work that did not happen.
- **Acceptance test:** Closure table present with **15/15 rows** carrying a status; **every row marked `closed` carries an evidence pointer** (rows without pointers are counted and named: target 0). The issuing module's verification loop spot-checks at least 3 pointers against the pin pack from BO-2.
- **Rollback:** None needed (documents only). A corrected table supersedes by a new dated report; the original is not edited.
- **Dependencies:** none. (Verification spot-checks depend on BO-2.)
- **Builder report-back:** the filled table, in the §5 completion report.

### BO-2 — Supply the Loop C pin pack
- **Motivating findings:** RT-2026-002 (the Loop C layer cannot be pinned from the owner's workstation)
- **Evidence:** Issuing-host tree listing 2026-12-02: `artex-macr/` holds the upstream baseline clone only — no `loopc/` tree, no `registry.jsonl` / `receipts.jsonl` / `units.jsonl`.
- **Severity / consequence:** Tier 1 evidence gap. The red-team module's pin discipline (commit + both chain heads) cannot be satisfied for the system it critiques, so every Mode 2 audit from the owner's host is advisory until this lands.
- **Surfaces touched:** file copies + one verification output document, delivered to `redteam/evidence-pins/2026-12-02/` on the owner's workstation (via the owner / agent bridge — the builder does not write to the owner's host directly).
- **The change (precise behavioral spec):** From the REVENANT tree at its current main HEAD, produce a pin pack containing: (a) the HEAD commit SHA and the `git log --oneline` of the Loop C push commits; (b) copies of the Loop C data-dir ledgers — `registry.jsonl`, `receipts.jsonl`, `units.jsonl` (or a statement, per file, that it does not exist in the deployment's data dir, with the data dir path named); (c) the chain-verification output for both chains, produced by the gate's own verify path (Workstream A2 startup verification log line, or `/api/loopc/status` + `/verify` output captured owner-supervised), copied verbatim; (d) a one-line snapshot timestamp per file. Do not edit, truncate, or reformat the ledger copies — they are evidence.
- **Acceptance test:** Pin pack contains **4/4 components** (a–d); both chain heads in (c) are stated hashes, or the verification failure is reported verbatim as the pack's headline (fail-closed: a broken chain is a finding, not a problem to tidy). Ledger copies byte-counted: **3/3 files present or explicitly declared absent**.
- **Rollback:** Delete the pin-pack directory; the source tree is untouched.
- **Dependencies:** none.
- **Builder report-back:** per §5, with the HEAD SHA and both chain heads quoted.

### BO-3 — Mark the Python governor gate as superseded (documentation)
- **Motivating findings:** RT-2026-004
- **Evidence:** `macr/governor/GATE.md` (full read, 2026-12-02) presents `gate.py` as "the JEV governor for the MACR overlay" with no supersession note; the canonical gate since the 2026-12-01 Loop C push is the Go `loopc/` gate; `macr/governor/decisions.jsonl` is empty.
- **Severity / consequence:** Tier 3. An operator following the on-disk docs operates the wrong gate — a design-reference implementation with an empty receipt book — while believing they are running the adoption gate of record.
- **Surfaces touched:** `artex-macr/macr/governor/GATE.md` only (overlay documentation — editable set).
- **The change (exact diff):** Insert the following block immediately after the title line `# The Adoption Gate — REVENANT Phase 2` and before the paragraph beginning "`macr/governor/gate.py` is the JEV governor":

```markdown
> **SUPERSEDED — DESIGN REFERENCE ONLY (2026-12-02).** The canonical
> adoption gate is the Go Loop C gate in the REVENANT tree (`loopc/`),
> landed on REVENANT main 2026-12-01. This Python gate was the Phase 2
> overlay implementation; it has recorded zero decisions
> (`decisions.jsonl` is empty) and must not be operated as the gate of
> record. Kept for design reference. (Red-team finding RT-2026-004.)
```

  No other line of the file changes.
- **Acceptance test:** The block is present verbatim in **1/1 file**, positioned as specified; the rest of the file is byte-identical to its prior state (diff shows additions only, 8 lines).
- **Rollback:** Remove the inserted block.
- **Dependencies:** none.
- **Builder report-back:** per §5, with the diff or the file + line range of the inserted block.

### BO-4 — Registry status census (96 techniques)
- **Motivating findings:** RT-2026-005 (confidence is medium precisely because the first run spot-checked instead of counting)
- **Evidence:** `macr/registry/techniques.jsonl` lines 1–3 spot-checked 2026-12-02: all `status: candidate`, `module: null`, `benchmark: null`. File holds 96 records (Phase 1 registry).
- **Surfaces touched:** read-only count over `macr/registry/techniques.jsonl`; one output artifact: `redteam/runs/2026-12-02-first-run/registry-census.md`.
- **The change (precise behavioral spec):** Count **all** records in `techniques.jsonl` and write the census artifact stating: total records read; count per `status` value; count of records with non-null `module`; count with non-null `benchmark`; the method used (script name/command or manual procedure) so the count is reproducible. Do not modify the registry.
- **Acceptance test:** Per-status counts **sum to the total records read**, and the total equals the file's line count (expected 96/96; any discrepancy is reported, not reconciled silently).
- **Rollback:** Delete the census artifact.
- **Dependencies:** none.
- **Builder report-back:** per §5, quoting the census totals.

---

## §4 — OWNER-ONLY FINDINGS (not build items — the builder does not act on these)

| Finding | What only the owner can decide/do |
|---|---|
| RT-2026-003 + RT-2026-007 | **Stand up the lab** (PostgreSQL + LLM key) that unblocks D-live, Bucket 1 deployment checks (H1–H7), and the remediation's final acceptance re-run. This is the critical path for Mode 3 and for every `lab-gated` closure in BO-1's table. |
| W1–W15 Bucket 2/3 fixes | The remediation order's patches touch `guard/`/intercept/`egress/`/auth-class surfaces. They were owner-commissioned directly in order 1806 and remain the owner's separate act; this module tracks their closure (BO-1) and never originates edit orders against those surfaces. |
| Mode 3 cadence + proposal budget | Owner settings (spec defaults: scheduled Mode 2, ≤3 proposals/run). Decide only after D-live exists. |
| Module host | Whether future Mode 2 audits run on the owner's workstation (needs the BO-2 pin pack each time) or on the Kali box beside the builder (ledgers local). |

## §5 — Builder completion report (return this)

```markdown
# COMPLETION REPORT — BO-2026-12-02-redteam-first
**Builder:** <agent/program + host>  **Date:** <date>
**Tree state:** REVENANT HEAD <sha> · working tree <clean|dirty + why>

| Item | Status (done / partial / blocked) | Evidence pointer | Notes |
|---|---|---|---|
| BO-1 | | <closure table location> | |
| BO-2 | | <pin pack contents + both chain heads> | |
| BO-3 | | <file + line range of inserted block> | |
| BO-4 | | <census totals> | |
```

Rules: no closure claim without an evidence pointer; `partial`/`blocked`
require the reason and what would unblock; every stop under a standing
constraint is listed explicitly; deviations from this order are named, never
silent.

## §6 — Completeness checklist (builder self-check, cold)

- [ ] I can open every evidence pointer in BO-1 … BO-4.
- [ ] Every item's surfaces are documents, file copies, or the one named
      overlay doc file — nothing here asks me to modify ARTEX/REVENANT code.
- [ ] Every acceptance test has a denominator I can run or observe
      (15/15 rows, 4/4 pack components, 3/3 ledgers, 1/1 file, 96/96 census).
- [ ] Every item has a rollback step.
- [ ] Dependencies: items are independent; verification spot-checks of BO-1
      use BO-2's pack.
- [ ] I know §4 is not mine to build, and §5 is the report I return.
