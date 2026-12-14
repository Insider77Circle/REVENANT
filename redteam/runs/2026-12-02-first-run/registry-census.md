# Registry status census — BO-4

Build Order BO-2026-12-02-redteam-first, item BO-4 · executed 2026-12-14.

File counted: `macr/registry/techniques.jsonl` in the overlay workspace
(`~/workspace/artex-macr/`) — the MACR overlay registry, read-only; the
registry was not modified.

## Counts

- **Total records read: 96**
- Per `status` value:
  - `candidate`: **96**
  - `staged`: 0
  - `benchmarked`: 0
  - `adopted`: 0
  - `rejected`: 0
- Records with non-null `module`: **0**
- Records with non-null `benchmark`: **0**

Cross-checks: the per-status counts sum to the total (96 = 96), and the
total equals the file's line count (96 lines, one JSON record per line)
— the expected 96/96. No discrepancy.

## Method (so the count is reproducible)

Full manual read of the file in three passes over the document viewer
(lines 1–46, 47–96, and an overlap cross-check of lines 93–96), tallying
each record's `status`, `module`, and `benchmark` fields as read. Every
record in the file ends `"status": "candidate", "module": null,
"benchmark": null`; the final record is `tech-massive-bundled-skill-library`.
BO-4 permits a manual procedure in place of a script; the method is
stated here so anyone can reproduce the count by re-reading the file.

## Reading of the result

The census substantiates finding RT-2026-005: the overlay registry has
never moved a single record past `candidate` — no record carries a
benchmark result or a module binding. That is the registry half of "the
loop has never completed a turn": promotion requires benchmark evidence
and a governor decision, and neither has ever been recorded here.
