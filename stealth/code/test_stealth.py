"""STEALTH suite — increment 1 tests.
Run: python3 -m pytest test_stealth.py  (or plain python3 test_stealth.py)
"""
import sys, os
sys.path.insert(0, os.path.dirname(__file__))

from runstate import RunState, Outcome, EvidenceClass
from twinstack import Persona, check_coherence


def chrome_persona():
    return Persona(
        name="chrome-131-win", browser_family="Chrome", browser_major=131,
        os_family="Windows",
        user_agent=("Mozilla/5.0 (Windows NT 10.0; Win64; x64) "
                    "AppleWebKit/537.36 (KHTML, like Gecko) "
                    "Chrome/131.0.0.0 Safari/537.36"),
        ja4="t13d1516h2_8daaf6152771_e5627efa2ab1",
        h2_fingerprint="1:65536;2:0;4:6291456;6:262144|15663105|0|m,a,s,p",
        header_order=["Host", "Connection", "sec-ch-ua", "sec-ch-ua-mobile",
                      "sec-ch-ua-platform", "User-Agent", "Accept",
                      "Sec-Fetch-Site", "Sec-Fetch-Mode", "Sec-Fetch-Dest",
                      "Accept-Encoding", "Accept-Language"],
        client_hints={"sec-ch-ua": '"Chromium";v="131", "Google Chrome";v="131"',
                      "sec-ch-ua-mobile": "?0",
                      "sec-ch-ua-platform": '"Windows"'})


def observed_matching(p):
    return {"ja4": p.ja4, "h2_fingerprint": p.h2_fingerprint,
            "headers": [(h, "x") for h in p.header_order],
            "client_hints": dict(p.client_hints)}


def test_persona_valid():
    assert chrome_persona().validate() == []


def test_persona_corrupted_ja4_family_mismatch():
    p = chrome_persona()
    p.client_hints = {"sec-ch-ua": '"Firefox";v="133"',
                      "sec-ch-ua-platform": '"Windows"'}
    problems = p.validate()
    assert any("sec-ch-ua" in x for x in problems), problems


def test_persona_corrupted_platform():
    p = chrome_persona()
    p.client_hints["sec-ch-ua-platform"] = '"macOS"'
    assert any("platform" in x for x in p.validate())


def test_coherence_pass():
    p = chrome_persona()
    r = check_coherence(p, observed_matching(p))
    assert r["overall"] is True, r


def test_coherence_fails_on_tls_layer_only():
    p = chrome_persona()
    obs = observed_matching(p)
    obs["ja4"] = "t13d1517h2_000000000000_111111111111"
    r = check_coherence(p, obs)
    assert r["overall"] is False
    assert r["layers"]["tls"]["pass"] is False
    assert r["layers"]["headers"]["pass"] is True


def test_coherence_fails_on_header_reorder():
    p = chrome_persona()
    obs = observed_matching(p)
    obs["headers"] = list(reversed(obs["headers"]))
    r = check_coherence(p, obs)
    assert r["overall"] is False and r["layers"]["headers"]["pass"] is False


def test_chain_verifies_and_tamper_breaks():
    rs = RunState("run-1")
    rs.record("twinstack", "coherence_check", Outcome.SUCCESS,
              EvidenceClass.OBSERVATION, {"overall": True})
    rs.record("tripwire", "screen", Outcome.SUCCESS,
              EvidenceClass.OBSERVATION, {"flagged": 0})
    assert rs.verify_chain() is True
    rs.records[0]["payload"]["overall"] = False  # tamper
    assert rs.verify_chain() is False


def test_failure_precedence_is_sticky():
    rs = RunState("run-2")
    rs.record("tripwire", "canary_interaction", Outcome.SAFETY_FAILURE,
              EvidenceClass.OBSERVATION, {"class": "interaction"})
    rs.record("clean_exit", "sweep", Outcome.SUCCESS,
              EvidenceClass.OBSERVATION, {"failed_receipts": 0})
    # A later cleanup success must NOT clear the safety failure.
    assert rs.status == Outcome.SAFETY_FAILURE
    assert rs.module_status("clean_exit") == Outcome.SUCCESS


def test_retention_requires_authorization_record():
    rs = RunState("run-3")
    assert rs.retention_authorized("abc123") is False
    rs.record_retention_authorization("abc123", "Darell", "evidence hold")
    assert rs.retention_authorized("abc123") is True
    assert rs.verify_chain() is True


if __name__ == "__main__":
    fns = [v for k, v in sorted(globals().items()) if k.startswith("test_")]
    for fn in fns:
        fn()
        print("PASS", fn.__name__)
    print(f"{len(fns)}/{len(fns)} passed")
