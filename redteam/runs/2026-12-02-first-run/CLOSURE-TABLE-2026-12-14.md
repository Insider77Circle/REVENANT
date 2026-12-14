# CLOSURE TABLE — TO-KALI-BUILDER_2026-11-25_1806 (§5), returned under BO-1

Build Order BO-2026-12-02-redteam-first, item BO-1 · returned 2026-12-14.

**Result: 15 of 15 rows carry a status. 0 rows are marked `closed`.
Rows marked closed without an evidence pointer: 0.**

Every row below was checked first-hand on 2026-12-14 against the
REVENANT tree at main HEAD `8ab52574d41ad386ca30bf18a1a81ebdd3d652a8`
(GitHub API reads and raw source reads) and against the overlay
workspace `~/workspace/artex-macr/`. The Kali builder host's own state
cannot be read from here and is UNDETERMINED for that host: if work
exists only there, it is not evidenced, and unevidenced is not closed.
The standing background fact for all rows: `~/workspace/agent-bridge/`
(listed 2026-12-14) still holds only the outbound orders 1708 / 1759 /
1806 — no builder completion report and no filled closure table was
ever returned through the bridge.

Statuses use the remediation order's own vocabulary (`closed` /
`partial` / `accepted` / `not-started`). Bucket 1 rows whose
verification can only execute at lab deployment are marked
`not-started — lab-gated`, per the build order: a truthful status, not
a failure. No lab deployment has occurred (the live executor is
unbuilt, blocked on the lab — RT-2026-003, owner-only).

| W | Fix | Status | Evidence pointer | Basis |
|---|---|---|---|---|
| W1 | H1, P7 | not-started — lab-gated (H1) | REVENANT @ `8ab52574` — `guard/guard.go`, `gateScope` (raw read 2026-12-14): "With the gate off (the default) no call reaches the gate"; enablement is a per-session opt-in flag. `loopc/` tree listing (API, 2026-12-14): no `DEPLOYMENT-HARDENING.md`. | H1's checklist artifact does not exist and its verification executes at lab deployment; P7's default-on mechanism is absent from the gate code as read — the gate still defaults off. |
| W2 | E1 | not-started | REVENANT @ `8ab52574` — `traffic/traffic.go` line 6, package doc (raw read 2026-12-14): "Full capture, plaintext (no redaction), target HTTP only." Repo root + `loopc/` inventories (API, 2026-12-14): no redaction-at-persistence design document. | The premise stands verbatim in the current tree. E1 is a design-first item; no design was produced, and Bucket 3 code is barred until the owner approves one. |
| W3 | H3 | not-started — lab-gated | REVENANT root tree (API, 2026-12-14): `hardening/` exists upstream; MODULE.md §10: no deployment exists. | H3 is the act of applying the pack at deployment, restarting, and verifying against a running system. No deployment, no application. |
| W4 | H7, P1 | not-started (H7 lab-gated) | REVENANT @ `8ab52574` — `server/auth.go` (raw read 2026-12-14): `jwtTTL = 7 * 24 * time.Hour` (line 54); `extractToken` still accepts the `?token=` query parameter (lines 524–544); full-file search: no TOTP, no second factor. | W4's premise (7-day JWT) stands verbatim; P1's TOTP MFA and `?token=` log redaction are absent — auth is still a single password + JWT. |
| W5 | H4 | not-started — lab-gated | `loopc/` + `intercept/` inventories (API, 2026-12-14): the closed judge exists upstream (`intercept/closed_judge.go`); no deployment configuration record exists. | H4 is a deployment configuration item (closed-mode only at lab stand-up). No deployment to configure. |
| W6 | P2 | not-started | REVENANT @ `8ab52574` — `intercept/intercept.go` timeout path (raw read, lines ~1763–1843): on timer expiry the ask resolves by the rule's own `dec.TimeoutAction` (`allowed := dec.TimeoutAction == "allow"`, line ~1806). `intercept/risk.go` (full read): scoring thresholds are hardcoded (30 / 70); no env-configurable deny threshold; `ScoreRisk` is not consulted on the timeout path. | P2's mechanism — deny-on-timeout at or above an env-set risk threshold (default 60) — is absent. The timeout still follows the rule's configured action. |
| W7 | H2 | not-started — lab-gated | MODULE.md §10 + tree inventories (2026-12-14): no deployment, no deployment log. | Budget values are set and recorded at lab deployment (deployment-log item in the hardening checklist, which does not exist — see W11). |
| W8 | P6 | not-started | REVENANT @ `8ab52574` — `traffic/traffic.go` full-file search (5,268 lines, 2026-12-14): no `FAIL_CLOSED`; no `ARTEX_TRAFFIC_*` environment read anywhere in the file that owns MITM failure handling. | P6's env-gated fail-closed behaviour is absent from the traffic package. |
| W9 | P3 | not-started | REVENANT @ `8ab52574` — `traffic/external.go` (full read): `RecordExternal` doc comment states ingested entries are stored "so ingested entries are indistinguishable from proxy-captured ones"; `ExternalExchange` has no provenance field. `traffic/traffic.go` exchanges schema (lines 81–105): no provenance column. | W9's premise stands in the current tree's own words. No provenance tagging, no evidence-binding refusal for extension-sourced captures. |
| W10 | P8 | not-started | Repo root + `loopc/` recursive inventories (API, 2026-12-14): no skills-tree hash manifest and no drift-log artifact; agent-bridge listing: no completion report. | No implementing artifact exists in the tree as inventoried. Scope note: the skills loader's code path was not read end-to-end in this pass; the status rests on the inventories and the absent return traffic. |
| W11 | E2 | not-started | `loopc/` tree listing (API, 2026-12-14): no `DEPLOYMENT-HARDENING.md` — the document E2's record lives in. | E2's only deliverable is the pinned Norma SDK version + bump rule recorded in that document. The row is **not** `accepted`: an accepted-risk record requires the owner's recorded word in that document, and none exists. |
| W12 | H5 | not-started — lab-gated | MODULE.md §10 + tree inventories (2026-12-14): no deployment. | Notification scoping is verified at deployment with a test finding. No deployment, no verification. |
| W13 | P4 | not-started | Repo root + `loopc/` recursive inventories (API, 2026-12-14): no implementing artifact; agent-bridge listing: no completion report. | Scope note: the retest code path was not read end-to-end in this pass; the status rests on the inventories and the absent return traffic. |
| W14 | P5 | not-started | REVENANT @ `8ab52574` — `guard/guard.go` (full read 2026-12-14): the audit ring is `audit []AuditEntry`, an in-memory slice on the Guard struct; the file's imports contain no file I/O (no `os`); `guard/` holds only `guard.go` and its tests. | P5's append-only file mirror under the data dir is absent — the ring is still memory-only and dies with the process, which is W14's premise. |
| W15 | H6 | not-started — lab-gated | MODULE.md §10 + tree inventories (2026-12-14): no deployment, no deployment log. | `ARTEX_RSI_LESSONS` off/shadow is a deployment-log item in the (nonexistent) hardening checklist. |

## Acceptance cross-check (BO-1)

- 15/15 rows carry a status: **yes**.
- Every row marked `closed` carries an evidence pointer: **vacuously
  satisfied — 0 rows are marked closed.** Rows marked closed without a
  pointer: **0** (target 0).
- Spot-check of ≥3 evidence pointers against the BO-2 pin pack: **could
  not run as specified** — the BO-2 pin pack is UNPINNED (ledgers
  absent; see `redteam/evidence-pins/2026-12-14/`), so it carries no
  chain heads to check pointers against. Substitution, named rather
  than silent: every pointer above was verified first-hand against the
  REVENANT tree at HEAD `8ab52574…` at the time of writing, which is
  the state the pointers cite.
- One further check was run and **discarded**: GitHub code search
  returned zero hits for strings proven present by the first-hand reads
  above (`TargetApprovalPending`, `ScoreRisk`, `audit` in `guard/`) —
  the code-search index for this repo is unreliable, and none of its
  results are cited anywhere in this table. Every negative above rests
  on a first-hand file read or a full tree inventory.

## What this table does not do

It closes nothing. Under the module's verification loop (MODULE.md §7),
a W-item moves to `verified-closed` only when a module re-audit cites
closing evidence in the findings ledger; a builder's table is an input
to that loop, never the verification. All fifteen W-items remain
`build-ordered` in `findings.jsonl`, and findings RT-2026-001 and
RT-2026-006 — which this table substantiates — remain open.
