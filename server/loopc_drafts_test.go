package server

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Autumn-27/artex/loopc/bench"
	"github.com/Autumn-27/artex/loopc/build"
	"github.com/Autumn-27/artex/loopc/extract"
	"github.com/Autumn-27/artex/loopc/governor"
)

func stageDraftForTest(t *testing.T, rt *loopcRuntime) build.Draft {
	t.Helper()
	builder := build.Builder{SkillDir: filepath.Join(t.TempDir(), "skills")}
	unit := extract.Unit{
		ID: "unit-1", Title: "API Endpoint Discovery Walkthrough",
		Behavior: "enumerate endpoints before testing them",
		Category: "documentation", Artifacts: []string{"docs/api.md"}, ExtractedBy: "structural",
	}
	source := build.Source{
		Repo: "golang/example", Commit: strings.Repeat("a", 40),
		Path: "docs/api.md", License: "BSD-3-Clause",
	}
	draft, err := builder.Build(unit, source)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := build.WriteStaged(filepath.Join(rt.dataDir, "staged"), draft); err != nil {
		t.Fatal(err)
	}
	return draft
}

func adoptDraftForTest(t *testing.T, rt *loopcRuntime, draft build.Draft) {
	t.Helper()
	proposal := governor.Proposal{
		ID: draft.ProposalID, CapsuleID: "c1", CapsuleHash: "h",
		Surface: governor.SurfaceSkillMarkdown,
		Files:   []string{"skills/" + draft.Slug + "/SKILL.md"},
		Module:  "skill", RollbackRef: "v1", Proposer: "agent:scout",
	}
	evidence := &bench.Result{TaskSetID: "heldout-1", HeldOut: true, Passed: true, AggregateDelta: 0.5}
	receipt, err := rt.gate.Review(proposal, evidence, &governor.Approval{Owner: "owner:test"})
	if err != nil {
		t.Fatal(err)
	}
	if receipt.Decision != governor.DecisionAdopted {
		t.Fatalf("receipt not adopted: %v", receipt.Reasons)
	}
}

func TestLoopCDraftListGetDelete(t *testing.T) {
	s := newLoopCTestServer(t, map[string]string{"ARTEX_LOOPC": "on"})
	rt, err := getLoopC()
	if err != nil {
		t.Fatal(err)
	}
	draft := stageDraftForTest(t, rt)

	rec := httptest.NewRecorder()
	s.loopcListDrafts(rec, httptest.NewRequest("GET", "/api/loopc/drafts", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), draft.ID) {
		t.Fatalf("list code %d body %s", rec.Code, rec.Body.String())
	}

	req := httptest.NewRequest("GET", "/api/loopc/drafts/"+draft.ID, nil)
	req.SetPathValue("id", draft.ID)
	rec = httptest.NewRecorder()
	s.loopcGetDraft(rec, req)
	if rec.Code != 200 {
		t.Fatalf("get code %d body %s", rec.Code, rec.Body.String())
	}
	var payload struct {
		Draft         build.Draft `json:"draft"`
		SkillMarkdown string      `json:"skill_markdown"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Draft.ID != draft.ID || !strings.Contains(payload.SkillMarkdown, "## Procedure") {
		t.Fatalf("payload = %+v", payload)
	}

	req = httptest.NewRequest("DELETE", "/api/loopc/drafts/"+draft.ID, nil)
	req.SetPathValue("id", draft.ID)
	rec = httptest.NewRecorder()
	s.loopcDeleteDraft(rec, req)
	if rec.Code != 200 {
		t.Fatalf("delete code %d body %s", rec.Code, rec.Body.String())
	}
	req = httptest.NewRequest("DELETE", "/api/loopc/drafts/"+draft.ID, nil)
	req.SetPathValue("id", draft.ID)
	rec = httptest.NewRecorder()
	s.loopcDeleteDraft(rec, req)
	if rec.Code != 404 {
		t.Fatalf("second delete code %d, want 404", rec.Code)
	}
}

func TestLoopCDraftAfterIngestRefused(t *testing.T) {
	s := newLoopCTestServer(t, map[string]string{"ARTEX_LOOPC": "on"})
	rec := httptest.NewRecorder()
	s.loopcDraftAfterIngest(rec, httptest.NewRequest("POST", "/api/loopc/drafts", strings.NewReader("{}")))
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "draft:true") {
		t.Fatalf("code %d body %s", rec.Code, rec.Body.String())
	}
}

func TestLoopCPromoteRefusedWithoutReceipt(t *testing.T) {
	s := newLoopCTestServer(t, map[string]string{"ARTEX_LOOPC": "on"})
	rt, err := getLoopC()
	if err != nil {
		t.Fatal(err)
	}
	draft := stageDraftForTest(t, rt)
	req := httptest.NewRequest("POST", "/api/loopc/drafts/"+draft.ID+"/promote", nil)
	req.SetPathValue("id", draft.ID)
	rec := httptest.NewRecorder()
	s.loopcPromoteDraft(rec, req)
	if rec.Code != 409 || !strings.Contains(rec.Body.String(), "no adopted governor receipt") {
		t.Fatalf("code %d body %s", rec.Code, rec.Body.String())
	}
}

func TestLoopCPromoteRequiresRepository(t *testing.T) {
	s := newLoopCTestServer(t, map[string]string{"ARTEX_LOOPC": "on"})
	rt, err := getLoopC()
	if err != nil {
		t.Fatal(err)
	}
	draft := stageDraftForTest(t, rt)
	adoptDraftForTest(t, rt, draft)
	req := httptest.NewRequest("POST", "/api/loopc/drafts/"+draft.ID+"/promote", nil)
	req.SetPathValue("id", draft.ID)
	rec := httptest.NewRecorder()
	s.loopcPromoteDraft(rec, req)
	if rec.Code != 409 || !strings.Contains(rec.Body.String(), "ARTEX_LOOPC_REPO") {
		t.Fatalf("code %d body %s", rec.Code, rec.Body.String())
	}
}

func initPromotionRepo(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not available")
	}
	repo := t.TempDir()
	run := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-C", repo}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	run("init")
	run("-c", "user.name=test", "-c", "user.email=test@example.test", "commit", "--allow-empty", "-m", "init")
	return repo
}

func TestLoopCPromotePreparesBranchWithReceipt(t *testing.T) {
	repo := initPromotionRepo(t)
	s := newLoopCTestServer(t, map[string]string{"ARTEX_LOOPC": "on", "ARTEX_LOOPC_REPO": repo})
	rt, err := getLoopC()
	if err != nil {
		t.Fatal(err)
	}
	draft := stageDraftForTest(t, rt)
	adoptDraftForTest(t, rt, draft)

	req := httptest.NewRequest("POST", "/api/loopc/drafts/"+draft.ID+"/promote", nil)
	req.SetPathValue("id", draft.ID)
	rec := httptest.NewRecorder()
	s.loopcPromoteDraft(rec, req)
	if rec.Code != 201 {
		t.Fatalf("code %d body %s", rec.Code, rec.Body.String())
	}
	var promotion build.Promotion
	if err := json.Unmarshal(rec.Body.Bytes(), &promotion); err != nil {
		t.Fatal(err)
	}
	want := "loopc/promote-" + draft.Slug
	if promotion.Branch != want {
		t.Fatalf("branch = %q, want %q", promotion.Branch, want)
	}
	if _, err := os.Stat(filepath.Join(rt.dataDir, "staged", draft.Slug, "SKILL.md")); err != nil {
		t.Fatalf("staging disturbed: %v", err)
	}
}
