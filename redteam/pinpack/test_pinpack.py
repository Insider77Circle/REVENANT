#!/usr/bin/env python3
"""Tests for pinpack.py — the Loop C pin-pack generator.

Run:  python3 -m unittest test_pinpack -v     (from this directory)
  or: python3 test_pinpack.py

The chain fixtures are built from HAND-DERIVED signing-byte literals:
each literal below is the exact byte string Go's encoding/json produces
for the record with its hash emptied, written out by hand from the
struct definitions in loopc/capsule/capsule.go and
loopc/governor/gate.go (field order, omitempty, HTML-safe escaping,
float formatting). The fixture hashes are SHA-256 over those literals.
The tests therefore check the tool's serializer against the Go format
as specified in the source, not against itself.

All filesystem work happens in temp directories; no real ledger is
touched.
"""

import hashlib
import json
import os
import sys
import tempfile
import unittest

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import pinpack


def sha(b):
    return hashlib.sha256(b).hexdigest()


# ------------------------------------------------------------- fixtures
# Capsule record 1: exercises Go HTML escaping in the title (& < >),
# omitempty on source.url/path/observed_at, a fractional confidence.
CAP1_SIGNING = (
    r'{"id":"0123456789abcdef","kind":"technique",'
    r'"title":"A \u0026 B \u003ctest\u003e","behavior":"Does a thing",'
    r'"source":{"repo":"Insider77Circle/REVENANT","commit":"abc123"},'
    r'"confidence":0.9,"status":"candidate",'
    r'"evidence":["loopc/capsule/capsule.go"],'
    r'"created_at":"2026-12-01T00:00:00Z","prev_hash":"","hash":""}'
).encode("utf-8")
CAP1_HASH = sha(CAP1_SIGNING)
CAP1 = {
    "id": "0123456789abcdef", "kind": "technique",
    "title": "A & B <test>", "behavior": "Does a thing",
    "source": {"repo": "Insider77Circle/REVENANT", "commit": "abc123"},
    "confidence": 0.9, "status": "candidate",
    "evidence": ["loopc/capsule/capsule.go"],
    "created_at": "2026-12-01T00:00:00Z", "prev_hash": "", "hash": CAP1_HASH,
}

# Capsule record 2: source.url and source.observed_at present, path
# omitted; confidence exactly 1 (Go marshals float64 1 as "1"); no
# evidence (omitted).
CAP2_SIGNING = (
    '{"id":"fedcba9876543210","kind":"lesson","title":"Second",'
    '"behavior":"B2",'
    '"source":{"repo":"x/y","url":"https://example.com/x",'
    '"commit":"def456","observed_at":"2026-12-02T00:00:00Z"},'
    '"confidence":1,"status":"candidate",'
    '"created_at":"2026-12-02T00:00:00Z","prev_hash":"%s","hash":""}'
    % CAP1_HASH
).encode("utf-8")
CAP2_HASH = sha(CAP2_SIGNING)
CAP2 = {
    "id": "fedcba9876543210", "kind": "lesson", "title": "Second",
    "behavior": "B2",
    "source": {"repo": "x/y", "url": "https://example.com/x",
               "commit": "def456", "observed_at": "2026-12-02T00:00:00Z"},
    "confidence": 1, "status": "candidate",
    "created_at": "2026-12-02T00:00:00Z", "prev_hash": CAP1_HASH,
    "hash": CAP2_HASH,
}

# Receipt record 1: surface/benchmark_id/approved_by omitted (empty),
# reasons and rollback_ref present.
RC1_SIGNING = (
    '{"id":"aaaaaaaabbbbbbbb","proposal_id":"P-1",'
    '"capsule_id":"0123456789abcdef","capsule_hash":"%s",'
    '"decision":"rejected","reasons":["flag is disabled"],'
    '"rollback_ref":"git revert abc","at":"2026-12-01T01:00:00Z",'
    '"prev_hash":"","hash":""}' % CAP1_HASH
).encode("utf-8")
RC1_HASH = sha(RC1_SIGNING)
RC1 = {
    "id": "aaaaaaaabbbbbbbb", "proposal_id": "P-1",
    "capsule_id": "0123456789abcdef", "capsule_hash": CAP1_HASH,
    "decision": "rejected", "reasons": ["flag is disabled"],
    "rollback_ref": "git revert abc", "at": "2026-12-01T01:00:00Z",
    "prev_hash": "", "hash": RC1_HASH,
}

# Receipt record 2: surface/benchmark_id/approved_by present, reasons
# omitted; chained on record 1.
RC2_SIGNING = (
    '{"id":"ccccccccdddddddd","proposal_id":"P-2",'
    '"capsule_id":"fedcba9876543210","capsule_hash":"%s",'
    '"decision":"adopted","surface":"skill_markdown",'
    '"benchmark_id":"bench-1","approved_by":"Darell",'
    '"rollback_ref":"rb-2","at":"2026-12-01T02:00:00Z",'
    '"prev_hash":"%s","hash":""}' % (CAP2_HASH, RC1_HASH)
).encode("utf-8")
RC2_HASH = sha(RC2_SIGNING)
RC2 = {
    "id": "ccccccccdddddddd", "proposal_id": "P-2",
    "capsule_id": "fedcba9876543210", "capsule_hash": CAP2_HASH,
    "decision": "adopted", "surface": "skill_markdown",
    "benchmark_id": "bench-1", "approved_by": "Darell",
    "rollback_ref": "rb-2", "at": "2026-12-01T02:00:00Z",
    "prev_hash": RC1_HASH, "hash": RC2_HASH,
}

FULL_SHA = "8ab52574d41ad386ca30bf18a1a81ebdd3d652a8"


def write_jsonl(path, records):
    with open(path, "w", encoding="utf-8") as f:
        for r in records:
            f.write(json.dumps(r) + "\n")


class GoEncodingTests(unittest.TestCase):
    def test_go_float_format(self):
        cases = [
            (0.9, "0.9"), (0.5, "0.5"), (0.25, "0.25"), (2.5, "2.5"),
            (1.0, "1"), (0.0, "0"), (123456789.0, "123456789"),
            (0.000001, "0.000001"), (1e-7, "1e-7"), (1.5e-7, "1.5e-7"),
            (1e21, "1e+21"), (0.30000000000000004, "0.30000000000000004"),
        ]
        for value, expected in cases:
            self.assertEqual(pinpack.go_float(value), expected,
                             "go_float(%r)" % (value,))

    def test_go_escape(self):
        self.assertEqual(pinpack.go_escape('a<b>&"q"\n'),
                         'a\\u003cb\\u003e\\u0026\\"q\\"\\n')
        self.assertEqual(pinpack.go_escape("plain"), "plain")


class SigningBytesTests(unittest.TestCase):
    def test_capsule_signing_bytes_match_hand_derived(self):
        self.assertEqual(pinpack.capsule_signing_bytes(CAP1), CAP1_SIGNING)
        self.assertEqual(pinpack.capsule_signing_bytes(CAP2), CAP2_SIGNING)

    def test_receipt_signing_bytes_match_hand_derived(self):
        self.assertEqual(pinpack.receipt_signing_bytes(RC1), RC1_SIGNING)
        self.assertEqual(pinpack.receipt_signing_bytes(RC2), RC2_SIGNING)


class ChainTests(unittest.TestCase):
    def setUp(self):
        self.dir = tempfile.mkdtemp(prefix="pinpack-test-")

    def test_capsule_chain_verifies(self):
        path = os.path.join(self.dir, "registry.jsonl")
        write_jsonl(path, [CAP1, CAP2])
        count, head = pinpack.verify_chain(path, "capsule")
        self.assertEqual(count, 2)
        self.assertEqual(head, CAP2_HASH)

    def test_receipt_chain_verifies(self):
        path = os.path.join(self.dir, "receipts.jsonl")
        write_jsonl(path, [RC1, RC2])
        count, head = pinpack.verify_chain(path, "receipt")
        self.assertEqual(count, 2)
        self.assertEqual(head, RC2_HASH)

    def test_tampered_record_fails_closed(self):
        path = os.path.join(self.dir, "registry.jsonl")
        bad = dict(CAP1)
        bad["title"] = "A & B <test> — edited after sealing"
        write_jsonl(path, [bad, CAP2])
        with self.assertRaises(pinpack.ChainError) as cm:
            pinpack.verify_chain(path, "capsule")
        self.assertIn("hash mismatch", str(cm.exception))

    def test_reordered_records_fail_closed(self):
        path = os.path.join(self.dir, "registry.jsonl")
        write_jsonl(path, [CAP2, CAP1])
        with self.assertRaises(pinpack.ChainError) as cm:
            pinpack.verify_chain(path, "capsule")
        self.assertIn("prev_hash mismatch", str(cm.exception))

    def test_bad_json_line_fails_closed(self):
        path = os.path.join(self.dir, "registry.jsonl")
        with open(path, "w", encoding="utf-8") as f:
            f.write(json.dumps(CAP1) + "\n{not json\n")
        with self.assertRaises(pinpack.ChainError) as cm:
            pinpack.verify_chain(path, "capsule")
        self.assertIn("line 2", str(cm.exception))


class PackTests(unittest.TestCase):
    def setUp(self):
        self.dir = tempfile.mkdtemp(prefix="pinpack-pack-")

    def _full_data_dir(self):
        write_jsonl(os.path.join(self.dir, "registry.jsonl"), [CAP1, CAP2])
        write_jsonl(os.path.join(self.dir, "receipts.jsonl"), [RC1, RC2])
        with open(os.path.join(self.dir, "units.jsonl"), "w",
                  encoding="utf-8") as f:
            f.write('{"unit": "u1"}\n')

    def test_build_pack_pinned(self):
        self._full_data_dir()
        pack = pinpack.build_pack(self.dir, FULL_SHA, "test fixture")
        self.assertEqual(pack["status"], "PINNED")
        self.assertEqual(pack["chains"]["registry.jsonl"]["head"], CAP2_HASH)
        self.assertEqual(pack["chains"]["receipts.jsonl"]["head"], RC2_HASH)
        self.assertTrue(pack["chains"]["registry.jsonl"]["verified"])
        units = [f for f in pack["files"] if f["name"] == "units.jsonl"][0]
        self.assertTrue(units["present"])

    def test_build_pack_unpinned_missing_ledgers(self):
        pack = pinpack.build_pack(self.dir, FULL_SHA, "test fixture")
        self.assertEqual(pack["status"], "UNPINNED")
        self.assertIn("registry.jsonl", pack["headline"])
        self.assertIsNone(pack["chains"]["registry.jsonl"]["head"])

    def test_build_pack_unpinned_broken_chain(self):
        self._full_data_dir()
        bad = dict(CAP2)
        bad["behavior"] = "edited"
        write_jsonl(os.path.join(self.dir, "registry.jsonl"), [CAP1, bad])
        pack = pinpack.build_pack(self.dir, FULL_SHA, "test fixture")
        self.assertEqual(pack["status"], "UNPINNED")
        self.assertIn("chain verification FAILED", pack["headline"])

    def test_build_pack_unpinned_empty_ledger(self):
        self._full_data_dir()
        open(os.path.join(self.dir, "registry.jsonl"), "w").close()
        pack = pinpack.build_pack(self.dir, FULL_SHA, "test fixture")
        self.assertEqual(pack["status"], "UNPINNED")
        self.assertIn("ledger is empty",
                      pack["chains"]["registry.jsonl"]["detail"])

    def test_build_pack_unpinned_without_commit(self):
        self._full_data_dir()
        pack = pinpack.build_pack(self.dir, None, "test fixture")
        self.assertEqual(pack["status"], "UNPINNED")
        self.assertIn("repo commit not supplied", pack["headline"])

    def test_short_commit_refused(self):
        with self.assertRaises(pinpack.PinError):
            pinpack.build_pack(self.dir, "abc123", "test fixture")


if __name__ == "__main__":
    unittest.main()
