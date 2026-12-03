"""STEALTH suite — shared run-state and evidence contract.

GPT red-team priority #1 (2026-12-03): before any module is trusted, the
suite needs (a) a shared run-state model with explicit failure precedence —
a safety-boundary failure must never be overwritten by a later success —
and (b) evidence typed by independence class, so integrity evidence is
never mistaken for independent verification.

Hash-chained, append-only record log in the REVENANT capsule style.
Stdlib only. This module observes and records; it makes no network calls.
"""

from __future__ import annotations

import hashlib
import json
import time
from dataclasses import dataclass, field
from enum import Enum


class EvidenceClass(str, Enum):
    OBSERVATION = "observation"                # what a module itself observed
    INTEGRITY = "integrity"                    # whether recorded evidence changed
    INDEPENDENT = "independent_verification"   # corroboration from a source that
                                               # does not share the module's instrumentation
    INTEGRATION = "integration"                # module-interaction properties


class Outcome(str, Enum):
    SUCCESS = "success"
    FAILURE = "failure"
    SAFETY_FAILURE = "safety_failure"          # e.g. canary interaction, disclosure


# Failure precedence: the run's status is the WORST outcome ever recorded.
_PRECEDENCE = {Outcome.SUCCESS: 0, Outcome.FAILURE: 1, Outcome.SAFETY_FAILURE: 2}


def _canonical(obj) -> bytes:
    return json.dumps(obj, sort_keys=True, separators=(",", ":")).encode()


@dataclass
class RunState:
    """One engagement run: hash-chained records + sticky failure precedence."""

    run_id: str
    records: list = field(default_factory=list)
    _worst: Outcome = Outcome.SUCCESS

    # -- recording -------------------------------------------------------
    def record(self, module: str, kind: str, outcome: Outcome,
               evidence: EvidenceClass, payload: dict) -> dict:
        prev = self.records[-1]["hash"] if self.records else "GENESIS"
        rec = {
            "seq": len(self.records),
            "ts": time.time(),
            "run_id": self.run_id,
            "module": module,
            "kind": kind,
            "outcome": outcome.value,
            "evidence_class": evidence.value,
            "payload": payload,
            "prev_hash": prev,
        }
        rec["hash"] = hashlib.sha256(_canonical(rec)).hexdigest()
        self.records.append(rec)
        if _PRECEDENCE[outcome] > _PRECEDENCE[self._worst]:
            self._worst = outcome  # sticky: later successes never clear this
        return rec

    def record_retention_authorization(self, artifact_hash: str, authorizer: str,
                                       reason: str) -> dict:
        """CLEAN EXIT rule (GPT 4E): a retained artifact needs its own
        authorization record bound to the artifact's hash — a hash proves
        identity, not permission."""
        return self.record(
            module="clean_exit", kind="retention_authorization",
            outcome=Outcome.SUCCESS, evidence=EvidenceClass.INTEGRITY,
            payload={"artifact_hash": artifact_hash,
                     "authorizer": authorizer, "reason": reason})

    # -- status ----------------------------------------------------------
    @property
    def status(self) -> Outcome:
        """Run-level status. Module success is not run success: the worst
        recorded outcome governs, permanently."""
        return self._worst

    def module_status(self, module: str) -> Outcome | None:
        worst = None
        for r in self.records:
            if r["module"] == module:
                o = Outcome(r["outcome"])
                if worst is None or _PRECEDENCE[o] > _PRECEDENCE[worst]:
                    worst = o
        return worst

    # -- integrity -------------------------------------------------------
    def verify_chain(self) -> bool:
        """Re-walk the chain; any edited or removed record breaks it.
        This is INTEGRITY evidence only — it says nothing about whether
        the recorded observations were complete or true."""
        prev = "GENESIS"
        for i, r in enumerate(self.records):
            if r["seq"] != i or r["prev_hash"] != prev:
                return False
            body = {k: v for k, v in r.items() if k != "hash"}
            if hashlib.sha256(_canonical(body)).hexdigest() != r["hash"]:
                return False
            prev = r["hash"]
        return True

    def retention_authorized(self, artifact_hash: str) -> bool:
        return any(r["kind"] == "retention_authorization"
                   and r["payload"].get("artifact_hash") == artifact_hash
                   for r in self.records)
