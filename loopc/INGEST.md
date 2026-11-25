# Ingestion (Phase 1) - outside material into reference units

This is the intake half of Loop C: it turns an external source into
provenance-tracked reference units that later phases can draft into skills.
Phase 1 is deliberately **local-only**: no network fetch, no LLM, no execution.

## Flow

```
POST /api/loopc/ingest  {name, root}
        │
        ├─ resolveUnder(ARTEX_LOOPC_SCOUT_ROOT, root)   → 403 if outside
        ├─ ingest.DirSource.Fetch                       → artifact manifest
        │     hash, size, language, kind, excerpt (no bodies)
        ├─ extract.Structural.Extract                   → technique units
        │     headings + symbols only, never body text
        └─ knowledge.Store.Append                       → novelty gate
              exact id and Jaccard >= 0.8 are skipped
```

A job runs in the background; `POST` returns `202` with a job id and
`GET /api/loopc/jobs/{id}` reports `queued|running|done|failed`, file/unit
counts, additions and duplicates. One job at a time (409 while busy).

## Artifact rules

- Directories: `.git`, dot-directories, `node_modules`, `vendor`, `dist`, `out` skipped
- Files over 1 MB skipped; over 2000 files or 32 MB the walk stops cleanly (`fs.SkipAll`)
- Binary detection by NUL byte in the first 4 KB -> skipped
- **Secret sweep** before anything is kept: AWS keys, GitHub tokens, `sk-`, private-key
  headers, `api_key|secret|password|token = ...`. A hit blanks the transient text and
  sets the excerpt to `[redacted]`.
- Excerpts are the first non-empty line, capped at 200 chars
- `Artifact.Text` is process-local (`json:"-"`) and is never written to disk

## Units

A unit is structural reference, not a claim about behaviour:

```json
{
  "id": "<sha256(source|path|title)[:16]>",
  "source": "fixture",
  "title": "Recon",
  "behavior": "skill reference in skills/recon/SKILL.md: 2 heading(s), 1 symbol(s).",
  "category": "skill",
  "artifacts": ["skills/recon/SKILL.md"],
  "headings": ["Recon", "Steps"],
  "symbols": ["Alpha"],
  "confidence": 0.4,
  "extracted_by": "structural"
}
```

Confidence is capped at 0.4 on purpose: structural extraction proves that material
exists and what it is titled, not what it does. Semantic value arrives with the
LLM extractor in Phase 4.

## Endpoints

| Method | Path | Notes |
|---|---|---|
| POST | `/api/loopc/ingest` | `{name, root}`; root must be under the scout root |
| GET | `/api/loopc/jobs/{id}` | job status and counters |
| GET | `/api/loopc/units` | stored reference units |

## Storage

`ARTEX_LOOPC_DIR/units.jsonl` (default `<BaseDir>/loopc/units.jsonl`), append-only.
Deduplication happens at append time, so re-ingesting a source is a no-op.

## Tests

```bash
go test ./loopc/ingest ./loopc/extract ./loopc/knowledge -count=1
go test ./server/ -run TestLoopCIngest -count=1
```

Covered: manifest + sorting + binary skip + secret redaction, limit handling,
heading/symbol extraction, no body leakage, determinism, exact and near-duplicate
rejection, persistence across reopen, endpoint job lifecycle, path confinement.

## GitHub ingestion (Phase 2)

```json
POST /api/loopc/ingest
{"kind":"github", "repo":"owner/name", "commit":"<40-char sha>"}
```

- **Network is opt-in**: requires `ARTEX_LOOPC_INGEST=on`; otherwise 403.
- **Pinned commit only**: a full 40-hex SHA. Branches and tags are refused so a
  source can never drift under the registry.
- **Host allowlist**: `codeload.github.com` only. `ARTEX_LOOPC_CODELOAD` overrides
  the base URL for tests; a non-allowlisted host is refused before any request.
- **Redirects** may not leave the allowlisted host; 30 s timeout.
- **Caps**: 64 MB download, 32 MB unpacked, 1 MB per file, 2000 files.
- **Archive safety**: only regular files are read. Entries containing `..`, an
  absolute path, a drive letter, a backslash or an empty segment abort the ingest.
  Symlink/hardlink/device entries are skipped, never followed.
- **License capture**: a `LICENSE`/`COPYING` file is read and mapped to an SPDX id
  (MIT, Apache-2.0, GPL-2.0/3.0, AGPL-3.0, BSD-3-Clause, MPL-2.0, Unlicense).
  Otherwise `unknown`, which blocks drafting in Phase 3.
- The archive's `repo-sha/` prefix is stripped, so artifact paths match the repo.

Tests (fixture tarballs, no live network): pinned-commit fetch + license,
missing SHA, non-allowlisted host, zip-slip rejection, symlink entries skipped,
oversize archive refused, filename and token fixtures for path confinement.
## Next phases

| Phase | Adds |
|---|---|
| 2 | GitHub tarball fetch at a pinned commit, license capture, zip-slip defenses |
| 3 | `build` package: SKILL.md drafts in `<ARTEX_LOOPC_DIR>/staged/<slug>/` with clean-room checks (never `skills/`, which the loader would pick up) |
| 4 | LLM extractor with strict JSON schema and fallback to structural |
| 5 | Promotion through the governor, with benchmark evidence |