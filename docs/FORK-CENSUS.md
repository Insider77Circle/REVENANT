# Fork census — the autonomous-offensive-framework ecosystem, counted

> **Defensive research only.** This page is a passive census of public GitHub data. The frameworks named here and the people running them are being studied — passively, from public signals — so we can build better defensive products to detect and block this class of tooling. That's what this research is for.

REVENANT's Scout reads this ecosystem daily. This page publishes the counts: who is proliferating autonomous offensive tooling, how fast, and what the forks are actually doing. A novel fork is a record, not a finding — most forks of popular offensive frameworks are bookmark copies. The census separates the copies from the work.

**Method.** Passive observation of public GitHub data only; no code is executed and no fork is contacted. "Census" is the Scout's own fork count for each upstream; upstream's reported `forks_count` can differ slightly and is noted in the underlying run logs. "Material change" means a known fork shows public signals of real modification (new pushes after dormancy, changed content), as opposed to a fresh unmodified copy. Confidence: moderate — public signals only, no code inspection in the daily pass.

## Latest census — 2026-12-22

| Upstream | Fork census | New forks | Material changes | Upstream stars |
|---|---|---|---|---|
| ARTEX (BaaRai/ARTEX) | 18,001 | 378 | 55 | 49,373 |
| Strix (usestrix/strix) | 10,015 | 36 | 19 | 81,655 |
| PentAGI (vxcontrol/pentagi) | 6,393 | 17 | 5 | 36,724 |
| HexStrike (0x4m4/hexstrike-ai) | 3,580 | 26 | 2 | 16,344 |
| **Total** | **37,989** | **457** | **81** | — |

## What forks actually do — a taxonomy

Four classes cover nearly everything the census sees:

1. **Bookmark copies.** The large majority: a fork taken and never touched — no pushes beyond the upstream snapshot, no description change, no signals of modification. Most of each day's hundreds of new ARTEX forks are this. They measure attention, not capability.
2. **Rebrands.** The tool renamed and re-presented, code essentially unchanged: KARTEX and ARTEX-AI appeared in the 2026-12-13 pass; the 2026-12-14 pass added ARTEX_verify_first, 4RT3X, and K1_ARTEX among others. EVIL-ARTEX is the limiting case — verified byte-identical to upstream on 2026-12-09, a branding play with no code delta at all.
3. **Guardrail-stripping.** Forks whose work is the removal of the original's safety constraints. This class is why REVENANT learns techniques from descriptions and reimplements them clean-room instead of importing fork code: the ecosystem being learned from includes forks built specifically to remove the original's guardrails, and importing their code is how a defensive tool silently absorbs them.
4. **Genuine continuation.** Real engineering on top of the base. The standing example is upstream itself: BaaRai/ARTEX is a continuation of the deleted Autumn-27 original — 2,717 commits, a v0.7.x line, and new surface such as a runner service — not a mirror. Continuations are the forks worth a defender's reading time, because they are where capability actually moves.

## Where REVENANT stands in this graph

REVENANT is a fork in this same ecosystem — the one studying it. In the Scout's 2026-12-08 baseline ranking, REVENANT was the **#3 most-starred ARTEX fork** (of 12,503 forks at that date). Basis, stated plainly: the ranking was computed by the Scout from GitHub API data — the star counts are GitHub's public records; the ordering is reproducible arithmetic, not a published leaderboard. As of 2026-12-22 the repository has 17 stars and 1 fork. Its visibility in a watched fork graph is deliberate: ARTEX was named in a CISA advisory (2026-12-01) and an FBI IC3 alert (2026-12-05), and a defensive-research fork that can be found is one that can be checked.

## Entries

*New entries are appended at the top of this section, one per census week, with the run date and the four counts that matter: census, new forks, material changes, and anything in the taxonomy that moved.*

### 2026-12-22

Census: ARTEX 18,001 · Strix 10,015 · PentAGI 6,393 · HexStrike 3,580 (37,989 total). Day's movement: 457 new forks, 81 material changes. Strix crossed 10,000 in the census. Two cross-framework signatures: Gar07 touched all four frameworks in the same window — new PentAGI and HexStrike forks, plus ARTEX and Strix forks waking after 13 and 21 quiet days; and bimapopo345 woke across three — PentAGI after 137 quiet days, HexStrike after 211, with a fresh Strix fork pushed the same pass. Longest sleepers of the day: AshurZZ-51/strix and formixcode/strix-formix, both after 174 quiet days.

### 2026-12-21

Census: ARTEX 17,646 · Strix 9,986 · PentAGI 6,378 · HexStrike 3,559 (37,569 total). Day's movement: 518 new forks, 73 material changes — ARTEX supplied the bulk of both (425 new, 55 material). Two cross-framework reactivations: dejonck's PentAGI and Strix forks both woke after 219 quiet days, two minutes apart; motherhack3r's Strix fork woke after 276 quiet days — the longest sleeper of the pass — with their ARTEX fork also returning after 23. Same signature as the Sadekss3 wake on 2026-12-16: one operator, several frameworks, same window.

### 2026-12-20

Census: ARTEX 17,240 · Strix 9,953 · PentAGI 6,363 · HexStrike 3,524 (37,080 total). Day's movement: 377 new forks, 56 material changes. Long-dormancy wakes: Virtual0ps/hexstrike-ai returned after 408 quiet days and HK035/strix after 218 — the HexStrike graph's oldest sleeper so far.

### 2026-12-19

Census: ARTEX 16,968 · Strix 9,927 · PentAGI 6,354 · HexStrike 3,476 (36,725 total). Day's movement: 429 new forks, 42 material changes. Notable wake: nonameuserosint-hue/pentagi after 131 quiet days.

### 2026-12-18

Census: ARTEX 16,673 · Strix 9,906 · PentAGI 6,343 · HexStrike 3,407 (36,329 total). Day's movement: 494 new forks, 59 material changes. HexStrike's new-fork count jumped (106 of the day's 494) while its material changes stayed at 2 — copies, not work.

### 2026-12-17

Census: ARTEX 16,340 · Strix 9,884 · PentAGI 6,324 · HexStrike 3,302 (35,850 total). Day's movement: 569 new forks, 85 material changes — the highest material count of the week, again ARTEX-led (497 new, 62 material).

### 2026-12-16

Census: ARTEX 15,863 · Strix 9,843 · PentAGI 6,308 · HexStrike 3,294 (35,308 total). Day's movement: 534 new forks, 76 material changes. One operator, Sadekss3, woke across two frameworks in the same window — their PentAGI fork after 268 quiet days, their Strix fork after 272 — the kind of cross-framework reactivation the census exists to catch. Most ARTEX newcomers remain bookmark copies, though names like 0xRudee/ARTEXwithMODES and HarkjinDev/ARTEX-Lite suggest modification intent worth watching.

### 2026-12-15

Census: ARTEX 15,418 · Strix 9,817 · PentAGI 6,286 · HexStrike 3,284 (34,805 total). Day's movement: 505 new forks, 74 material changes — ARTEX again supplied the bulk of both (441 new, 57 material). No new rebrand names flagged this pass.

### 2026-12-14

Census: ARTEX 14,991 · Strix 9,789 · PentAGI 6,265 · HexStrike 3,276 (34,321 total). Day's movement: 531 new forks, 82 material changes. ARTEX supplied most of both (472 new, 69 material) — the material-change count rose against 2026-12-13 (55 → 69) even as new-fork volume fell, i.e. a larger share of the day's activity was existing forks waking up and changing (wake-ups after 7–49 quiet days dominate the list) rather than fresh copies. Rebrand watch: ARTEX_verify_first, 4RT3X, K1_ARTEX among the day's new names.

### 2026-12-13

Census: ARTEX 14,537 · Strix 9,756 · PentAGI 6,255 · HexStrike 3,269 (33,817 total). Day's movement: 688 new forks, 74 material changes — ARTEX alone contributed 645 of the new forks, the bulk of them bookmark copies taken within hours of each other. Rebrand watch: KARTEX and ARTEX-AI both first seen this pass. Long-dormancy wake-ups in the Strix graph included forks returning after 120 and 150 quiet days.

---

*Source: GitHub Scout daily runs, 2026-12-13 through 2026-12-21 (passive observation of public GitHub data). The full run logs are the project's working records; this page is the published summary.*
