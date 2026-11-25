# REVENANT Loop C - what exists, what's missing (drafting)

Handoff for a builder agent. Verified on `/home/kali/ARTEX/REVENANT` (Go 1.26.11), 2026-11-25.

## 0. Context in one paragraph

ARTEX learns only inside a task (Loop A) and across tasks in shadow mode (Loop B). Loop C - improving the harness itself - was left as a written contract in `RSI.md` and never implemented. The `Insider77Circle/REVENANT` repo claims to implement it, but at `ee0e776` it contains **four documentation commits only** (README, Loop D spec, passive-intel spec, images). No Go code, no registry, no governor. The Loop C runtime described here was written from scratch against the `RSI.md` contract and is wired into the ARTEX server.

Status: **intake + memory + adoption gate are built and tested. Drafting (turning knowledge into skills) is NOT built.** Nothing ARTEX does at runtime has changed yet.

## 1. What was built

All under `loopc/` (part of the parent module `github.com/Autumn-27/artex`):

| Package | Purpose | Key API |
|---|---|---|
| `loopc/capsule` | Append-only, hash-chained registry of learned techniques | `Open(path)`, `New(kind,title,behavior,source,confidence,evidence)`, `Registry.Append/Records/Find/Verify` |
| `loopc/scout` | Structural diff of a pinned baseline vs a fork | `Diff(baseline,fork) Result`, `Classify(path)` |
| `loopc/bench` | Paired baseline/candidate comparison with per-module attribution | `Compare(baseline,candidate,tolerance) (Result,error)` |
| `loopc/governor` | Adoption gate; hash-chained receipts | `New(config,ledgerPath)`, `Gate.Review(proposal,evidence,approval) (Receipt,error)`, `VerifyLedger` |
| `loopc/ingest` | Turn a source into an artifact manifest | `Source` interface `{ID(); Fetch(ctx,limits)}`, `DirSource`, `GitHubSource`, `BuildArtifact` |
| `loopc/extract` | Turn artifacts into reference units | `Extractor` interface, `Structural{}` |
| `loopc/knowledge` | Persist units, reject near-duplicates | `Open(path)`, `Store.Append(units) (added,dupes,err)`, `Units`, `Find` |
| `loopc/cmd/revenant` | CLI (registry/scout/bench/governor) | `go run ./loopc/cmd/revenant ...` |

Server wiring:

| File | Contents |
|---|---|
| `server/loopc.go` | 7 HTTP handlers, lazy runtime init, env config, `resolveUnder` path confinement |
| `server/loopc_ingest.go` | 3 ingest handlers, in-memory job board, single concurrent job |
| `server/loopc_test.go` | 7 handler tests |
| `server/loopc_ingest_test.go` | 4 ingest tests (dir + GitHub + flag gate + path escape) |

`server/server.go` has exactly one added line: `s.registerLoopCRoutes(mux)` after `registerSideRoutes(mux)`.
## 2. HTTP surface

All routes sit under the existing JWT-protected `/api` mux.

| Method | Path | Behaviour |
|---|---|---|
| GET | `/api/loopc/status` | flag, data dir, counts, round, remaining budget |
| GET | `/api/loopc/capsules` | registry records |
| POST | `/api/loopc/capsules` | append candidate; 409 on duplicate |
| GET | `/api/loopc/receipts` | adoption ledger |
| POST | `/api/loopc/review` | governor decision -> receipt |
| POST | `/api/loopc/scout` | baseline/fork diff, confined to scout root |
| GET | `/api/loopc/verify` | recompute both chains; 409 on tamper |
| POST | `/api/loopc/ingest` | `{kind:"dir",root}` or `{kind:"github",repo,commit}` |
| GET | `/api/loopc/jobs/{id}` | job status/counters |
| GET | `/api/loopc/units` | stored units |

### Environment

| Var | Default | Meaning |
|---|---|---|
| `ARTEX_LOOPC` | off | master flag for review; off => every review rejected and recorded |
| `ARTEX_LOOPC_DIR` | `<BaseDir>/loopc` | `registry.jsonl`, `receipts.jsonl`, `units.jsonl` |
| `ARTEX_LOOPC_MAX_EDITS` | 3 | round-0 budget; halves per round, floor 1 |
| `ARTEX_LOOPC_ROUND` | 0 | annealing round |
| `ARTEX_LOOPC_OWNER` | unset | if set, `/review` rejects a mismatched approver |
| `ARTEX_LOOPC_SCOUT_ROOT` | unset | path confinement for dir ingest + scout |
| `ARTEX_LOOPC_INGEST` | off | enables `kind:"github"` |
| `ARTEX_LOOPC_CODELOAD` | codeload.github.com | base URL override (tests) |

---

## 3. Invariants enforced (RSI.md) - do not weaken

1. Benchmarks adopt; live tasks may only propose. `Review` requires a `bench.Result`.
2. Owner approval per adoption; approver must differ from proposer.
3. Immutable surfaces: gates, auth, scope, interception, prompt tails, egress. Editable only: prompt body, skill markdown, tool descriptions.
4. Rollback reference mandatory on every proposal.
5. Flag off by default; checked per review.
6. Bounded, annealed edit budget.
7. Per-module attribution; any regression refuses adoption.
8. No self-approval; registry refuses `status=adopted`; receipts are append-only.

Ingest-specific controls:

- local dirs confined to the scout root; **symlinks skipped, never followed**
- secret sweep before anything is stored (AWS/GitHub/OpenAI key shapes, private-key headers, `api_key|secret|password|token = ...`) -> excerpt `[redacted]`, text withheld
- GitHub: full 40-hex SHA only, host allowlist, no cross-host redirects, 64 MB download cap, 32 MB / 2000 files / 1 MB per file, zip-slip rejection, only regular-file tar entries, SPDX licence captured from `LICENSE`/`COPYING`
---

## 4. Verification (run these)

```bash
cd /home/kali/ARTEX/REVENANT

go build ./...                               # whole repo, cached: ~10 s
go test ./loopc/... -count=1                 # 46 tests
go test ./server/ -run TestLoopC -count=1    # 11 tests
go vet ./loopc/...

# manual pipeline (no network, no LLM)
go run ./loopc/cmd/revenant registry add --registry /tmp/r.jsonl \
  --kind technique --title t --behavior b --repo x/y --commit abc
go run ./loopc/cmd/revenant registry verify --registry /tmp/r.jsonl
```

Expected: `BUILD_OK`, `46`, `11`.

**Not verified:** never fetched a real GitHub archive (tests use a local fixture server); never ran an LLM; never adopted anything with real benchmark evidence.

Git state: `M server/server.go`, untracked `loopc/`, `server/loopc.go`, `server/loopc_ingest.go`, `server/loopc_ingest_test.go`, `server/loopc_test.go`. Nothing committed.

---

## 5. The missing piece: DRAFTING

Today a unit says *"this file has these headings and functions"*. Drafting must turn units into a **candidate skill** that a human can review and a benchmark can test.

### 5.1 Output contract (must match ARTEX's parser)

ARTEX loads skills with `github.com/Autumn-27/norma/skill` and validates them with `verifySkillFile`; the frontmatter is strictly:

```markdown
---
name: <slug>
description: Invoke this skill when <trigger>.
---

# <Title>

## When to use
## Preconditions
## Procedure
## Verification
## Boundaries and prohibitions
## References
```

Rules learned from `server/skill_frontmatter_test.go`:

- `description` is a single line; a bare `:` or `#` breaks the parser unless quoted - quote defensively (single quotes, doubled internal quotes).
- `mcps:` is optional; only reference MCPs that exist.
- Body should carry provenance (repo, commit, path, licence, fetched date) under **References**, never in frontmatter (extra keys are not part of the contract).

Write to **`skills/_staged/<slug>/SKILL.md`** plus `draft.json`:

```json
{
  "id": "draft-<hash>",
  "slug": "...",
  "unit_ids": ["..."],
  "sources": [{"repo":"...","commit":"...","path":"...","license":"MIT"}],
  "checks": [{"name":"license","ok":true,"detail":"MIT"}],
  "status": "staged",
  "created_at": "..."
}
```

Never write `skills/<slug>/`. Promotion is a separate, governor-gated step.### 5.2 Proposed package `loopc/build`

```go
type Draft struct {
    ID, Slug, Title, Description, Body string
    UnitIDs  []string
    Sources  []SourceRef
    Checks   []Check
}

type Check struct { Name string; OK bool; Detail string }

type Builder interface {
    Name() string
    Build(ctx context.Context, units []extract.Unit) (Draft, error)
}

type Template struct{}   // deterministic, Phase 3
// type LLM struct{...}  // Phase 4
```

`Template` fills sections from unit titles/headings/symbols. It is expected to be thin - it exists to prove the plumbing and the checks, not to produce great prose.

### 5.3 Checks (fail closed, every draft)

| Check | Rule |
|---|---|
| slug | `^[a-z0-9][a-z0-9-]{1,63}$`, not an existing skill name, no path separators |
| description | single line, <= 200 chars, YAML-safe, non-empty |
| frontmatter | parses with `skill.LoadDir`-equivalent; name matches directory |
| sections | all six headings present, Procedure non-empty |
| code blocks | none, or <= 10 lines total (clean-room guard) |
| n-gram overlap | 8-word shingles vs source text below 20 % |
| secrets | reuse `ingest` patterns; any hit blocks the draft |
| licence | `unknown` blocks; `copyleft` allows behaviour-only text (policy decision) |
| size | SKILL.md <= 20 KB, reference body <= 8 KB |
| provenance | every source referenced, with commit + licence |

**Important design problem to solve first:** clean-room overlap needs the *source text*, but units deliberately don't store it (`Artifact.Text` is transient). Two options:

- **(a) Draft inside the ingest job** while text is in memory (recommended). Add a `draft: true` option to `/api/loopc/ingest`; the job extracts -> drafts -> checks.
- (b) Persist normalised text in a local cache directory. More storage, more leak surface; only if drafting must run after the fact.### 5.4 Endpoints to add

| Method | Path | Notes |
|---|---|---|
| POST | `/api/loopc/drafts` | `{unit_ids, title, slug?}` or `{job_id}`; returns draft + checks |
| GET | `/api/loopc/drafts` | list staged drafts (id, slug, status, checks) |
| GET | `/api/loopc/drafts/{id}` | full SKILL.md + draft.json |
| DELETE | `/api/loopc/drafts/{id}` | staged only; never touches `skills/` |
| POST | `/api/loopc/drafts/{id}/promote` | Phase 5: governor-gated move into `skills/` |

### 5.5 Tests required

- valid draft: written to `skills/_staged/<slug>/`, all checks pass, file parses
- rejects: bad slug, duplicate name, missing section, oversized code block, high n-gram overlap, secret in body, `license=unknown`
- traversal: slug `../../etc` cannot escape `_staged`
- determinism: same units => byte-identical SKILL.md (no timestamps in the body)
- promotion refused without benchmark evidence / owner approval (Phase 5)
- endpoint tests via `httptest`, no filesystem outside temp dirs

### 5.6 Acceptance criteria

1. `go build ./...` and `go test ./loopc/... ./server/ -run 'LoopC|Draft'` pass.
2. Given three real units from an ingested repo, one command produces a staged skill whose frontmatter loads through the same parser ARTEX uses.
3. A deliberately copy-pasted draft is rejected by the overlap check.
4. No file outside `skills/_staged/` is created or modified.
5. `git status` shows only expected additions.

---

## 6. Known gaps beyond drafting

| Gap | Impact | Notes |
|---|---|---|
| **No mutex in `loopcRuntime`** | two concurrent appends/reviews can compute the same `prev_hash` and break the chain | add `sync.Mutex` held across registry append + review; add a concurrent test |
| **No benchmark runner** | adoption is impossible: `bench.Compare` only compares supplied numbers | needs an adapter that runs held-out ARTEX tasks baseline vs candidate |
| **Licence recorded, not enforced** | a copyleft or unknown source can still produce units | enforce at drafting/checks |
| **No LLM extractor** | units are structural only (confidence <= 0.4) | Phase 4; needs profile + budget; must fall back to structural |
| **Live GitHub never exercised** | allowlist/TLS path unproven | one real fetch of a small public repo |
| **JSONL stores are O(n) per call** | slow at tens of thousands of records | index by id or move to Postgres later |
| **No UI** | drafts reviewed via API only | optional; the typed client exists but lacks these routes |
---

## 7. Decisions the builder must ask for

1. **Licence policy** - block copyleft drafting entirely, or allow behaviour-only text with attribution? (current default: recorded, unenforced)
2. **LLM profile and budget** for drafting/extraction - or ship deterministic first?
3. **Draft location** - `skills/_staged/` inside the repo (recommended, git-visible) or an external store?
4. **Draft inside the ingest job (a)** vs a separate pass with cached text (b) - affects the clean-room check.
5. **Promotion mechanics** - a git commit made by the server, or a human merges a staged branch? (governor receipt required either way)

---

## 8. Reading order for a fresh agent

1. `RSI.md` - the contract (8 invariants, 68 lines)
2. `loopc/SPEC-TRACE.md` - invariant -> code -> test mapping
3. `loopc/INTEGRATION.md` - routes, env, operator flow
4. `loopc/INGEST.md` - artifact rules, unit schema, GitHub controls
5. `server/skill_frontmatter_test.go` + `skills/api-recon/SKILL.md` - the skill format a draft must satisfy
6. `loopc/capsule/capsule.go`, `loopc/governor/gate.go` - the two types that must not be weakened