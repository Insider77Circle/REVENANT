"""TWINSTACK — persona object + coherence checking.

A persona binds the client-identity layers that must agree with each
other: TLS (JA4), HTTP/2 settings fingerprint, header order/casing,
user-agent, and client hints. The registry's old UA-rotation admitted
the failure this replaces: layers that contradict each other.

HONEST SCOPE (per GPT red team, 2026-12-03): check_coherence() verifies
INTERNAL CONSISTENCY — observed traffic vs the persona definition. It
does not prove authenticity against real browsers; that is the separate
reference-corpus evaluation (genuine-browser captures as ground truth,
pre-registered classifier protocol, CI-bound kill rule). The reflector
self-check is a consistency check, never an authenticity oracle.
Stdlib only; no network calls in this module.
"""

from __future__ import annotations

from dataclasses import dataclass, field


@dataclass
class Persona:
    name: str
    browser_family: str            # e.g. "Chrome", "Firefox", "Safari"
    browser_major: int             # e.g. 131
    os_family: str                 # e.g. "Windows", "macOS"
    user_agent: str
    ja4: str                       # declared TLS fingerprint (JA4 string)
    h2_fingerprint: str            # Akamai-style H2 settings fingerprint
    header_order: list             # exact header names, in order, exact case
    client_hints: dict = field(default_factory=dict)  # sec-ch-ua etc.

    def validate(self) -> list:
        """Internal-consistency rules. Returns a list of problems;
        empty list means the persona is self-consistent. A persona that
        fails here must never be used — this is the corrupted-persona
        leg of the kill condition."""
        problems = []
        fam = self.browser_family
        if fam not in self.user_agent:
            problems.append(f"user_agent does not name declared family {fam!r}")
        brands = self.client_hints.get("sec-ch-ua", "")
        if fam == "Chrome" and "Google Chrome" not in brands and "Chromium" not in brands:
            problems.append("client hints sec-ch-ua lacks a Chrome/Chromium brand")
        if fam == "Firefox" and self.client_hints:
            problems.append("Firefox personas must not send client hints")
        if str(self.browser_major) not in self.user_agent:
            problems.append("user_agent does not carry the declared major version")
        if not self.ja4 or "_" not in self.ja4:
            problems.append("ja4 missing or malformed (expected JA4 segment structure)")
        if not self.h2_fingerprint:
            problems.append("h2_fingerprint missing")
        lowered = [h.lower() for h in self.header_order]
        if len(set(lowered)) != len(lowered):
            problems.append("header_order contains duplicates")
        if "host" not in lowered:
            problems.append("header_order lacks Host")
        plat = self.client_hints.get("sec-ch-ua-platform", "")
        if plat and self.os_family not in plat:
            problems.append("client-hints platform contradicts declared os_family")
        return problems


def check_coherence(persona: Persona, observed: dict) -> dict:
    """Compare OBSERVED connection properties against the persona.
    observed keys: ja4, h2_fingerprint, headers (list of (name, value)
    in wire order), client_hints (dict). Returns per-layer verdicts;
    overall PASS only when every layer agrees. Consistency evidence —
    class OBSERVATION, not independent verification."""
    layers = {}

    layers["tls"] = (observed.get("ja4") == persona.ja4,
                     "ja4 match" if observed.get("ja4") == persona.ja4
                     else f"ja4 {observed.get('ja4')!r} != persona {persona.ja4!r}")
    layers["h2"] = (observed.get("h2_fingerprint") == persona.h2_fingerprint,
                    "h2 fingerprint match" if observed.get("h2_fingerprint") == persona.h2_fingerprint
                    else "h2 fingerprint mismatch")
    wire_order = [name for name, _ in observed.get("headers", [])]
    layers["headers"] = (wire_order == persona.header_order,
                         "header order/casing match" if wire_order == persona.header_order
                         else f"wire order {wire_order} != persona {persona.header_order}")
    hints_ok = all(observed.get("client_hints", {}).get(k) == v
                   for k, v in persona.client_hints.items())
    layers["client_hints"] = (hints_ok, "client hints match" if hints_ok
                              else "client hints mismatch")

    verdicts = {k: {"pass": ok, "detail": why} for k, (ok, why) in layers.items()}
    return {"overall": all(v["pass"] for v in verdicts.values()),
            "layers": verdicts}
