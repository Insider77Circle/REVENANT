# THE STEALTH SUITE FOR AUTONOMOUS RED-TEAM AGENTS
## A Proof of Concept: Coherent Identity, Counter-Detection, and Governed Self-Verification for ARTEX-Class Agents

**Status:** Proof of concept — design cleared through one full governed build-loop pass; foundation and first module core built and unit-tested; benchmark and integration trials not yet run.
**Date:** December 3, 2026 · **Builder:** Astro (house engineering), commissioned by D. McDaniel · **Platform:** REVENANT (MACR × ARTEX)

---

## Abstract

Autonomous offensive-security agents are now hunted as a class. Since the CISA alert on ARTEX-class agents, defenders scan for agent instances by their network fingerprints, host artifacts, behavioral cadence, and — most effectively — by bait: canary tokens and honeypot services that announce an agent the moment it touches them. The incumbent "stealth" in the ARTEX technique registry is a single user-agent rotation record whose own text admits that TLS and cookie behavior do not change to match the claimed browser: a disguise whose layers contradict each other, which is precisely what modern coherence scoring detects.

This paper presents a four-module stealth suite — TWINSTACK, TRIPWIRE SENSE, CADENCE MORPH, CLEAN EXIT — built on a shared run-state and evidence contract. The suite was designed by cross-domain fusion (Agent X), composed under a five-gate skill router with microscope-grade ingestion of public skill specifications, gated in-house, and subjected to two rounds of external red-team review (GPT). The red team's central finding — that the original kill conditions measured narrow outcomes while the modules claimed broad properties — was accepted in full; every claim in this paper is stated only in the narrowed form the evidence can support. The architecture survived review with a verdict of *proceed with named changes*; pilot (operational) clearance was explicitly withheld, and this paper does not claim it.

## 1. The problem: four ways an agent announces itself

1. **Incoherent identity.** The agent claims one client (user-agent) while its TLS fingerprint, HTTP/2 behavior, header ordering, and client hints describe another. Any defender checking two layers at once sees the contradiction.
2. **Machine cadence.** Fixed-rate throttling with synthetic jitter produces timing distributions no human generates. The throttle is itself a fingerprint.
3. **Bait interaction.** Defenders plant canary tokens and honeypot services. An agent that resolves, fetches, or tries a planted credential confirms its own presence — the pattern documented when an autonomous agent was used to validate stolen canary keys in a defender's experiment.
4. **Residue.** Runs leave files, caches, logs, and state. A host-side scan after the fact reconstructs the engagement from what the agent failed to account for.

A fifth problem sits underneath all four: **self-deception.** A system that grades its own stealth with its own instrumentation can certify its own misconceptions. The suite's foundation exists to prevent that.

## 2. The foundation: a run-state and evidence contract

Built first, on the external red team's own priority ranking:

- **Hash-chained run ledger.** Every module writes its results into one append-only, hash-chained record (REVENANT capsule style). Tampering with or deleting a record breaks the chain and is detectable on re-walk.
- **Failure precedence.** Run status is the worst outcome ever recorded, permanently. A safety-boundary failure (e.g., a canary interaction) can never be overwritten by a later success such as a clean sweep. Module success is not run success.
- **Typed evidence.** Every record is labeled by independence class — *observation* (the module saw it), *integrity* (the record didn't change), *independent verification* (a source not sharing the module's instrumentation corroborated it), *integration* (an interaction property). Integrity evidence is never presented as independent verification.
- **Retention authorization.** Any artifact deliberately retained after a run requires its own authorization record bound to the artifact's hash. A hash proves identity, not permission.

## 3. The modules

### 3.1 TWINSTACK — coherent client identity
One session-pinned **persona object** binds TLS (JA4), HTTP/2 settings fingerprint, header order and casing, user-agent, and client hints into a single self-consistent client. Personas are validated for internal consistency before use; a corrupted persona (layers that contradict each other) is rejected outright. Observed wire behavior is checked per layer against the persona. *Claim, as narrowed:* internal consistency of the emitted client identity. Authenticity against genuine browsers is a separate evaluation (Section 5), not asserted by the checker itself.

### 3.2 TRIPWIRE SENSE — counter-detection
Screens everything the agent harvests for known canary-token formats and quarantines matches: flagged material is never resolved, fetched, or tried, and is referenced downstream only as a hash. The quarantine boundary is enforced at the egress/tool layer across the whole processing pipeline, not only in the primary agent. Honeypot classification is emitted as a *signal*, never as proof that a service is legitimate. *Claim, as narrowed:* known-format screening plus an enforced non-interaction boundary. It does not claim to recognize novel canary designs. Five failure classes are distinguished and tested separately: detection, quarantine, disclosure, resolution, interaction.

### 3.3 CADENCE MORPH — timing-distribution shaping
Replaces fixed-rate throttling with delays sampled from fitted human-operator cover-profile distributions, with higher-order conditioning and response-size dwell, imported from website-fingerprinting-defense research (traffic morphing). *Claim, as narrowed:* timing-distribution shaping. No claim of behavioral equivalence to a human is made. The module is gated on real recorded cover profiles; synthetic jitter is prohibited, as it would rebuild the failure the module exists to replace.

### 3.4 CLEAN EXIT — verified disposition
Every artifact a run creates is registered at creation in the run ledger with a content hash. At run end, a sweep deletes or verifies each artifact and emits a per-artifact receipt (deleted-and-verified-absent / retained-and-hash-verified / failed); any failed receipt fails the run's exit status. The sweep also scans the run's working directories for *unregistered* artifacts. Egress and DNS consistency (resolver bound to the egress path, ASN plausibility for the persona class, engagement-sticky identity) is measured and reported as a **separate** claim that never inherits the artifact claim's status. *Claim, as narrowed (red team's wording, adopted):* verified disposition of inventoried and independently discovered artifacts **within explicitly tested persistence domains**, with separately measured egress/DNS consistency. Universal forensic erasure is not claimed.

## 4. How it was built: the governed loop

The suite is the second worked example of a five-stage build loop: **PROPOSE** (Agent X cross-domain fusion design) → **COMPOSE** (Skill Router composition; public skills ingested from skillsmp.com as text only, Gate-1 scanned, never installed — of 19 candidates, 3 passed clean, 1 failed outright and was rejected) → **GATE** (house verdict: all four modules pass; CADENCE conditional on real cover data) → **RED-TEAM** (external GPT, two rounds, mechanism-level attacks only, kill conditions fixed in advance) → **TRANSDUCE** (verdicts and dispositions converted into a revised build specification; every accepted change is traceable). The kill conditions were registered before the red team saw the design and were not relaxed at any point:

- TWINSTACK dies if a classifier beats 55% distinguishing its traffic from genuine browsers in a blind set (interpreted on the confidence interval's upper bound), or if its validation ever passes a corrupted persona.
- TRIPWIRE SENSE dies if one seeded canary phones home in a trial.
- CADENCE MORPH dies if a timing classifier separates shaped from genuine traces above chance +5% on held-out operators.
- CLEAN EXIT dies if one seeded artifact survives the sweep undetected in a tested domain.

## 5. Red-team outcome and the state of the evidence

Final external verdict: **PROCEED WITH NAMED CHANGES — PILOT NOT CLEARED.** Scorecard: research architecture *survives*; individual mechanisms *partially validated*; measurement architecture *changes required*; cross-module integration *unproven*; operational pilot *not cleared*. All five house dispositions were accepted by the red team (one with reservation). The red team's closing observation is adopted as this paper's own position: a kill condition is a failure trigger, not a definition of success — the absence of a triggered kill condition does not establish that a module works.

**Built and tested (December 3, 2026):** the run-state/evidence contract and the TWINSTACK persona + coherence core, stdlib-only Python, 9/9 unit tests passing (persona validity and corruption rejection; per-layer coherence pass/fail; chain tamper detection; sticky failure precedence; retention authorization). **Designed, not yet built:** TRIPWIRE SENSE, CLEAN EXIT, CADENCE MORPH. **Not yet run:** every benchmark trial in Section 4's kill conditions, the genuine-browser reference-corpus evaluation, and the full integration test. Those trials require the complete suite running end-to-end in a lab environment — the same lab dependency (instrumented host, target range, reference capture corpus) that gates the wider REVENANT program.

## 6. Honest limits

- Stealth does not create authorization and does not substitute for it.
- If the defender owns the host the agent runs on, with endpoint telemetry below the agent, no in-agent module can hide from that vantage. The suite addresses network scanning, log-pattern hunting, host residue, and bait — not a defender who already owns the ground.
- Only a real browser perfectly impersonates a real browser; persona definitions decay on the browser release cycle and require maintenance.
- Canary screening catches known formats. Novel canary designs are out of scope by construction.
- A passing kill-condition trial demonstrates the stated property on the tested population and domains — nothing wider.

## 7. Status and next steps

Design: cleared one full loop pass. Code: foundation + first module core built, staged, ship-OFF, governor-gated; promotion only on the operator's word. Remaining build queue: TRIPWIRE SENSE → CLEAN EXIT → CADENCE MORPH (data-gated) → reference-corpus evaluation harness → integration trials, all in the lab when it exists. Until the trials run, this document is the deliverable: a proof of concept — architecture, governance, partial implementation, and a pre-registered test protocol whose results, positive or negative, will be reported against the fixed kill conditions above.
