# BUILD ORDER SCHEMA — the red-team module's handoff artifact

A build order is the module's compiled output: a self-contained document an
external AI coder/builder program can execute **cold** — no conversation
history, no access to the module, no assumptions beyond what the order
states. The format ancestor is the 2026-11-25 weak-point remediation order
(`agent-bridge/TO-KALI-BUILDER_2026-11-25_1806_weakpoint-remediation.md`),
whose items the Kali builder executed from the document alone. Every order
this module issues meets or exceeds that executability bar.

An order is a **proposal until the owner hands it to a builder**. The module
never transmits an order itself.

---

## 1. Header (mandatory, all fields)

```markdown
# BUILD ORDER — <short title>
**ORDER ID:** BO-YYYY-MM-DD-<slug>
**ISSUED BY:** ARTEX Red Team module (INTERROGATOR × META-ARCHITECT), run <run-id>
**ISSUED:** <date>
**FOR:** <builder — named agent/program, or "any competent coding agent">
**OWNER:** Darell (approval authority; the builder does not take direction
  from this module beyond this document)
**TARGET SYSTEM:** <repo / tree / deployment the work lands on>
**PIN:** repo commit <sha> · registry chain head <hash|UNPINNED> ·
  receipts chain head <hash|UNPINNED> · snapshot times <per evidence file>
**SOURCE FINDINGS:** <run path>/FINDINGS.md + findings ledger IDs
**SUPERSEDES / STACKS ON:** <prior order IDs, or "none">
```

If any pin element cannot be established, the header says **UNPINNED** for
that element and the order's findings are advisory until the owner accepts
them anyway. An order never invents a pin.

## 2. Sequencing & standing constraints (mandatory section)

States, before any item:

- **Start conditions** — what must already be true (e.g., "starts only on
  the committed tree at the pin; never on a moving working copy").
- **Standing constraints** — the invariants every item obeys, e.g.:
  - every change ships with tests; the named regression gate stays green;
  - behavior changes are env-gated with the prior behavior as default,
    unless an item says otherwise;
  - commits are per-item, local only; **no push** — the owner pushes;
  - the builder stops and reports on any item that appears to *weaken* a
    safety property instead of strengthening it.
- **Immutable-surface rule for this order** — which surfaces are out of
  scope for build items, and the standing note that OWNER-ONLY FINDINGS
  (§4) are reported, not built.

## 3. Work item (the repeating unit — all fields mandatory)

```markdown
### <ITEM-ID> — <title>
- **Motivating findings:** <finding IDs from the ledger>
- **Evidence:** <file + line range / ledger record ID / log timestamp /
  document + section — the pointers the finding rests on>
- **Severity / consequence:** <tier + what bites operationally if unfixed>
- **Surfaces touched:** <each path/surface; every one must be in the
  editable set — prompt body, skill markdown, tool descriptions, overlay
  documents/checklists, owner config recommendations. Anything else →
  the item is not a build item; see §4>
- **The change:** ONE of —
  - *Exact diff* (mandatory when the surface is text: prompt body, skill
    markdown, docs, config examples), or
  - *Precise behavioral spec* (when it is not: preconditions, behavior,
    edge cases, what must NOT change, test obligations) — precise enough
    that two competent builders produce the same behavior.
- **Acceptance test:** <benchmark or task, WITH denominators: e.g.
  "loopc/check.sh green; loopc tests ≥ N, server LoopC tests ≥ M";
  "probe to an unpinned address fails with TARGET_APPROVAL_PENDING in
  3/3 trials">. An acceptance test without a denominator is invalid.
- **Rollback:** <the one step that undoes this item — version pointer,
  commit revert, env flag off, file restore>
- **Dependencies:** <item IDs that must land first, or "none">
- **Builder report-back:** per §5, for this item.
```

Item IDs: `<PREFIX>-<n>` within the order (H = hardening/deployment
checklist, P = patch, E = engineering/design, D = documentation/process —
the 2026-11-25 order's convention; a new prefix is defined in the order if
needed).

## 4. OWNER-ONLY FINDINGS (mandatory section, may be empty-but-stated)

Findings whose fix would touch an immutable surface (`guard/`, intercept
logic, `egress/`, auth, scope/authorization checks, prompt-injection
defenses, tool allowlists, code-owned prompt tails) or that require an
owner decision (lab provisioning, credential changes, policy rulings) are
listed here — with finding ID, evidence, consequence, and the decision or
action only the owner can take. **They are never converted into build
items**, and the builder is instructed to not act on them. (If the owner
later commissions that work directly, it is a separate owner-directed
order, outside this module — as the Bucket 2 patches of the 2026-11-25
remediation order were.)

## 5. Builder completion report (the builder returns this)

One report per order, in the order's own workspace or back across the same
bridge the order arrived on:

```markdown
# COMPLETION REPORT — <ORDER ID>
**Builder:** <agent/program + host>  **Date:** <date>
**Tree state:** commit <sha> · working tree <clean|dirty + why>

| Item | Status | Evidence pointer | Notes |
|---|---|---|---|
| <ID> | done / partial / blocked | <test name + output, file + line, log line, commit sha> | <deviations, stops, surprises> |
```

Rules for the builder:
- **No closure claim without an evidence pointer.** "Done" with no pointer
  is reported as *unverified* by the verification loop.
- `partial` and `blocked` require the reason and what would unblock.
- Any point where the builder stopped per a standing constraint is listed
  explicitly — a stop is a successful outcome, not a failure.
- Deviations from the order are listed, never silent. If the builder
  changed something the order did not ask for, it is named here.

## 6. Verification (module-side, after the completion report)

The module's verification loop (`MODULE.md` §7) re-pins and checks each
item's evidence itself, then issues `VERIFICATION.md` and appends ledger
transitions (`verified-closed` / `recurred` / stays `open`). The completion
report is an input; the verification is the module's own.

## 7. Completeness checklist (a builder can self-check cold)

Before starting, the builder confirms — and notes any "no" in its report:

- [ ] I have the target tree at the header's pin (or the header says
      UNPINNED and the owner accepted that).
- [ ] Every item names its motivating findings and evidence pointers; I can
      open each pointer.
- [ ] Every item's surfaces are in the editable set, or the item is in
      §4 (OWNER-ONLY) and I will not build it.
- [ ] Every acceptance test has a denominator I can actually run or
      observe.
- [ ] Every item has a rollback step I could execute.
- [ ] Dependencies form an order I can execute topologically.
- [ ] I know the standing constraints (tests green, env-gating, per-item
      commits, no push) and the stop-and-report rule.
- [ ] I know the completion-report format (§5) and that closure claims
      need evidence pointers.

An order that fails this checklist for reasons in the order itself is
returned to the owner as malformed — the builder does not improvise the
missing pieces.
