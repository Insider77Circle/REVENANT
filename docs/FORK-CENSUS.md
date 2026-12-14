# Fork census — the autonomous-offensive-framework ecosystem, counted

> **Defensive research only.** This page is a passive census of public GitHub data. The frameworks named here and the people running them are being studied — passively, from public signals — so we can build better defensive products to detect and block this class of tooling. That's what this research is for.

REVENANT's Scout reads this ecosystem daily. This page publishes the counts: who is proliferating autonomous offensive tooling, how fast, and what the forks are actually doing. A novel fork is a record, not a finding — most forks of popular offensive frameworks are bookmark copies. The census separates the copies from the work.

**Method.** Passive observation of public GitHub data only; no code is executed and no fork is contacted. "Census" is the Scout's own fork count for each upstream; upstream's reported `forks_count` can differ slightly and is noted in the underlying run logs. "Material change" means a known fork shows public signals of real modification (new pushes after dormancy, changed content), as opposed to a fresh unmodified copy. Confidence: moderate — public signals only, no code inspection in the daily pass.

## Latest census — 2026-12-14

| Upstream | Fork census | New forks | Material changes | Upstream stars |
|---|---|---|---|---|
| ARTEX (BaaRai/ARTEX) | 14,991 | 472 | 69 | 41,048 |
| Strix (usestrix/strix) | 9,789 | 38 | 2 | 80,392 |
| PentAGI (vxcontrol/pentagi) | 6,265 | 13 | 10 | 36,199 |
| HexStrike (0x4m4/hexstrike-ai) | 3,276 | 8 | 1 | 14,469 |
| **Total** | **34,321** | **531** | **82** | — |

## What forks actually do — a taxonomy

Four classes cover nearly everything the census sees:

1. **Bookmark copies.** The large majority: a fork taken and never touched — no pushes beyond the upstream snapshot, no description change, no signals of modification. Most of each day's hundreds of new ARTEX forks are this. They measure attention, not capability.
2. **Rebrands.** The tool renamed and re-presented, code essentially unchanged: KARTEX and ARTEX-AI appeared in the 2026-12-13 pass; the 2026-12-14 pass added ARTEX_verify_first, 4RT3X, and K1_ARTEX among others. EVIL-ARTEX is the limiting case — verified byte-identical to upstream on 2026-12-09, a branding play with no code delta at all.
3. **Guardrail-stripping.** Forks whose work is the removal of the original's safety constraints. This class is why REVENANT learns techniques from descriptions and reimplements them clean-room instead of importing fork code: the ecosystem being learned from includes forks built specifically to remove the original's guardrails, and importing their code is how a defensive tool silently absorbs them.
4. **Genuine continuation.** Real engineering on top of the base. The standing example is upstream itself: BaaRai/ARTEX is a continuation of the deleted Autumn-27 original — 2,717 commits, a v0.7.x line, and new surface such as a runner service — not a mirror. Continuations are the forks worth a defender's reading time, because they are where capability actually moves.

## Where REVENANT stands in this graph

REVENANT is a fork in this same ecosystem — the one studying it. In the Scout's 2026-12-08 baseline ranking, REVENANT was the **#3 most-starred ARTEX fork** (of 12,503 forks at that date). Basis, stated plainly: the ranking was computed by the Scout from GitHub API data — the star counts are GitHub's public records; the ordering is reproducible arithmetic, not a published leaderboard. As of 2026-12-14 the repository has 16 stars and 1 fork. Its visibility in a watched fork graph is deliberate: ARTEX was named in a CISA advisory (2026-12-01) and an FBI IC3 alert (2026-12-05), and a defensive-research fork that can be found is one that can be checked.

## Entries

*New entries are appended at the top of this section, one per census week, with the run date and the four counts that matter: census, new forks, material changes, and anything in the taxonomy that moved.*

### 2026-12-14

Census: ARTEX 14,991 · Strix 9,789 · PentAGI 6,265 · HexStrike 3,276 (34,321 total). Day's movement: 531 new forks, 82 material changes. ARTEX supplied most of both (472 new, 69 material) — the material-change count rose against 2026-12-13 (55 → 69) even as new-fork volume fell, i.e. a larger share of the day's activity was existing forks waking up and changing (wake-ups after 7–49 quiet days dominate the list) rather than fresh copies. Rebrand watch: ARTEX_verify_first, 4RT3X, K1_ARTEX among the day's new names.

### 2026-12-13

Census: ARTEX 14,537 · Strix 9,756 · PentAGI 6,255 · HexStrike 3,269 (33,817 total). Day's movement: 688 new forks, 74 material changes — ARTEX alone contributed 645 of the new forks, the bulk of them bookmark copies taken within hours of each other. Rebrand watch: KARTEX and ARTEX-AI both first seen this pass. Long-dormancy wake-ups in the Strix graph included forks returning after 120 and 150 quiet days.

---

*Source: GitHub Scout daily runs, 2026-12-13 and 2026-12-14 (passive observation of public GitHub data). The full run logs are the project's working records; this page is the published summary.*
