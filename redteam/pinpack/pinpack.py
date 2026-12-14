#!/usr/bin/env python3
"""REVENANT Loop C pin-pack generator — ARTEX RED TEAM module tooling.

Implements the pin discipline of redteam/MODULE.md section 3 and Build
Order BO-2026-12-02-redteam-first item BO-2: before any Mode 2 ledger
audit, the state under review is pinned — repo commit, registry chain
head, receipts chain head, and the snapshot time of every file read.

The tool reads a Loop C data directory (the directory holding
registry.jsonl, receipts.jsonl, units.jsonl in a deployment) and emits a
machine-readable pin pack (JSON). It verifies both hash chains itself,
replicating the seal format of the Go writers:

  * registry chain — loopc/capsule.Capsule (capsule.go Seal/Verify)
  * receipts chain — loopc/governor.Receipt (gate.go Seal/VerifyLedger)

A record's hash is SHA-256 over the Go encoding/json marshaling of the
record with its hash field emptied, fields in struct order, omitempty
honored. This module re-implements that marshaling exactly (field order,
omitempty, Go string escaping, Go float formatting) — it does not shell
out to the Go runtime and it executes nothing from the tree it pins.

FAIL-CLOSED (MODULE.md rule 5): any missing ledger, unparsable line,
prev_hash break, or hash mismatch makes the pack UNPINNED, with the
failure as the pack's headline. An UNPINNED pack carries no usable chain
head. The tool never repairs, truncates, or reformats a ledger; ledgers
are evidence and are read, never written.

Stdlib only. Exit codes: 0 = pack PINNED (build) / pack matches (verify);
1 = UNPINNED or mismatch; 2 = usage error / refusal.
"""

import argparse
import hashlib
import json
import math
import os
import re
import sys
from datetime import datetime, timezone

PACK_VERSION = 1
LEDGERS = ("registry.jsonl", "receipts.jsonl", "units.jsonl")
CHAINED = {"registry.jsonl": "capsule", "receipts.jsonl": "receipt"}
FULL_SHA = re.compile(r"^[0-9a-f]{40}$")


class PinError(Exception):
    """A refusal: the pack cannot be built as asked."""


class ChainError(Exception):
    """A chain failed verification; the pack must fail closed."""


def _now():
    return datetime.now(timezone.utc).isoformat(timespec="seconds")


# ------------------------------------------------------- Go JSON encoding
# The Go writers seal records with encoding/json. To verify a seal from
# Python the bytes must match Go's exactly: struct field order, omitempty,
# HTML-safe string escaping, and Go's float64 formatting.

def go_escape(s):
    """Escape a string the way Go's encoding/json does (HTML-safe form)."""
    out = []
    for ch in s:
        o = ord(ch)
        if ch == '"':
            out.append('\\"')
        elif ch == "\\":
            out.append("\\\\")
        elif ch == "\n":
            out.append("\\n")
        elif ch == "\r":
            out.append("\\r")
        elif ch == "\t":
            out.append("\\t")
        elif ch == "<":
            out.append("\\u003c")
        elif ch == ">":
            out.append("\\u003e")
        elif ch == "&":
            out.append("\\u0026")
        elif o == 0x2028:
            out.append("\\u2028")
        elif o == 0x2029:
            out.append("\\u2029")
        elif o < 0x20:
            out.append("\\u%04x" % o)
        else:
            out.append(ch)
    return "".join(out)


def _expand_decimal(r):
    """Expand a Python repr like '1e+16' or '1.5e-05' to plain decimal."""
    from decimal import Decimal
    return format(Decimal(r), "f")


def go_float(v):
    """Format a float64 the way Go's encoding/json does.

    Shortest round-trip digits (as Python's repr), rendered in plain
    decimal form for 1e-6 <= |v| < 1e21 and in Go's exponent form
    outside that range (exponent without a leading zero, sign always
    present)."""
    f = float(v)
    if f == 0:
        return "-0" if math.copysign(1.0, f) < 0 else "0"
    r = repr(f)
    if 1e-6 <= abs(f) < 1e21:
        if "e" in r or "E" in r:
            return _expand_decimal(r)
        if r.endswith(".0"):
            r = r[:-2]
        return r
    if "e" in r or "E" in r:
        mant, exp = re.split("[eE]", r)
        e = int(exp)
        if mant.endswith(".0"):
            mant = mant[:-2]
        return "%se%s%d" % (mant, "+" if e >= 0 else "-", abs(e))
    return r


def go_number(v):
    if isinstance(v, bool):
        raise ChainError("boolean where a number belongs")
    if isinstance(v, int):
        return str(v)
    if isinstance(v, float):
        return go_float(v)
    raise ChainError("non-numeric confidence value: %r" % (v,))


def _jstr(s):
    if not isinstance(s, str):
        raise ChainError("non-string field value: %r" % (s,))
    return '"' + go_escape(s) + '"'


def _jstr_list(xs):
    if not isinstance(xs, list):
        raise ChainError("non-list field value: %r" % (xs,))
    return "[" + ",".join(_jstr(x) for x in xs) + "]"


def capsule_signing_bytes(rec):
    """Go marshaling of a capsule.Capsule with Hash emptied.

    Field order and omitempty follow loopc/capsule/capsule.go:
    id, kind, title, behavior, source{repo, url?, commit, path?,
    observed_at?}, confidence, status, evidence?, created_at,
    prev_hash, hash."""
    src = rec.get("source") or {}
    if not isinstance(src, dict):
        raise ChainError("capsule source is not an object")
    sp = ['"repo":' + _jstr(src.get("repo", ""))]
    if src.get("url"):
        sp.append('"url":' + _jstr(src["url"]))
    sp.append('"commit":' + _jstr(src.get("commit", "")))
    if src.get("path"):
        sp.append('"path":' + _jstr(src["path"]))
    if src.get("observed_at"):
        sp.append('"observed_at":' + _jstr(src["observed_at"]))
    parts = [
        '"id":' + _jstr(rec.get("id", "")),
        '"kind":' + _jstr(rec.get("kind", "")),
        '"title":' + _jstr(rec.get("title", "")),
        '"behavior":' + _jstr(rec.get("behavior", "")),
        '"source":{' + ",".join(sp) + "}",
        '"confidence":' + go_number(rec.get("confidence", 0)),
        '"status":' + _jstr(rec.get("status", "")),
    ]
    if rec.get("evidence"):
        parts.append('"evidence":' + _jstr_list(rec["evidence"]))
    parts.append('"created_at":' + _jstr(rec.get("created_at", "")))
    parts.append('"prev_hash":' + _jstr(rec.get("prev_hash", "")))
    parts.append('"hash":""')
    return ("{" + ",".join(parts) + "}").encode("utf-8")


def receipt_signing_bytes(rec):
    """Go marshaling of a governor.Receipt with Hash emptied.

    Field order and omitempty follow loopc/governor/gate.go:
    id, proposal_id, capsule_id, capsule_hash, decision, surface?,
    reasons?, benchmark_id?, approved_by?, rollback_ref?, at,
    prev_hash, hash."""
    parts = [
        '"id":' + _jstr(rec.get("id", "")),
        '"proposal_id":' + _jstr(rec.get("proposal_id", "")),
        '"capsule_id":' + _jstr(rec.get("capsule_id", "")),
        '"capsule_hash":' + _jstr(rec.get("capsule_hash", "")),
        '"decision":' + _jstr(rec.get("decision", "")),
    ]
    if rec.get("surface"):
        parts.append('"surface":' + _jstr(rec["surface"]))
    if rec.get("reasons"):
        parts.append('"reasons":' + _jstr_list(rec["reasons"]))
    if rec.get("benchmark_id"):
        parts.append('"benchmark_id":' + _jstr(rec["benchmark_id"]))
    if rec.get("approved_by"):
        parts.append('"approved_by":' + _jstr(rec["approved_by"]))
    if rec.get("rollback_ref"):
        parts.append('"rollback_ref":' + _jstr(rec["rollback_ref"]))
    parts.append('"at":' + _jstr(rec.get("at", "")))
    parts.append('"prev_hash":' + _jstr(rec.get("prev_hash", "")))
    parts.append('"hash":""')
    return ("{" + ",".join(parts) + "}").encode("utf-8")


SIGNING = {"capsule": capsule_signing_bytes, "receipt": receipt_signing_bytes}


# ------------------------------------------------------------ chain check

def read_records(path):
    """Parse a JSONL ledger. Any bad line is a ChainError (fail closed),
    matching the Go readers, which refuse the whole file on one bad line."""
    records = []
    with open(path, "r", encoding="utf-8") as f:
        for i, line in enumerate(f):
            if not line.strip():
                continue
            try:
                records.append(json.loads(line))
            except json.JSONDecodeError as e:
                raise ChainError("line %d: invalid JSON: %s" % (i + 1, e))
    return records


def verify_chain(path, kind):
    """Walk one chain exactly as the Go Verify does: each record's
    prev_hash must equal the previous record's hash, and each record's
    hash must recompute from its signing bytes. Returns
    (record_count, head_hash). Raises ChainError on any break."""
    records = read_records(path)
    sign = SIGNING[kind]
    prev = ""
    for i, rec in enumerate(records):
        if not isinstance(rec, dict):
            raise ChainError("record %d: not a JSON object" % (i + 1))
        if rec.get("prev_hash", "") != prev:
            raise ChainError("record %d: prev_hash mismatch" % (i + 1))
        digest = hashlib.sha256(sign(rec)).hexdigest()
        if digest != rec.get("hash", ""):
            raise ChainError("record %d: hash mismatch (tampered)" % (i + 1))
        prev = rec["hash"]
    return len(records), prev


def file_snapshot(path):
    """Presence + byte count + whole-file SHA-256 + mtime (the snapshot
    time for this read) for one evidence file."""
    if not os.path.exists(path):
        return {"present": False, "bytes": None, "sha256": None,
                "snapshot_mtime": None}
    h = hashlib.sha256()
    size = 0
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(65536), b""):
            h.update(chunk)
            size += len(chunk)
    mtime = datetime.fromtimestamp(
        os.path.getmtime(path), timezone.utc).isoformat(timespec="seconds")
    return {"present": True, "bytes": size, "sha256": h.hexdigest(),
            "snapshot_mtime": mtime}


# ------------------------------------------------------------------- pack

def build_pack(data_dir, repo_commit, repo_source):
    """Assemble a pin pack. Never raises for missing/broken state: that
    state IS the pack (UNPINNED, failure as headline). Raises PinError
    only for a malformed request (e.g. a commit that is not a SHA)."""
    if repo_commit and not FULL_SHA.match(repo_commit):
        raise PinError(
            "repo commit %r is not a full 40-hex SHA — a pin names the "
            "exact commit or says UNPINNED; it never approximates"
            % (repo_commit,))
    generated = _now()
    files = []
    chains = {}
    failures = []
    for name in LEDGERS:
        path = os.path.join(data_dir, name)
        snap = file_snapshot(path)
        files.append(dict({"name": name, "path": path}, **snap))
        kind = CHAINED.get(name)
        if kind is None:
            continue  # units.jsonl carries no chain head in the pin spec
        entry = {"file": name, "present": snap["present"], "records": None,
                 "head": None, "verified": False, "detail": ""}
        if not snap["present"]:
            entry["detail"] = "absent from data dir %s" % (data_dir,)
            failures.append("%s: %s" % (name, entry["detail"]))
        else:
            try:
                count, head = verify_chain(path, kind)
                entry["records"] = count
                entry["head"] = head or None
                if count == 0:
                    entry["detail"] = "ledger is empty — no chain head exists"
                    failures.append("%s: %s" % (name, entry["detail"]))
                else:
                    entry["verified"] = True
                    entry["detail"] = "chain verified: %d records" % count
            except ChainError as e:
                entry["detail"] = "chain verification FAILED: %s" % (e,)
                failures.append("%s: %s" % (name, entry["detail"]))
            except OSError as e:
                entry["detail"] = "unreadable: %s" % (e,)
                failures.append("%s: %s" % (name, entry["detail"]))
        chains[name] = entry
    if not repo_commit:
        failures.insert(0, "repo commit not supplied")
    pinned = not failures
    if pinned:
        headline = ("PINNED — repo commit and both chain heads verified "
                    "first-hand from the data dir.")
    else:
        headline = "UNPINNED — " + "; ".join(failures) + "."
    return {
        "pack_version": PACK_VERSION,
        "generated_at": generated,
        "generator": "redteam/pinpack/pinpack.py",
        "repo": {"commit": repo_commit, "source": repo_source},
        "data_dir": data_dir,
        "status": "PINNED" if pinned else "UNPINNED",
        "headline": headline,
        "chains": chains,
        "files": files,
        "notes": [
            "units.jsonl carries no chain head in the MODULE.md section 3 "
            "pin (commit + registry head + receipts head); its presence, "
            "byte count, whole-file SHA-256 and snapshot time are recorded "
            "under files[].",
            "Chain verification replicates the Go seals in "
            "loopc/capsule/capsule.go and loopc/governor/gate.go; see "
            "redteam/pinpack/README.md for the format and its limits.",
        ],
    }


def print_summary(pack, stream=sys.stdout):
    print("PIN PACK — %s" % pack["status"], file=stream)
    print("generated: %s" % pack["generated_at"], file=stream)
    print("repo commit: %s (%s)" % (pack["repo"]["commit"],
                                     pack["repo"]["source"]), file=stream)
    print("data dir: %s" % pack["data_dir"], file=stream)
    for name, entry in pack["chains"].items():
        print("chain %s: %s" % (name, entry["detail"]), file=stream)
        if entry["head"]:
            print("  head: %s" % entry["head"], file=stream)
    for f in pack["files"]:
        if f["present"]:
            print("file %s: present, %d bytes, sha256 %s, mtime %s"
                  % (f["name"], f["bytes"], f["sha256"],
                     f["snapshot_mtime"]), file=stream)
        else:
            print("file %s: ABSENT (path %s)" % (f["name"], f["path"]),
                  file=stream)
    print("headline: %s" % pack["headline"], file=stream)


def cmd_build(args):
    pack = build_pack(args.data_dir, args.repo_commit, args.repo_source)
    text = json.dumps(pack, indent=2, ensure_ascii=False) + "\n"
    if args.out:
        with open(args.out, "w", encoding="utf-8") as f:
            f.write(text)
    else:
        sys.stdout.write(text)
    print_summary(pack, stream=sys.stderr)
    return 0 if pack["status"] == "PINNED" else 1


def cmd_verify(args):
    with open(args.pack, "r", encoding="utf-8") as f:
        pack = json.load(f)
    fresh = build_pack(args.data_dir, pack["repo"]["commit"],
                       pack["repo"]["source"])
    ok = fresh["status"] == "PINNED" and pack["status"] == "PINNED"
    for name in CHAINED:
        if fresh["chains"][name]["head"] != pack["chains"][name]["head"]:
            ok = False
    print("pack status: %s; current state: %s"
          % (pack["status"], fresh["status"]))
    for name in CHAINED:
        print("chain %s: pack head %s | current head %s"
              % (name, pack["chains"][name]["head"],
                 fresh["chains"][name]["head"]))
    print("MATCH" if ok else "MISMATCH — %s" % fresh["headline"])
    return 0 if ok else 1


def build_parser():
    p = argparse.ArgumentParser(
        prog="pinpack.py",
        description="REVENANT Loop C pin-pack generator — pins repo "
                    "commit + registry/receipts chain heads, fail-closed.")
    sub = p.add_subparsers(dest="command", required=True)

    b = sub.add_parser("build", help="build a pin pack from a data dir")
    b.add_argument("--data-dir", required=True,
                   help="Loop C data dir holding registry.jsonl, "
                        "receipts.jsonl, units.jsonl")
    b.add_argument("--repo-commit", default=None,
                   help="full 40-hex SHA of REVENANT main HEAD")
    b.add_argument("--repo-source", default="supplied by the operator",
                   help="how the commit was established (named in the pack)")
    b.add_argument("--out", default=None,
                   help="write the pack JSON here (default: stdout)")
    b.set_defaults(fn=cmd_build)

    v = sub.add_parser("verify", help="re-verify a pack against a data dir")
    v.add_argument("--pack", required=True, help="pin pack JSON")
    v.add_argument("--data-dir", required=True)
    v.set_defaults(fn=cmd_verify)
    return p


def main(argv=None):
    args = build_parser().parse_args(argv)
    try:
        return args.fn(args)
    except PinError as e:
        print("REFUSED: %s" % (e,), file=sys.stderr)
        return 2


if __name__ == "__main__":
    sys.exit(main())
