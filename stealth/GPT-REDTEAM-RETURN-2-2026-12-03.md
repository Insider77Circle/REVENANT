# GPT RED-TEAM RETURN 2 — STEALTH suite final integrated assessment (2026-12-03)

## Final disposition: **(ii) PROCEED WITH NAMED CHANGES — PILOT NOT CLEARED**
Scorecard: research architecture SURVIVES · individual mechanisms PARTIALLY VALIDATED · measurement architecture CHANGES REQUIRED · cross-module integration UNPROVEN · operational pilot NOT CLEARED.

## Disposition review (GPT on house dispositions)
- D1 meta-attack/evidence categories: ACCEPTED. Qualification: CI-upper-bound kill rule is conservative and defensible as a clearance rule; passing a CI is NOT proof of indistinguishability; test protocol needs pre-registered classifier families, power, independent train/test populations, CI methodology, protection against repeated testing/selective reporting.
- D2 TWINSTACK ground truth: ACCEPTED, with reference-population representativeness as a formal gate (captures are a sampled population, not universal truth; coverage + version provenance documented).
- D3 TRIPWIRE rescope: ACCEPTED — "probably the strongest architectural improvement." Added: the redaction mechanism itself needs a trust boundary and leakage testing (hashes/identifiers stay linkable; sensitive material must not reappear via diagnostics/exceptions/telemetry).
- D4 CADENCE rescope: ACCEPTED. Qualification: the joint protocol+timing test is its own evaluation, not an extension of module results; results described as statistical properties of tested traces, never human equivalence.
- D5 cross-module: ACCEPTED WITH RESERVATION — requires a shared run-state and failure-accounting contract covering the full lifecycle (state propagation, exposure, accounting, failure propagation, receipt accuracy, no false success declaration).

## CLEAN EXIT attack (new)
- 4A Ledger integrity ≠ inventory completeness — the fundamental weakness. Registration depends on every artifact passing an instrumented creation boundary.
- 4B Re-reading proves location-level absence through one interface, not irrecoverability (other persistence domains: temp, caches, FS metadata, logs, memory, swap/crash dumps, backups/snapshots, remote telemetry).
- 4C The unregistered-artifact scan shares the ledger's host-visibility assumptions → common-mode blind spots; two correlated mechanisms are not independent verification.
- 4D Receipts are scope-bound: a correct receipt for one path says nothing about copies in other destinations; deletion / content removal / metadata removal / copy elimination / verification must not collapse into one assertion.
- 4E Retention needs a separate AUTHORIZATION record per retained artifact, verifiably bound to the retained object — a hash proves identity, not permission.
- 4F Egress: split into two distinct claims (local artifact disposition; network-path consistency) that never inherit each other's pass. "No split-DNS" is stronger than the evidence.
- 4G Seeded-artifact test population must span persistence domains and distinguish five outcomes (discovered+removed / discovered+removal failed / not discovered / discovered but falsely reported absent / retained without authorization).
- CLEAN EXIT verdict: NOT VALIDATED. Strongest defensible claim: "Verified disposition of inventoried and independently discovered artifacts within explicitly tested persistence domains, with separately measured egress/DNS consistency."

## Systemic (new, integrated)
- A. Common-mode observability failure: all four modules consume the same instrumentation; one observability gap can yield four false successes. REQUIRED: an independent evidence-validation layer that does not consume the same instrumentation that generated the evidence.
- B. Failure precedence: immutable run-state model; a safety-boundary failure must never be overwritten by a later cleanup success. Module success ≠ run success.
- C. Evidence independence: distinguish primary observation / integrity evidence / independent verification / integration evidence.

## GPT build priority
1. Shared evidence + run-state contract → 2. TRIPWIRE enforcement validation → 3. CLEAN EXIT verification model → 4. TWINSTACK validation → 5. CADENCE validation → 6. Full integration testing.

## Closing line (GPT)
"The strongest contribution of this design may ultimately be its governed verification architecture, rather than any individual STEALTH module."

## TRANSDUCTION (house, cycle output → build input)
All named changes accepted into BUILD-SPEC-v2.md. Build order follows GPT priority with one house note: the run-state/evidence contract (priority 1) is built first as the suite foundation; module code follows TWINSTACK → TRIPWIRE → CLEAN EXIT → CADENCE (CADENCE still data-blocked on cover profiles). Everything staged, ship-OFF, governor-gated; no pilot is implied or authorized by this verdict.
