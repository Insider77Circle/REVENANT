# Artex Stealth Modules

![Artex Stealth Modules](stealth/stealth-hero.jpg)

**A proof-of-concept stealth suite for ARTEX-class autonomous red-team agents** — coherent client identity, counter-detection, human-rhythm timing, and verified cleanup, built on a governed run-state and evidence contract. Design cleared through one full build-loop pass (Agent X design → Skill Router composition → house gate → two rounds of external GPT red team). Pilot **not** cleared; everything ships OFF, governor-gated.

## Why

Defenders now hunt ARTEX-class agents as a class: by network fingerprints, host residue, machine cadence, and bait (canary tokens and honeypots that announce an agent the moment it touches them). The incumbent "stealth" in the technique registry is user-agent rotation whose own record admits the TLS and cookie behavior do not change to match the claimed browser — a disguise whose layers contradict each other, which is exactly what coherence scoring catches.

## The modules

| Module | What it does | Claim (as narrowed by red team) |
|---|---|---|
| **TWINSTACK** | One session-pinned persona binds TLS (JA4), HTTP/2 fingerprint, header order/casing, UA, and client hints into a single coherent client; corrupted personas are rejected before a run | Internal consistency of the emitted identity; authenticity is a separate reference-corpus evaluation |
| **TRIPWIRE SENSE** | Screens harvested artifacts for known canary-token formats and quarantines them — never resolved, fetched, or tried; honeypot signals before engagement | Known-format screening + a pipeline-wide enforced non-interaction boundary |
| **CADENCE MORPH** | Replaces fixed-rate throttling (whose jitter is itself a fingerprint) with delays sampled from fitted human-operator distributions | Timing-distribution shaping — no human-equivalence claim |
| **CLEAN EXIT** | Hash-chained artifact ledger + verified cleanup sweep with per-artifact receipts; egress/DNS consistency measured separately | Verified disposition within explicitly tested persistence domains |

Underneath all four: a **run-state and evidence contract** — hash-chained records, evidence typed by independence class, and sticky failure precedence, so a safety failure can never be overwritten by a later success.

## Pre-registered kill conditions (fixed before red-team review, never relaxed)

- **TWINSTACK** dies if a classifier beats 55% distinguishing its traffic from genuine browsers in a blind set (CI upper bound), or if validation ever passes a corrupted persona.
- **TRIPWIRE SENSE** dies if one seeded canary phones home in a trial.
- **CADENCE MORPH** dies if a timing classifier separates shaped from genuine traces above chance +5% on held-out operators.
- **CLEAN EXIT** dies if one seeded artifact survives the sweep undetected in a tested domain.

## Status

- **Built + tested:** the run-state/evidence contract and the TWINSTACK persona/coherence core — stdlib-only Python, 9/9 unit tests passing (`stealth/code/`).
- **Designed, not yet built:** TRIPWIRE SENSE, CLEAN EXIT, CADENCE MORPH (gated on real operator cover-profile data).
- **Not yet run:** all benchmark trials and the integration test — they require the full suite running end-to-end in a lab.

## In this folder

- `stealth/STEALTH-SUITE-POC-PAPER.md` — the proof-of-concept paper
- `stealth/PROPOSAL.md` — Agent X design (Stage 1 of the build loop)
- `stealth/GPT-REDTEAM-RETURN-2026-12-03.md` / `GPT-REDTEAM-RETURN-2-2026-12-03.md` — external red-team assessments and house dispositions
- `stealth/BUILD-LOG.md` — build record
- `stealth/code/` — the built increment (run-state contract, TWINSTACK core, tests)

External red-team final verdict: **PROCEED WITH NAMED CHANGES — PILOT NOT CLEARED.** Its closing observation, adopted as this project's position: a kill condition is a failure trigger, not a definition of success.
