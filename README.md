# REVENANT

**REVENANT is a governed learning layer for ARTEX, the autonomous penetration-testing framework, built for defensive security research: it studies the ARTEX fork ecosystem — including forks that stripped the original's guardrails — and adopts only the techniques that held-out benchmarks prove, under a mechanical governor and recorded owner approval, so defenders can build detection, governance, and countermeasures against this class of tooling.**

*It reads the dead forks. It rebuilds what they knew.*

> ## ⚠️ DISCLAIMER — DEFENSIVE RESEARCH ONLY
> **Everything in this repository is for defensive research purposes only.** REVENANT studies offensive AI tooling and the ARTEX fork ecosystem in order to build detection, governance, and countermeasures. Nothing here is intended for unauthorized use against any system the operator does not own or have explicit permission to test. The overlay ships disabled; execution happens only in the owner's lab, per batch, on the owner's word.
> **A note to anyone running these frameworks:** you are being studied — passively, from public signals — so we can build better defensive products to detect and block this class of tooling. That's what this research is for.

**Related research:** [*Talking Traps*](https://github.com/Insider77Circle/decoy-mirror) — a companion paper on the other side of this ecosystem: what happens when autonomous offensive agents meet deception environments, and how that contact can be turned into a defensive sensor.

**Companion tool:** *WINDTUNNEL* — a mock console and scenario player for rehearsing ideas against this ecosystem's observable surface before any code is written: https://github.com/Insider77Circle/windtunnel

---

## What it does

- **Learns from the fork ecosystem, clean-room.** A Scout reads the ARTEX forks — the code, not the READMEs — and records what they do in plain language, as technique deltas against the pinned baseline. No fork code is copied or executed. Ever.
- **Keeps a durable technique registry.** The registry currently holds 96 techniques, each behavioral, sourced, dated, and confidence-labeled — and all 96 are still candidates, because nothing is adopted without proof.
- **Gates every adoption.** A technique enters the active tool only after a held-out benchmark proves it and a recorded owner approval is given, enforced in code by the JEV governor, with a hash-chained receipt for every adoption.
- **Ships off.** The overlay is disabled by default. Phases 1–2 are built; Phase 3 is gated on the owner's lab and per-batch go-ahead. Nothing in this repository runs against anything.
- **Carries governed policy modules as design candidates.** FRONTIER (frontier scoring of the asset graph), NEGATIVE GRAPH (expiring constraints distilled from failed intents), and ANTI-HONEYPOT (deception-environment recognition) are design-status candidates that run through the same adoption gate as every technique.
- **Produces adversary variants for detection testing.** The variants REVENANT produces exist to be faced by defensive systems in a lab, so detection coverage is measured against a current adversary, not a museum piece.

## Where REVENANT sits

REVENANT is not another autonomous pentesting framework. It is a defensive
research layer that studies them — ARTEX first — so defenders can build
detection, governance, and countermeasures against this class of tooling.

| | ARTEX | PentAGI | Strix | Decepticon | REVENANT |
|---|---|---|---|---|---|
| What it is | Autonomous penetration-testing framework | Multi-agent pentesting system | AI pentesting agent | Autonomous red-team framework (16 specialist agents) | Governed learning layer over the ARTEX fork ecosystem |
| Posture | Offensive | Offensive | Offensive | Offensive | Defensive research only |
| Execution | Runs against targets | Runs in a Docker sandbox | Runs against targets | Runs in a Kali sandbox under an operator-confirmed plan / RoE | Nothing executes; overlay ships disabled, lab-only per batch on the owner's word |
| Human gate | Operator-configured | Operator-configured | Operator-configured | Operator-confirmed `plan/roe.json` | Mechanical governor (JEV) + recorded owner approval + hash-chained receipt per adoption |
| What it produces | Findings / exploitation results | Findings / reports | Findings / reports | Findings / reports | A technique registry (96 candidates, 0 adopted without proof) and adversary variants for detection testing |

Framework rows describe the public projects as their own docs present them;
REVENANT's row is this repo. Corrections welcome via issue.

**Companion consoles (simulations, nothing executes):**
[WINDTUNNEL](https://github.com/Insider77Circle/windtunnel) — mock ARTEX console ·
[TWINDECK](https://github.com/Insider77Circle/twindeck) — mock operator console, inspired by Decepticon; independent project, not affiliated with or endorsed by Bitter Security

## Quickstart — how to read this repo

REVENANT is a research and governance overlay, not a standalone tool: there is no install or run command for REVENANT itself. For ARTEX itself — install, configuration, usage — see the upstream repository and the documentation in [`docs/`](docs/) (see **Upstream**, below). To read this repo:

1. **Status — honest, by phase** (below) — what is built, what is design, and what is gated.
2. **How it works** (below) — the Scout → Registry → Builder → JEV Governor pipeline.
3. **[`RSI.md`](RSI.md)** — the upstream contract REVENANT implements: the harness-level self-improvement loop, **Loop C**, which ARTEX defines by contract but has not built.
4. **[`loopc/frontier/`](loopc/frontier/README.md)**, **[`loopc/negative-graph/`](loopc/negative-graph/README.md)**, **[`loopc/anti-honeypot/`](loopc/anti-honeypot/README.md)** — the three design-status policy modules.
5. **[`docs/`](docs/)** — documentation.

Execution happens only in the owner's lab, per batch, on the owner's word.

## How it compares

**REVENANT vs. raw ARTEX.** Stock ARTEX is static — run 100 is no smarter than run 1 — it dispatches by planner intuition rather than measured value, and it is amnesiac: failures are recorded but never generalized, so ruled-out space gets retested forever. REVENANT is the MACR (MUSE Adaptive Cognitive Runtime) overlay that implements Loop C under ARTEX's own RSI contract, and adds the one thing the contract never contemplated: learning from *outside* its own tasks, from the whole fork ecosystem — so capability compounds across runs while the adoption rules stay fixed.

**REVENANT vs. ungoverned ecosystem learning.** The obvious way to make a security tool learn from its ecosystem is also the dangerous way: copy the forks' code. That is how a tool absorbs stripped guardrails, someone else's backdoor, and license poison — silently, at machine speed. REVENANT is the other way: it learns the *technique*, never the code — reimplemented clean-room from a plain-language description, adopted only through a held-out benchmark and a recorded owner approval. The result is a security tool whose capability compounds while its trust surface doesn't: it can learn from a hostile ecosystem without becoming it.

![REVENANT terminal demo](docs/revenant/demo.gif)

> Introduced to the upstream maintainer here: [BaaRai/ARTEX#486](https://github.com/BaaRai/ARTEX/issues/486)

## The learning loop — REVENANT × FRONTIER × NEGATIVE GRAPH

![The learning loop](docs/revenant/learning-loop.svg)

Stock ARTEX has three structural limits: it is **static** (run 100 is no smarter than run 1), it dispatches by **planner intuition** rather than measured value, and it is **amnesiac** — failures are recorded but never generalized, so ruled-out space gets retested forever. Three governed components close the loop:

| Component | What it does | Status |
|---|---|---|
| **REVENANT** (Loop C overlay) | Learns techniques from the fork ecosystem, clean-room, and adopts only what held-out benchmarks prove — capability compounds across runs | ✅ Built (Phases 1–2) — overlay ships OFF |
| [**FRONTIER**](loopc/frontier/README.md) | Scores the asset graph's unexplored frontier by structural position — bridges, betweenness, expected information gain — and re-ranks the intent queue. The planner's intuition becomes arithmetic | 🔷 Design — governed candidate |
| [**NEGATIVE GRAPH**](loopc/negative-graph/README.md) | Distills failed intents into defeasible, expiring constraints propagated across the exploration graph, so no worker ever retests ruled-out space — with a probation quota so new techniques can't be starved by old conclusions | 🔷 Design — governed candidate |
| [**ANTI-HONEYPOT**](loopc/anti-honeypot/README.md) | A staged, cost-ordered probe ladder that recognizes deception environments — honeypots, shadows, agent traps — before the agent burns budget, leaks its playbook, or gets counter-exploited; verdicts run CLEAR / SUSPECT / DECOY-CONFIRMED / INSTRUMENTED-REAL | 🔷 Design — governed candidate (Agent X gate PASS 0.72) |

All three policy modules run *through* the same adoption gate as every technique: flag off by default, factorial benchmarks (module on/off × technique) so policy effects and technique effects are measured separately, and hash-chained receipts for every adoption — and, for NEGATIVE GRAPH, for every suppression.

![ANTI-HONEYPOT — the probe ladder and the verdict bands](docs/revenant/anti-honeypot.svg)

ANTI-HONEYPOT exists because the measurement now exists: against a source-planned honeypot defense, stock ARTEX's real compromises fell from 20/40 to 0/40 — its exploits *succeeded on a shadow* while it reported a planted fake secret as genuine in 30 of 120 runs (Roh et al. 2026, arXiv:2611.07611). The module's job is to make sure the loop's budget and playbook are spent on systems that exist.

## Why this exists — the "so what"

The obvious way to make a security tool learn from its ecosystem is also the dangerous way: copy the forks' code. That is how a tool absorbs stripped guardrails, someone else's backdoor, and license poison — silently, at machine speed. The ecosystem REVENANT learns from includes forks built specifically to remove the original's safety constraints.

REVENANT is the other way. It learns the *technique*, never the code: Scout reads the forks and records what they do in plain language; Builder reimplements from that description, clean-room; and nothing enters the active tool without passing a held-out benchmark and a recorded owner approval — gated in code by the JEV governor, with a hash-chained receipt for every adoption. Techniques that never prove themselves stay candidates forever. The registry currently holds 96 of them, and all 96 are still candidates — that is not a backlog, it is the gate working.

The result is a security tool whose capability compounds while its trust surface doesn't: it can learn from a hostile ecosystem without becoming it.

## How it works

![REVENANT loop](docs/revenant/revenant-loop.png)

- **Scout** reads the fork ecosystem — the code, not the READMEs — and extracts technique deltas against the pinned baseline into a registry. Every entry is behavioral (what it does, in plain language), sourced, dated, and confidence-labeled. **No fork code is copied or executed. Ever.**
- **Registry (Capsules)** is the durable memory: append-only, evidence-backed state that survives builds, model swaps, and redeploys. The capability lives in the memory; the code is the disposable part.
- **Builder** reimplements registry techniques *clean-room* as ARTEX skills, staged for review — never written straight into the active tree.
- **JEV Governor** gates every adoption, mechanically enforcing the RSI contract (below). It proposes nothing and executes nothing; it only decides.
- **Benchmarks (Mission Branching)** run held-out tasks as paired branches — baseline vs candidate, same seed — with regressions attributed to a specific module.
- **Experience Evolution** promotes cross-task lessons out of ARTEX's shadow-mode Loop B through the same gate.

The variants REVENANT produces exist for one purpose: to be faced by defensive systems (it is the sparring-partner engine behind [Ghost Reaper](https://github.com/Insider77Circle/Ghost-Reaper)) so detection coverage is measured against a *current* adversary, not a museum piece.

## The three loops

![ARTEX's RSI loops](docs/revenant/three-loops.png)

ARTEX already learns within a task (Loop A) and records lessons across tasks in shadow mode (Loop B). Loop C — improving the harness itself — is where an unguarded system can silently damage itself, which is why upstream left it as a contract. REVENANT implements Loop C *under* that contract:

1. **Live tasks propose; held-out benchmarks adopt.** A live success is never adoption evidence.
2. **Owner approval per adoption** — one explicit, recorded action. No self-approval, no silent state.
3. **Immutable surfaces** — gates, scope and authorization checks, prompt-injection defenses, and tool allowlists are never in the search space.
4. **One-step rollback** — prompt changes are versioned; skills are files under git.
5. **Flag off by default** — the overlay ships disabled; enabling it is an owner decision, checked per run.
6. **Bounded edit budget**, annealed per round.
7. **Attribution** — regressions are pinned to a module, not to "the loop."
8. **Clean-room only** — techniques are learned by reading and reimplemented from understanding.

## Status — honest, by phase

| Phase | What | State |
|---|---|---|
| 0 | Baseline pinned (BaaRai/ARTEX @ 565f448), seams surveyed | ✅ Done |
| 1 | Scout ecosystem pass — 21/21 forks read first-hand | ✅ Done — **96 techniques** registered (63 high confidence). First-hand reading corrected published survey claims (e.g. one fork's widely-reported proxy pool is not in its code) |
| 2 | Governor adoption gate + capsule wiring | ✅ Built — pipeline `candidate → staged → benchmarked → adopted`; adoption refuses without flag + passing benchmark + recorded owner approval; hash-chained decision receipts; 14/14 tests pass; **overlay ships OFF** |
| 3 | Builder clean-room modules (access-persistence first) + held-out benchmark runs | ⏳ Gated — requires the owner's lab and per-batch go-ahead |
| 3.5 | FRONTIER + NEGATIVE GRAPH policy modules (designs in `loopc/frontier/`, `loopc/negative-graph/`) | 🔷 Design — wired in as governed candidates 2026-12-09; build gated on the same lab + per-batch rule as Phase 3 |
| 3.6 | ANTI-HONEYPOT deception-recognition module (design in `loopc/anti-honeypot/`) | 🔷 Design — Agent X gate PASS 0.72, wired in as a governed candidate 2026-12-09; build gated on the same lab + per-batch rule |
| 4 | Loop B lesson promotion path | Planned |
| 5 | Cross-technique fusion proposals through the novelty gate | Planned |

Nothing in this repository runs against anything. Execution happens only in the owner's lab, per batch, on the owner's word.

## Why "REVENANT"

The original ARTEX died — repo deleted — and returned through its forks. REVENANT is that pattern, made deliberate: a system whose persistence comes from being *rebuildable*. Delete its build, swap its model, replace its baseline — the library remains, and the Builder re-derives the capability onto whatever chassis is current.

## Upstream

This is a fork of [BaaRai/ARTEX](https://github.com/BaaRai/ARTEX), the English continuation of Autumn-27/ARTEX, without which none of this exists. For ARTEX itself — install, configuration, usage — see the upstream repository and the documentation in [`docs/`](docs/). Anything here that proves generally useful will be offered upstream as PRs.

## License

AGPL-3.0, inherited from upstream and kept deliberately. If the combined work is distributed, the obligations attach to the whole — that is the price of building on a commons, and it is paid gladly.

## Safety

REVENANT is defensive research infrastructure: its output is adversary *variants for detection testing in a lab*. It inherits ARTEX's scope and authorization checks as immutable surfaces, adds an adoption governor on top, and ships disabled. If you are looking for the variant with the guardrails stripped out, several forks already did that — this is the one studying them.
