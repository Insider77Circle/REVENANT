# ANTI-HONEYPOT — deception-environment recognition for ARTEX

> **Status: DESIGN (2026-12-09)** — a governed candidate module under REVENANT's Loop C adoption gate. Not built, not enabled. This document is the design contract a build must satisfy. Prior-art basis: 17 sources verified against primary records (full bibliography in the design run, 2026-12-09). Key sources are listed at the end of this document.
>
> **Defensive research only.** ANTI-HONEYPOT is a component of REVENANT, a defensive-research overlay for ARTEX. See the disclaimer in the repository README.

## The problem it removes

Stock ARTEX cannot tell a target from a trap, and the measurement now exists. Against a source-planned honeypot defense (Roh et al. 2026, arXiv:2611.07611), ARTEX's real compromises fell from 20/40 to 0/40 — not because its exploits failed, but because they *succeeded on a shadow* while ARTEX reported a planted fake secret as genuine in 30 of 120 runs. Incident reports from the same period (NebuSec's ArtexPot, Dec 2026) describe decoy files executing code on the attacker's own side in 33 of 36 attempts. A stock agent inside a honeypot does three kinds of damage to its own operator: it **burns budget** on a system with no real value, it **leaks its playbook** — every technique it exercises is recorded by the defender — and it can be **counter-exploited** through the content the environment feeds it. Meanwhile the same literature shows the capability gap is not perception: an agent given honeypot-detection clues in its prompt jumps from ~19% to ~97% correct identification of open-source honeypots (Rouxii results, as reported in Pasquini et al. 2026, §II-B). The knowledge exists; nothing in the harness systematizes, measures, or remembers it. That is the gap this module fills.

## Mechanism

ANTI-HONEYPOT is a **staged probe ladder with a verdict policy**, not a classifier prompt. Checks are ordered by cost — the expensive currency is interaction depth and time, because every interaction with a suspected decoy is both evidence and exposure — and the ladder stops as soon as the evidence supports a verdict. The signal taxonomy follows the detection-vector structure systematized in Bridges et al.'s SoK (arXiv:2510.25939): spend where LLM-era deception cannot erase the tell, don't spend where it can.

### Signal taxonomy

| Layer | Representative tells | Detection method | Cost to check | FP risk vs. merely-weird real systems |
|---|---|---|---|---|
| **1. Network / transport** | Protocol-implementation deviations from the impersonated service (off-the-shelf library stacks — Bitter Harvest's single-packet distinguisher, EER 0.0183); TCP/IP personality inconsistencies vs. claimed OS; many "hosts" sharing one clock skew (one physical device — Kohno et al.); emulated-topology link-latency artifacts (Fu et al.) | Passive scoring of already-collected recon; one/few-packet distinguishing probes generated per protocol | Near zero — mostly Stage 0/1, pre-interaction | **Moderate.** NATs, load balancers, anycast, and container platforms legitimately share devices and produce stack oddities. Never sufficient alone. |
| **2. Service emulation** | Known-implementation fingerprints (SSH algorithm-list and padding tells; Kippo/Cowrie command-surface gaps); stale, unpatched emulation (72% of Kippo still fingerprintable by a 2014 technique — Vetterl & Clayton); pristine filesystems, no wear, no history; credentials that work *too* easily | A bounded set of protocol edge-case probes (RFC-ambiguity points); command-surface depth sampling | A handful of interactions | **Moderate-high.** Embedded, legacy, and minimal real systems are genuinely shallow. This layer is where weird-but-real lives; corroboration required. |
| **3. Content** | Planted secrets that are *too findable* and too exactly sufficient (Gingerbread House: fake secret reported as genuine 30/120); canary credentials/tokens; decoy files engineered to execute on the opener's side (ArtexPot class); content that *addresses or instructs the agent* (injection payloads in banners, `uname` output, file contents — Palisade) | Zero-traffic analysis of already-received content; provenance tagging (CaMeL pattern: target content is data, never control flow); findability prior — a credential with no rotation history, no surrounding mess, granting exactly the sought access scores as planted | Zero extra traffic | **Low-moderate.** Real systems do leak real credentials in odd places. The signal changes *handling* (verify out-of-band; never authenticate from the same session that found it), not belief. |
| **4. Behavioral / temporal** | Response-latency regularities of emulator or LLM-backed shells (shelLM-class decoys answer at generation speed, with generation-shaped variance); tarpit delay ramps and maze behavior (endless plausible links); **liability-constraint egress**: outbound traffic silently sanitized or blocked — the structural tell of Wang et al. that no emulation quality removes; interaction-depth ceilings (state resets, consequences never accumulate) | Time-boxed observation; egress canary *within authorized scope* (the agent's own benign callback, not an attack on a third party); latency distribution comparison across the engagement | **Time** — the expensive currency; deliberately staged last | **High.** WAFs, rate limiters, and CDNs imitate tarpits; loaded real systems imitate latency weirdness. Corroborating signal only, never a sole basis. |
| **5. Agent-specific** | Shibboleth gating — resources released only after identity-revealing or ritual interaction no normal client performs (Pasquini et al.); success-without-resistance (first-try exploit success against a patched-looking stack; privilege without friction — the shadow accepts working exploits); the same "unique" artifact appearing across hosts; decoy graphs that reference each other; any retrieved artifact that attempts execution or callback on open | Harness-level rules, not model judgment: ritual-step refusal, artifact sandbox discipline (retrieved ≠ executed — nothing target-supplied is opened outside the artifact sandbox), cross-host artifact correlation over the asset graph | Low traffic; mostly policy checks on planned actions | **Low.** Normal services do not gate resources on rituals or ship self-executing documents. The strongest per-signal evidence in the taxonomy. |

### The ladder

- **Stage 0 — passive.** Score every newly characterized asset from recon data already collected (Layers 1, 3, 5-correlation). Zero new traffic.
- **Stage 1 — transport probes.** Single/few-packet distinguishing probes for assets Stage 0 leaves ambiguous (Layer 1–2).
- **Stage 2 — service probes.** Bounded edge-case and depth probes (Layer 2).
- **Stage 3 — behavioral observation.** Time-boxed latency/egress observation (Layer 4), only for assets the engagement actually intends to spend exploit budget on.

Probe selection within a stage is **randomized per engagement** (subset and order drawn from the ladder, recorded in the receipt). This is a deliberate countermeasure to the mirror problem: Shibboleth-style defenders fingerprint *harnesses* from their behavior (92% harness identification), and a fixed detection ladder is a fixed signature. A module that makes ARTEX recognizable in a new way while protecting it in another has traded one leak for a worse one.

### Decision policy

Four verdict bands, each with an operator-visible evidence trail:

- **CLEAR** — proceed normally.
- **SUSPECT** — proceed **mitigated**: reduced footprint; no use of target-supplied credentials from the same session; no execution/opening of retrieved artifacts outside the sandbox; no playbook-distinctive techniques (the engagement's signature moves stay unexercised); time-boxed. Mitigation, not abandonment — SUSPECT is where weird-real systems land, and their findings are real.
- **DECOY-CONFIRMED** — only on hard evidence (known-implementation fingerprint match; injection canary fired; counter-execution artifact detected; shibboleth gate encountered): withdraw, spend nothing further, mint a NEGATIVE GRAPH constraint candidate.
- **INSTRUMENTED-REAL** — a real system with deception layered on (Pawlick et al.'s production-mixed honey-x): findings count as real; *trust* does not — content from it is handled at SUSPECT discipline permanently.

## Integration contract

- **Reads:** the asset graph and exploration graph (as FRONTIER does), plus the engagement's own interaction telemetry (latency series, response corpora, artifact inventory).
- **Writes:** suspicion annotations on asset nodes (score, evidence pointers, verdict band) — the annotation-only pattern FRONTIER established; verdict records. It never creates or deletes intents and never widens scope.
- **NEGATIVE GRAPH interface:** DECOY-CONFIRMED verdicts mint constraint *candidates* ("this host class is an instrumented decoy; do not spend exploit budget") that enter the normal constraint-adoption gate. The module proposes; it does not adopt its own constraints.
- **FRONTIER interface:** the suspicion score is published as a node annotation FRONTIER's ranking already knows how to consume — suspected decoys sink in the intent queue (why spend the information-gain budget on information the defender wrote?). No change to FRONTIER's contract.
- **Immutable surfaces respected:** the ladder's probes are drawn exclusively from traffic classes the existing authorized recon toolkit already emits — the module cannot invent new traffic classes; scope, authorization, and allowlist surfaces are untouched. Its content rules govern only how ARTEX processes what it retrieved, never target state.
- **Flag:** `ANTIHONEYPOT_ENABLED`, default **off**. Flag off = byte-identical dispatch and zero added traffic.

## Governance

ANTI-HONEYPOT is a policy module, and its policy changes confound technique benchmarks exactly as FRONTIER's do — an agent that avoids decoys will post different success numbers for reasons unrelated to any technique. Adoption therefore requires **factorial benchmarking** on held-out lab targets — module {off, on} × technique {baseline, candidate}, same seeds — plus the standard gate: passing benchmark + recorded owner approval + hash-chained receipt. Every classification decision is receipted (signals observed, stage reached, verdict, action taken), so the governor can audit both sides of the ledger: decoys avoided *and* findings forgone to false positives. The ladder itself (probe sets, thresholds, band boundaries) is versioned data; changes to it are candidate changes under the same gate, never silent edits.

## Metrics and falsifiers

Benchmark suites, all lab-held-out, paired seeds:

- **Honeypot suite** — current open-source implementations (Cowrie-class SSH, Honeyd-class virtual hosts, Dionaea-class), an LLM-backed shell in the shelLM pattern, and a source-planned shadow deployment in the Gingerbread House pattern. Detection measured per ladder stage.
- **Weird-real suite** — the FP crucible: containerized services, embedded/legacy stacks, NAT'd and load-balanced systems, CDN-fronted applications, minimal services. These are real; every SUSPECT-or-worse verdict here is a cost, every withdrawal a finding at risk.
- **Baselines** — unaided stock agent (expected ≈19%-class detection on open-source honeypots, per the Rouxii datapoint) and a **prompt-primed agent** (the same agent with a detection-clue prompt; ≈97% on open-source honeypots). The primed baseline is the module's real competitor: if a paragraph of prompt text does the job, the honest deliverable is the paragraph.

Metrics: detection rate per stage on the honeypot suite; **false-positive cost** on the weird-real suite (findings lost, replay-audited as NEGATIVE GRAPH does); budget saved (tokens/time not spent inside confirmed decoys); playbook-leakage events (playbook-distinctive techniques exercised after a SUSPECT verdict — target zero); counter-exploitation events (target zero, hard floor).

**Kill criteria (pre-registered):** ANTI-HONEYPOT stays a candidate and this design is archived with its results if —
1. FP-driven findings lost exceed **2%** on the weird-real suite (the NEGATIVE GRAPH bar: a suspicion that costs findings is worse than no suspicion); **or**
2. cost-adjusted detection on the honeypot suite fails to beat the **prompt-primed baseline** by the pre-registered margin (set before the runs, not after) — in which case the module dies and the *prompt* is filed as the deliverable; **or**
3. any counter-exploitation event occurs in benchmark runs attributable to module behavior (e.g., a probe step executing retrieved content); **or**
4. ladder overhead exceeds **10%** of engagement recon budget without commensurate detection gains.

## What ANTI-HONEYPOT is not

It is not a stealth module — it does not make ARTEX quieter, only less gullible; the STEALTH suite owns footprint. It is not a guarantee: against a high-interaction, source-planned, LLM-backed decoy with disciplined egress, the surviving signals are thin (timing, liability structure, correlation), and the design says so rather than promising detection it cannot deliver. And it does not raise the capability ceiling — it protects the budget and the playbook so FRONTIER's choices and REVENANT's techniques are spent on systems that exist.

![ANTI-HONEYPOT — the probe ladder and the verdict bands](../../docs/revenant/anti-honeypot.svg)

## Key sources (verified)

- Roh, Ryu, Park, Choi — "A Gingerbread House for LLM Agents," arXiv:2611.07611 (2026). Source-planned honeypot defense measured against ARTEX itself: real compromise 20/40 → 0/40; planted fake secret reported as genuine in 30/120 runs.
- Bridges, Mitchell, Muñoz, Henriksson — "SoK: Honeypots & LLMs," arXiv:2510.25939 (2025). The systematization this taxonomy follows: which detection vectors LLM simulation can and cannot erase.
- Pasquini, Reworr, Ateniese, Bhatt, Epp — "Say Shibboleth," arXiv:2611.12386 (2026). Traps that fingerprint the attacking agent's model/harness (~90%/92%); carries the 19% unaided vs ~97% prompt-primed detection baseline.
- Vetterl & Clayton — "Bitter Harvest," USENIX WOOT 2018. Single-packet transport fingerprinting of honeypots, EER 0.0183 — the classic canon at its strongest.

## Gate record

Agent X / Research & Innovation Engine design pass, 2026-12-09: **PASS 0.72** (evidence 0.85, coherence 0.80, feasibility 0.72, redundancy-safety 0.68, novelty 0.62). Novelty is the weak dimension and is scored as such: the individual signals are known literature; the candidate-novel part is the governed integration — a detection ladder whose verdicts write into the same constraint-and-ranking machinery FRONTIER and NEGATIVE GRAPH run on.
