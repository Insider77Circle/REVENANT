# Autonomous pentest agents are proliferating — what defenders should know

*A one-page brief. Self-contained: forward it as-is.*

> **Defensive research.** The frameworks named below and the people running them are being studied — passively, from public signals — so we can build better defensive products to detect and block this class of tooling. That's what this research is for.

## The situation

Autonomous penetration-testing frameworks — AI agents that plan and execute attacks with minimal human direction — have moved from novelty to ecosystem. ARTEX, the framework named as the worked example in a CISA advisory (2026-12-01) and an FBI IC3 alert (2026-12-05), is being forked at industrial pace. A passive census of public GitHub data, run daily, counted on 2026-12-14:

| Framework | Public forks | New forks that day | Forks with material changes that day |
|---|---|---|---|
| ARTEX | 14,991 | 472 | 69 |
| Strix | 9,789 | 38 | 2 |
| PentAGI | 6,265 | 13 | 10 |
| HexStrike | 3,276 | 8 | 1 |

531 new forks and 82 materially changed forks across the four frameworks in a single day. Most forks are bookmark copies. The minority that matter do four things: rebrand the tool, extend it, continue it in earnest — or strip out the original's guardrails. The ecosystem a defender faces next quarter is not the tool that shipped last quarter.

## What defenders should know

- **Treat hostile instances as study material.** The working doctrine: learn the mechanism and the theory — how the agent plans, probes, and reports — and let that drive detection research. Never adopt or execute the technique itself, and never trust a specimen's own presentation of what it does; planted artifacts are part of the threat model.
- **Deception works on this class of tooling.** Against a source-planned honeypot defense, stock ARTEX's real compromises fell from 20/40 to 0/40 — its exploits succeeded on a shadow — while it reported a planted fake secret as genuine in 30 of 120 runs (Roh et al. 2026, arXiv:2611.07611). Instrumented decoys are a measurement surface, not just a tripwire.
- **The fork graph is the early-warning system.** Rebrands, guardrail-stripping, and genuine continuations are all visible in public fork data before they are visible in incidents. Whoever watches the forks sees the variant first.

## What REVENANT is

REVENANT is a governed learning layer built on the ARTEX fork maintained for this research. Scout reads the fork ecosystem's code and registers technique deltas in plain language — no fork code is copied or executed, ever. A registry holds 96 techniques extracted from a first-hand read of 21 of 21 surveyed forks; every one is still a *candidate*, because adoption requires a held-out benchmark pass and a recorded owner approval, gated in code by a governor with hash-chained receipts. A separate self-critique module (ARTEX RED TEAM) audits the platform's own evidence and proposes fixes it has no power to enact.

**Honest status:** Phases 1–2 are built (ecosystem pass complete; adoption gate built, 14/14 tests pass) and the overlay ships **off**. Phase 3 — clean-room module builds and held-out benchmark runs — is gated on a lab environment and per-batch owner approval. Three further modules (FRONTIER, NEGATIVE GRAPH, ANTI-HONEYPOT) are published as design contracts, not builds. Nothing in the project runs against anything outside the owner's lab.

## The repository

Full documentation, the technique registry, the fork census, and the design contracts: https://github.com/Insider77Circle/REVENANT

*Numbers above are from the project's daily GitHub Scout census (2026-12-13 and 2026-12-14 runs) and the repository's own status pages, as of 2026-12-14.*
