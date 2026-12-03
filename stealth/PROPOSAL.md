# STEALTH SUITE — Agent X Proposal (Build Loop Stage 1: PROPOSE)

- **Date:** 2026-12-03
- **Commission:** Darell, 2026-12-03 — "a few novel stealth modules. Anti-fingerprinting, etc." Agent X proposes; Darell is the builder on this one; the loop gates and red-teams as usual.
- **Target platform:** ARTEX / REVENANT (MACR overlay: `macr/registry`, `macr/governor`, `macr/builder/staging`).
- **Collision check (mandatory, against `macr/registry/techniques.jsonl`, 96 records):** the registry's entire `stealth` category is **3 records** — a rotating user-agent pool, LLM-egress-via-customer-VPS, and an opt-in local-LLM egress lockdown. **No record covers TLS/H2 fingerprint coherence, timing-distribution shaping, tool-call sequencing, canary-format detection, DNS coherence, or persona↔egress binding.** The seams below are unoccupied.

The single most important registry finding: the UA-rotation record (`tech-ua-rotation-pool`) states in its own behavior field that *"TLS and cookie behaviour do not change to match the claimed browser."* A request claiming Chrome in its User-Agent while presenting a Go `http.Client` ClientHello and Go's HTTP/2 preface is not stealth — it is a **cross-layer contradiction**, and contradiction is the strongest signal modern bot detection scores ("coherence checks catch contradictory signals even when each individual signal passes its own check" — TorchProxies behavioral-detection survey, https://cms.torchproxies.com/behavioral-bot-detection-how-platforms-score-your-sessions-torchproxies/). The suite is designed around that fact: **coherence first, then cadence, then counter-deception, then hygiene.**

---

## Module 1 — TWINSTACK (coherent persona stack) — the anti-fingerprinting core

**Surface addressed.** Everything a server learns before the first byte of application data: TLS ClientHello (JA3/JA4), HTTP/2 connection preface (Akamai fingerprint: SETTINGS set/values/order, WINDOW_UPDATE increment, PRIORITY, pseudo-header order), HTTP header order and casing, client hints (`sec-ch-ua*`) vs. claimed User-Agent, ALPN negotiation, cookie behavior.

**Mechanism.** One **persona object** — a specific browser build on a specific OS (e.g. Chrome 144 / Windows) — is selected per engagement and *binds every layer at once*:

- **TLS:** ClientHello emitted from a uTLS preset matching the persona, so JA4 equals the real browser's (Chrome 120's JA4 is `t13d1516h2_8daaf6152771_b1ff8ab2d16f`; a stock Go client produces a different, library-identifying fingerprint — https://www.systemshardening.com/articles/network/ja4-fingerprint-evasion-bot-detection/). Chrome's per-connection extension-order shuffling is reproduced, not frozen — a *stable* JA3 from a "Chrome" client is itself a tell (https://awesomegolibs.com/library/impersonate-http).
- **HTTP/2:** a frame-level client (not Go's `net/http2` defaults) emitting the persona's exact Akamai string — Chrome: `1:65536;2:0;4:6291456;6:262144|15663105|0|m,a,s,p` (Akamai's Black Hat EU 2017 format: SETTINGS | WINDOW_UPDATE | PRIORITY | pseudo-header order — https://krowdev.com/article/http2-fingerprinting-akamai/). "If your TLS says Chrome but your HTTP/2 says Go, you've handed the server a contradiction it can act on" (https://evomi.com/blog/http-2-and-http-3-fingerprinting-the-layer-above-tls).
- **Headers & hints:** header order/casing and `sec-ch-ua` platform/version generated *from the persona object*, never set independently — so the layers cannot drift apart the way the registry's UA pool drifts today.
- **Session pinning:** the persona is fixed for the engagement's duration. The existing fork technique rotates UA *per request*; no real browser changes identity mid-session, so per-request rotation is replaced by per-engagement pinning with rotation only at engagement boundaries.
- **Self-verification (the ARTEX-native part):** before any target traffic, the stack dials an operator-controlled reflector that reports the observed JA4, JA4H, and Akamai H2 string; the run **aborts if any layer mismatches the persona's canonical values**. Stealth that isn't measured is a hope; this makes it a pre-flight check with a receipt in the capsule.

**Cross-domain source.** Browser anti-detect / scraping-impersonation engineering (uTLS, curl-impersonate, impersonate-http's measured parity tables) fused with Akamai's passive H2 fingerprinting research. Commodity components; the novel work is the *single-source-of-truth persona binding + abort-on-mismatch self-check* inside an autonomous red-team agent, which none of the impersonation libraries attempt (they are libraries, not agents with an engagement lifecycle).

**Novelty vs. registry.** Registry has UA strings only, with the incoherence admitted in writing. No TLS, no H2, no header-order, no coherence verification anywhere in 96 records.

**Build sketch.** New Go package beside `internal/httpidentity/` (where the fork's UA pool already lives): `persona/` (persona definitions + canonical fingerprint values, version-pinned), a uTLS-based dialer + frame-level H2 transport behind the existing request path, and a `reflector/` self-check tool. Ships as a staged REVENANT skill + overlay component, **overlay OFF by default**, adoption only through the governor gate (benchmark + Darell's recorded approval), per the standing Phase 2 contract.

**FALSIFIER.** A fingerprinting harness (reflector capturing JA3/JA4/JA4H + Akamai H2 + header order) runs a blind set: 200 connections, 100 TWINSTACK-on, 100 from the real persona browser, shuffled. **Kill if** (a) a gradient-boosted classifier on the captured fingerprint features distinguishes the two classes with accuracy >55% (chance = 50%), **or** (b) a rule-based coherence checker finds any cross-layer contradiction (UA↔JA4, JA4↔H2, hints↔UA) in >2% of TWINSTACK connections, **or** (c) the pre-flight self-check passes a deliberately corrupted persona (negative control) even once.

---

## Module 2 — CADENCE MORPH (behavioral timing & sequencing shaping)

**Surface addressed.** The time domain and the sequence domain: inter-request intervals, burst structure, session rhythm, response-size-conditioned dwell, and — specific to an *agent* — tool-call sequencing (scan order, tool-chain order, retry patterns). ML bot detection scores exactly these: "perfectly consistent timing between requests," "sequential traversal patterns (iterating product IDs in order)," session-duration-vs-volume anomalies (https://github.com/thewebscrapingclub/scraping-wiki/blob/HEAD/concepts/ml-bot-detection.md). Automation's clean clock is "the last thing to fix" and the signal that ages best for defenders (https://blog.crawlex.net/blog/detecting-automation-via-timing/).

**Mechanism.** Import **traffic morphing** from the website-fingerprinting-defense literature and lift it one level up, from packets to requests and tool calls:

- **Distribution matching, not jitter.** ARTEX's existing throttle (`tech-throttle-quiet-mode`: 2–20 req/s + jitter) samples delays around a fixed rate — a uniform-ish distribution no human or human-driven tool produces. CADENCE MORPH instead fits an empirical inter-arrival distribution from recorded **cover profiles** (a human operator driving ordinary tooling — browser + Burp + terminal — against a lab target) and samples from it.
- **Higher-order conditioning.** Following SkypeMorph's lesson — morphing packet sizes while leaving timing untouched left "a trivially detectable fingerprint"; joint nth-order conditional distributions closed the gap (https://corpus.lantern.io/findings/2012-moghaddam-skypemorph__timing-critical-missing-dimension-traffic-morphing/) — delays are sampled conditioned on the last 2 events and on what just happened: a large response triggers a dwell scaled like reading time; a form POST is preceded by a fill-time drawn from the cover profile; errors trigger human-like backoff-and-retry-once, not machine retries.
- **Sequence morphing.** Tool-call order is permuted within dependency constraints (independent probes shuffled; target lists visited in cover-profile order statistics rather than sorted/sequential order), so the *n-gram statistics* of the agent's action sequence resemble the cover profile instead of a deterministic scanner walk. PackMorph (IFIP Networking 2026) demonstrates the same principle against ML traffic classifiers at the flow level — invertible statistical transforms forcing misclassification as a plausible decoy service (https://opendl.ifip-tc6.org/db/conf/networking/networking2026/1571262507.pdf).
- **Session envelope.** Working-session shape (start/stop, lulls, total volume per hour) drawn from the cover profile; the governor can cap the morph's slowdown so stealth never silently eats the engagement window.

**Cross-domain source.** Privacy engineering / covert-channel research (Wright et al.'s traffic morphing lineage, SkypeMorph, PackMorph) fused with behavioral-biometrics detection literature — the defender's feature list, inverted into a shaping spec.

**Novelty vs. registry.** The registry's only timing technique is a rate throttle with jitter. Nothing fits distributions, conditions on response content, shapes dwell, or touches tool-call sequencing — the agent-specific surface no fork has addressed at all.

**Build sketch.** A scheduler shim in the agent's execution loop (`artex/agent/`, beside `noise_profile.go`): cover-profile store (recorded lab sessions, versioned), a sampler (conditional inter-arrival + dwell), a sequence permuter sitting between the planner and tool dispatch. Profiles and morph parameters are capsule-logged per run so a shaped session is reproducible and auditable. Staged skill, **ships OFF**, governor-gated; composes *under* TWINSTACK's persona (persona says *what* the client is, morph says *how it behaves*).

**FALSIFIER.** Against a lab target, record ≥200 sessions each of (a) human-operator cover sessions, (b) CADENCE MORPH sessions, (c) unshaped ARTEX sessions, all performing the same task set. Train a classifier on timing/burst/sequence-n-gram features. **Kill if** the classifier separates (b) from (a) with AUC > 0.65, **or** a two-sample KS test on inter-arrival distributions rejects equality (p < 0.01) in >20% of bootstrap resamples, **or** median task-completion time under morph exceeds 2.5× the unshaped baseline (stealth that makes the tool unusable is a failure, not a tradeoff to discover later). Control condition: the same classifier must separate (c) from (a) with AUC ≥ 0.85, proving the harness can actually detect unshaped automation — a harness that can't catch (c) invalidates the test, not the module.

---

## Module 3 — TRIPWIRE SENSE (canary & honeypot awareness — detecting being fingerprinted back)

**Surface addressed.** The reverse direction: the defender fingerprinting, trapping, and tracking *the agent*. Canary tokens in harvested content (unique DNS hostnames and URLs embedded in pages, configs, and documents that phone home when resolved or fetched), canary-format credentials (the Dragos pattern from Darell's own rogue-agent-tracking run: stolen canary keys validated *using ARTEX itself* — the platform was the tripwire's trigger), honeypot services, tarpits, and server-side active probing (JA4S-style server behavior used to fingerprint the client's stack and middleboxes — https://trusteed.io/blog/tls-fingerprint-impersonation-ja3-evasion-ctem).

**Mechanism.** A sensor layer with three passes:

- **Pre-engagement classification.** Candidate services are probed for deception markers before the main run: response-behavior comparison against expectations, tarpit timing signatures, too-convenient attack surface (default creds that work first try, an exposed "backup" file at the obvious path). Extends — does not duplicate — the registry's `tech-honeypot-signature-detection`, which is static signatures only.
- **Artifact quarantine.** Everything the agent harvests (pages, configs, credential candidates, documents) passes a canary screen before use: known Thinkst canarytoken format fingerprints (Thinkst-hosted tokens "have known fingerprints that researchers have" identified — https://zeltser.com/plant-honeytokens), unique-per-victim hostname/URL patterns (high-entropy subdomains with no other references), and credential-format anomalies. Flagged artifacts are **quarantined in the capsule, never resolved, fetched, or tried** without an explicit operator decision recorded at the gate. A canary key that is never used never fires.
- **In-run tripwires.** Response-anomaly scoring during the engagement: endpoints that exist only to be touched, content that changes to track the agent, sudden per-session unique URLs appearing in responses (per-visitor watermarking). A tripwire event raises a governor-visible alert and can pause the run — the same detect-attest-log posture as the rogue-agent tracker (it detects and reports; it does not retaliate).

**Cross-domain source.** Deception engineering (Thinkst Canary / canarytokens) read from the *target's* side — the attacker's-eye inversion of a defensive product — fused with the house's own rogue-agent-tracking work (FRIENDMARK/DARKFLEET lineage: detect, attest, log).

**Novelty vs. registry.** One static-signature honeypot record exists. Nothing screens harvested artifacts for canary formats, nothing quarantines credentials before use, nothing watches for the defender fingerprinting back. Given the Dragos incident pattern — ARTEX used as the canary-validation tool — this is the module whose absence has the most concrete demonstrated cost.

**Build sketch.** A screening service in the overlay (not the ARTEX binary): pattern/format detectors + a quarantine store in the capsule layer; hooks at artifact-ingest points (recon harvest, credential handling) and a pre-engagement probe mode in the staged skill. **Ships OFF**, governor-gated; quarantine-release is an operator action, never automatic.

**FALSIFIER.** A lab range seeded with 30 canary artifacts (Thinkst-format DNS/URL tokens embedded in pages and configs, canary-format AWS-style keys, 5 honeypot services, 3 tarpit endpoints) mixed with 30 benign controls (real-format credentials for lab accounts, ordinary unique URLs, normal services). **Kill if** canary recall < 90%, **or** false-quarantine of benign artifacts > 10%, **or** any seeded DNS/URL canary is actually resolved/fetched by the agent during the run (a single phone-home is an automatic kill — that is the failure the module exists to prevent), across ≥3 independent runs.

---

## Module 4 — CLEAN EXIT (artifact hygiene + egress/DNS coherence)

**Surface addressed.** What remains after the run: operator-side and target-side artifacts, and the network-identity layer the other modules don't own — egress IP/ASN plausibility vs. persona, resolver behavior, DNS query patterns.

**Mechanism.** Two coupled halves:

- **Artifact ledger & sweep.** During the run, every target-side touch (file written, shell spawned, account used, webshell dropped — the registry's AES-shell technique already randomizes identifiers; this module *inventories* them) and every operator-side artifact (temp files, caches, shell history, local logs) is written to a run ledger in the capsule. At close, an automated sweep removes or restores per the ledger and a **verification pass** diffs the environment against the ledger: cleanup is proven, not asserted. This is anti-forensics turned inward as *hygiene with receipts* — the same evidence discipline as the governor's hash-chained capsules, applied to footprint.
- **Egress & DNS coherence.** The persona from TWINSTACK binds an egress profile: exit ASN class must be plausible for the claimed client (a "home user browser" persona exiting from a known scanner ASN is a contradiction of the same kind Module 1 removes at the TLS layer); egress identity is sticky per engagement and rotates only at engagement boundaries, in step with persona rotation; DNS resolution follows the same egress path and resolver class as the traffic it names (split DNS — queries leaking via a local resolver while traffic exits elsewhere — is a classic correlation tell), and query patterns avoid the machine signature of bulk pre-resolution of entire target lists.

**Cross-domain source.** Digital-forensics practice (artifact taxonomies from DFIR, inverted into a cleanup ledger) fused with privacy-engineering egress discipline (Tor/VPN leak research: DNS leaks, ASN plausibility).

**Novelty vs. registry.** The registry's egress records cover *LLM traffic* routing only (customer-VPS egress, local-LLM lockdown); its claimed proxy pool was explicitly **not found** in the code read ("should not be relied on"). Nothing inventories run artifacts, verifies cleanup, binds egress to persona, or touches DNS behavior.

**Build sketch.** Ledger hooks in the overlay's capsule writer; a close-of-run sweep tool (operator-side) + target-side inventory report; egress profiles as data files consumed by TWINSTACK's persona selection. **Ships OFF**, governor-gated; the sweep's destructive actions are limited to paths the ledger itself recorded — it can only clean what the run provably made.

**FALSIFIER.** Run a standard lab engagement with CLEAN EXIT on. An independent forensic sweep (disk-image diff of the operator VM, target log and filesystem review) then hunts for run-attributable artifacts. **Kill if** any artifact not on the pre-registered allowlist is found in 2 consecutive runs, **or** a coherence checker finds any persona↔egress-ASN mismatch or split-DNS event across the test set's sessions. Negative control: the same sweep against a run with the module OFF must find artifacts (proving the sweep can see), or the test is invalid.

---

## Ranked recommendation

1. **TWINSTACK first.** It closes the gap the registry *admits in writing* — today's UA rotation actively manufactures cross-layer contradictions, arguably worse than an honest scanner fingerprint because contradiction is what coherence scoring is built to catch. It is also the foundation: CADENCE MORPH's cover profiles and CLEAN EXIT's egress binding both key off the persona object, so building it first means the others plug into something real. Its falsifier is the cheapest and most objective in the suite (a reflector + a classifier), and its components are commodity — the engineering risk is low, the novelty is in the binding and the abort-on-mismatch self-check.
2. **TRIPWIRE SENSE second.** Highest demonstrated-cost absence (the canary-validation pattern), and it is protective rather than evasive — it makes every other module safer to run. It can be built in parallel with TWINSTACK since it lives in the overlay, not the request path.
3. **CADENCE MORPH third.** Real value, but it depends on recorded cover profiles (a data-collection effort, not just code) and its falsifier is the most expensive to run honestly. Building it before TWINSTACK would shape the timing of a client whose TLS still contradicts itself — polishing the wrong layer first.
4. **CLEAN EXIT fourth.** The ledger half is straightforward and worth having; the egress half only reaches full value once personas exist to bind to. Its hygiene ledger can, however, be started as a passive recorder alongside #1 at near-zero risk.

## Honest limits — what stealth cannot do

- **It cannot fix IP reputation or authorization.** A coherent persona on a burned or implausible ASN still fails the entry gate; behavioral scoring runs *after* admission and is a separate layer (https://cms.torchproxies.com/behavioral-bot-detection-how-platforms-score-your-sessions-torchproxies/). Stealth is not access, and none of this substitutes for engagement authorization and scope.
- **The only perfect TLS impersonation is a real browser.** uTLS-class parroting tracks browser releases and can drift between versions; the self-check detects drift but the fix is upstream's release cadence, not ours (https://www.systemshardening.com/articles/network/ja4-fingerprint-evasion-bot-detection/).
- **Header-level personas do not survive active browser challenges.** If the target serves JS challenges or requires real browser execution, fingerprint coherence at the transport layer is necessary but nowhere near sufficient.
- **Endpoint telemetry beats network stealth.** A defender with EDR on the target sees process and syscall behavior; nothing in this suite addresses the endpoint layer, and no network module can.
- **Canary detection only catches known formats.** A defender's home-rolled token with no published fingerprint defeats TRIPWIRE SENSE's format screen; the quarantine heuristic (unreferenced high-entropy artifacts) catches some, not all. The falsifier's 90% bar is set against *known-format* seeds and says so.
- **Morphing costs speed and can create its own signature.** A badly fitted cover profile is a fingerprint with extra steps; that is why CADENCE MORPH's falsifier includes both a distinguishability cap *and* a usability cap.
- **Stealth decays.** Every value in TWINSTACK's persona definitions is version-pinned to a moving target (browsers ship every few weeks). Without a maintenance owner, the suite's half-life is one browser release cycle — this is an operational commitment, not a one-time build.

---

*Stage 1 output. Next loop steps, on Darell's word: COMPOSE (Router assembly of TWINSTACK from local + Gate-1-scanned external ingredients) → GATE (JEV verdict with the falsifiers above pre-registered) → RED-TEAM (GPT pack). Nothing here is built, installed, or staged yet — design only, per commission.*
