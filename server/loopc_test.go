package server

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func newLoopCTestServer(t *testing.T, env map[string]string) *Server {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("ARTEX_LOOPC_DIR", dir)
	t.Setenv("ARTEX_LOOPC", "")
	t.Setenv("ARTEX_LOOPC_OWNER", "")
	t.Setenv("ARTEX_LOOPC_SCOUT_ROOT", "")
	t.Setenv("ARTEX_LOOPC_MAX_EDITS", "")
	for k, v := range env {
		t.Setenv(k, v)
	}
	loopcOnce = sync.Once{}
	loopcRT = nil
	loopcInitErr = nil
	t.Cleanup(func() {
		loopcOnce = sync.Once{}
		loopcRT = nil
		loopcInitErr = nil
	})
	return &Server{}
}

func TestLoopCStatusReflectsFlag(t *testing.T) {
	s := newLoopCTestServer(t, map[string]string{"ARTEX_LOOPC": "on"})
	rec := httptest.NewRecorder()
	s.loopcStatus(rec, httptest.NewRequest("GET", "/api/loopc/status", nil))
	if rec.Code != 200 {
		t.Fatalf("status code %d: %s", rec.Code, rec.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["enabled"] != true {
		t.Fatalf("enabled = %v", payload["enabled"])
	}
}

func TestLoopCAddCapsuleAndDuplicate(t *testing.T) {
	s := newLoopCTestServer(t, map[string]string{"ARTEX_LOOPC": "on"})
	body := `{"kind":"technique","title":"t","behavior":"b","repo":"r","commit":"c","confidence":0.5}`
	rec := httptest.NewRecorder()
	s.loopcAddCapsule(rec, httptest.NewRequest("POST", "/api/loopc/capsules", strings.NewReader(body)))
	if rec.Code != 201 {
		t.Fatalf("create code %d: %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	s.loopcAddCapsule(rec, httptest.NewRequest("POST", "/api/loopc/capsules", strings.NewReader(body)))
	if rec.Code != 409 {
		t.Fatalf("duplicate code %d, want 409: %s", rec.Code, rec.Body.String())
	}
}

func TestLoopCReviewRefusesSelfApproval(t *testing.T) {
	s := newLoopCTestServer(t, map[string]string{"ARTEX_LOOPC": "on", "ARTEX_LOOPC_OWNER": "agent:scout"})
	body := `{"proposal":{"id":"p1","capsule_id":"c1","capsule_hash":"h","surface":"skill_markdown","files":["skills/x/SKILL.md"],"module":"skill","proposer":"agent:scout"},"bench":{"task_set_id":"h1","held_out":true,"passed":true,"aggregate_delta":1},"approval":{"owner":"agent:scout"}}`
	rec := httptest.NewRecorder()
	s.loopcReview(rec, httptest.NewRequest("POST", "/api/loopc/review", strings.NewReader(body)))
	if rec.Code != 200 {
		t.Fatalf("code %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "self-approval refused") {
		t.Fatalf("expected self-approval refusal, got %s", rec.Body.String())
	}
}

func TestLoopCReviewAdoptsWithOwner(t *testing.T) {
	s := newLoopCTestServer(t, map[string]string{"ARTEX_LOOPC": "on", "ARTEX_LOOPC_OWNER": "owner:test"})
	body := `{"proposal":{"id":"p1","capsule_id":"c1","capsule_hash":"h","surface":"skill_markdown","files":["skills/x/SKILL.md"],"module":"skill","rollback_ref":"v1","proposer":"agent:scout"},"bench":{"task_set_id":"h1","held_out":true,"passed":true,"aggregate_delta":1},"approval":{"owner":"owner:test"}}`
	rec := httptest.NewRecorder()
	s.loopcReview(rec, httptest.NewRequest("POST", "/api/loopc/review", strings.NewReader(body)))
	if rec.Code != 200 {
		t.Fatalf("code %d body %s", rec.Code, rec.Body.String())
	}
	var receipt map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &receipt); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if receipt["decision"] != "adopted" {
		t.Fatalf("decision = %v body %s", receipt["decision"], rec.Body.String())
	}
}
func TestLoopCScoutRejectsPathOutsideRoot(t *testing.T) {
	root := t.TempDir()
	s := newLoopCTestServer(t, map[string]string{"ARTEX_LOOPC": "on", "ARTEX_LOOPC_SCOUT_ROOT": root})
	rec := httptest.NewRecorder()
	s.loopcScout(rec, httptest.NewRequest("POST", "/api/loopc/scout", strings.NewReader(`{"baseline":"/etc","fork":"/etc"}`)))
	if rec.Code != 403 {
		t.Fatalf("code %d, want 403: %s", rec.Code, rec.Body.String())
	}
}

func TestLoopCScoutInsideRoot(t *testing.T) {
	root := t.TempDir()
	base := filepath.Join(root, "base")
	fork := filepath.Join(root, "fork")
	for _, dir := range []string{filepath.Join(base, "skills"), filepath.Join(fork, "skills")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(base, "skills", "a.md"), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(fork, "skills", "a.md"), []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := newLoopCTestServer(t, map[string]string{"ARTEX_LOOPC": "on", "ARTEX_LOOPC_SCOUT_ROOT": root})
	body, _ := json.Marshal(map[string]string{"baseline": base, "fork": fork})
	rec := httptest.NewRecorder()
	s.loopcScout(rec, httptest.NewRequest("POST", "/api/loopc/scout", bytes.NewReader(body)))
	if rec.Code != 200 {
		t.Fatalf("code %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "skill_markdown") {
		t.Fatalf("expected a skill candidate, got %s", rec.Body.String())
	}
}

func TestLoopCVerifyPasses(t *testing.T) {
	s := newLoopCTestServer(t, map[string]string{"ARTEX_LOOPC": "on"})
	rec := httptest.NewRecorder()
	s.loopcVerify(rec, httptest.NewRequest("GET", "/api/loopc/verify", nil))
	if rec.Code != 200 {
		t.Fatalf("code %d: %s", rec.Code, rec.Body.String())
	}
}

func TestLoopCReviewRequiresOwner(t *testing.T) {
	s := newLoopCTestServer(t, map[string]string{"ARTEX_LOOPC": "on"})
	body := `{"proposal":{"id":"p1"},"bench":{"task_set_id":"h1","held_out":true,"passed":true,"aggregate_delta":1},"approval":{"owner":"owner:test"}}`
	rec := httptest.NewRecorder()
	s.loopcReview(rec, httptest.NewRequest("POST", "/api/loopc/review", strings.NewReader(body)))
	if rec.Code != 403 {
		t.Fatalf("code %d, want 403: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "ARTEX_LOOPC_OWNER") {
		t.Fatalf("body = %s", rec.Body.String())
	}
}

func TestLoopCBrokenChainBlocksReview(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ARTEX_LOOPC_DIR", dir)
	t.Setenv("ARTEX_LOOPC", "on")
	t.Setenv("ARTEX_LOOPC_OWNER", "owner:test")
	loopcOnce = sync.Once{}
	loopcRT = nil
	loopcInitErr = nil
	t.Cleanup(func() {
		loopcOnce = sync.Once{}
		loopcRT = nil
		loopcInitErr = nil
	})
	corrupt := `{"id":"x","hash":"deadbeef"}` + "\n"
	if err := os.WriteFile(filepath.Join(dir, "registry.jsonl"), []byte(corrupt), 0o644); err != nil {
		t.Fatal(err)
	}
	s := &Server{}

	rec := httptest.NewRecorder()
	s.loopcStatus(rec, httptest.NewRequest("GET", "/api/loopc/status", nil))
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["chain_ok"] != false {
		t.Fatalf("chain_ok = %v, want false", payload["chain_ok"])
	}

	body := `{"proposal":{"id":"p1"},"bench":{"task_set_id":"h1","held_out":true,"passed":true,"aggregate_delta":1},"approval":{"owner":"owner:test"}}`
	rec = httptest.NewRecorder()
	s.loopcReview(rec, httptest.NewRequest("POST", "/api/loopc/review", strings.NewReader(body)))
	if rec.Code != 409 {
		t.Fatalf("review code %d, want 409: %s", rec.Code, rec.Body.String())
	}
}
