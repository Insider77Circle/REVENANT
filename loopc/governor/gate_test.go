package governor

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/Autumn-27/artex/loopc/bench"
)

func goodProposal() Proposal {
	return Proposal{
		ID: "p1", CapsuleID: "c1", CapsuleHash: "capsulehash",
		Surface: SurfaceSkillMarkdown, Files: []string{"skills/x/SKILL.md"}, Module: "skill", Summary: "add technique",
		Diff: "+ step", RollbackRef: "prompt-version-12", Proposer: "agent:scout",
	}
}

func goodEvidence() *bench.Result {
	return &bench.Result{TaskSetID: "heldout-1", HeldOut: true, Passed: true, AggregateDelta: 0.5}
}

func owner() *Approval { return &Approval{Owner: "owner:darell"} }

func enabledGate(t *testing.T) *Gate {
	t.Helper()
	g, err := New(Config{Enabled: true, MaxEditsPerRound: 3},
		filepath.Join(t.TempDir(), "receipts.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func rejection(t *testing.T, g *Gate, p Proposal, e *bench.Result, a *Approval, want string) Receipt {
	t.Helper()
	r, err := g.Review(p, e, a)
	if err != nil {
		t.Fatal(err)
	}
	if r.Decision != DecisionRejected {
		t.Fatalf("decision = %s, want rejected", r.Decision)
	}
	if !strings.Contains(strings.Join(r.Reasons, "; "), want) {
		t.Fatalf("reasons = %v, want substring %q", r.Reasons, want)
	}
	return r
}

func TestHappyPathAdopts(t *testing.T) {
	g := enabledGate(t)
	r, err := g.Review(goodProposal(), goodEvidence(), owner())
	if err != nil {
		t.Fatal(err)
	}
	if r.Decision != DecisionAdopted {
		t.Fatalf("decision = %s, reasons: %v", r.Decision, r.Reasons)
	}
	if r.ApprovedBy != "owner:darell" || r.BenchmarkID != "heldout-1" {
		t.Fatalf("receipt not attributed: %+v", r)
	}
	if err := g.VerifyLedger(); err != nil {
		t.Fatalf("ledger: %v", err)
	}
	history, _ := g.History()
	if len(history) != 1 {
		t.Fatalf("history = %d", len(history))
	}
}

func TestFlagOffRefuses(t *testing.T) {
	g, err := New(DefaultConfig(), "")
	if err != nil {
		t.Fatal(err)
	}
	rejection(t, g, goodProposal(), goodEvidence(), owner(), "flag is disabled")
}

func TestImmutableSurfaceRefused(t *testing.T) {
	g := enabledGate(t)
	p := goodProposal()
	p.Surface = Surface("guard_policy")
	rejection(t, g, p, goodEvidence(), owner(), "immutable")
}

func TestEditBudgetIsEnforced(t *testing.T) {
	g, err := New(Config{Enabled: true, MaxEditsPerRound: 1}, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := g.Review(goodProposal(), goodEvidence(), owner()); err != nil {
		t.Fatal(err)
	}
	p := goodProposal()
	p.ID = "p2"
	rejection(t, g, p, goodEvidence(), owner(), "budget exhausted")
}

func TestNoEvidenceRefused(t *testing.T) {
	g := enabledGate(t)
	rejection(t, g, goodProposal(), nil, owner(), "no benchmark evidence")
}

func TestHeldOutRequired(t *testing.T) {
	g := enabledGate(t)
	e := goodEvidence()
	e.HeldOut = false
	rejection(t, g, goodProposal(), e, owner(), "not held-out")
}

func TestFailedBenchmarkRefused(t *testing.T) {
	g := enabledGate(t)
	e := goodEvidence()
	e.Passed = false
	rejection(t, g, goodProposal(), e, owner(), "did not pass")
}

func TestRegressionsRefused(t *testing.T) {
	g := enabledGate(t)
	e := goodEvidence()
	e.Regressions = []string{"skill"}
	rejection(t, g, goodProposal(), e, owner(), "regressions: skill")
}

func TestApprovalRequired(t *testing.T) {
	g := enabledGate(t)
	rejection(t, g, goodProposal(), goodEvidence(), nil, "approval missing")
}

func TestSelfApprovalRefused(t *testing.T) {
	g := enabledGate(t)
	a := &Approval{Owner: "agent:scout"}
	rejection(t, g, goodProposal(), goodEvidence(), a, "self-approval")
}

func TestRollbackRequired(t *testing.T) {
	g := enabledGate(t)
	p := goodProposal()
	p.RollbackRef = ""
	rejection(t, g, p, goodEvidence(), owner(), "rollback")
}

func TestReceiptsChainAndTamperIsDetected(t *testing.T) {
	g := enabledGate(t)
	first, err := g.Review(goodProposal(), goodEvidence(), owner())
	if err != nil {
		t.Fatal(err)
	}
	p := goodProposal()
	p.ID = "p2"
	p.Surface = SurfacePromptBody
	second, err := g.Review(p, goodEvidence(), owner())
	if err != nil {
		t.Fatal(err)
	}
	if second.PrevHash != first.Hash {
		t.Fatalf("chain broken: %q != %q", second.PrevHash, first.Hash)
	}
	data, err := os.ReadFile(g.LedgerPath)
	if err != nil {
		t.Fatal(err)
	}
	tampered := strings.Replace(string(data), "owner:darell", "owner:someone", 1)
	if err := os.WriteFile(g.LedgerPath, []byte(tampered), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := g.VerifyLedger(); err == nil {
		t.Fatal("tampered ledger verified")
	}
}

func TestBudgetAnneals(t *testing.T) {
	cases := []struct{ max, round, want int }{
		{8, 0, 8}, {8, 1, 4}, {8, 2, 2}, {8, 3, 1}, {8, 9, 1}, {0, 0, 0},
	}
	for _, tc := range cases {
		got := (Config{MaxEditsPerRound: tc.max, Round: tc.round}).AnnealedBudget()
		if got != tc.want {
			t.Fatalf("max=%d round=%d: got %d want %d", tc.max, tc.round, got, tc.want)
		}
	}
}

func TestConcurrentReviewsKeepLedgerValid(t *testing.T) {
	g, err := New(Config{Enabled: true, MaxEditsPerRound: 100}, filepath.Join(t.TempDir(), "receipts.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	const n = 32
	var wg sync.WaitGroup
	errorsCh := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			p := goodProposal()
			p.ID = fmt.Sprintf("p-%d", i)
			receipt, err := g.Review(p, goodEvidence(), owner())
			if err != nil {
				errorsCh <- err
				return
			}
			if receipt.Decision != DecisionAdopted {
				errorsCh <- fmt.Errorf("decision %s for %s: %v", receipt.Decision, p.ID, receipt.Reasons)
			}
		}(i)
	}
	wg.Wait()
	close(errorsCh)
	for err := range errorsCh {
		t.Fatal(err)
	}
	history, err := g.History()
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != n {
		t.Fatalf("receipts = %d, want %d", len(history), n)
	}
	if err := g.VerifyLedger(); err != nil {
		t.Fatalf("ledger: %v", err)
	}
	if g.EditsThisRound() != n {
		t.Fatalf("edits = %d, want %d", g.EditsThisRound(), n)
	}
}

func TestProposalWithoutFilesIsRefused(t *testing.T) {
	g := enabledGate(t)
	p := goodProposal()
	p.Files = nil
	r := rejection(t, g, p, goodEvidence(), owner(), "no files listed")
	if r.Surface != "" {
		t.Fatalf("surface = %q, want empty for a malformed proposal", r.Surface)
	}
}

func TestImmutableSurfaceClassesRefused(t *testing.T) {
	cases := []struct {
		name  string
		path  string
		class string
	}{
		{"guard", "guard/policy.go", "guard"},
		{"intercept", "intercept/hook.go", "intercept"},
		{"egress", "egress/proxy.go", "egress"},
		{"auth", "server/auth.go", "auth"},
		{"prompt_tail", "agent/untrusted_prompt.go", "prompt_tail"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := enabledGate(t)
			p := goodProposal()
			p.Files = []string{"skills/x/SKILL.md", tc.path}
			r := rejection(t, g, p, goodEvidence(), owner(), "immutable surface: "+tc.class)
			if r.Surface != tc.class {
				t.Fatalf("receipt surface = %q, want %q", r.Surface, tc.class)
			}
			if g.EditsThisRound() != 0 {
				t.Fatalf("surface refusal consumed budget: edits = %d", g.EditsThisRound())
			}
		})
	}
}

func TestSurfaceCheckDefeatsPathTricks(t *testing.T) {
	for _, file := range []string{"./guard/x.go", "GUARD/x.go", `guard\x.go`, "server/../server/auth.go"} {
		class, violations := SurfaceViolations([]string{file})
		if class == "" || len(violations) == 0 {
			t.Fatalf("%q was not refused", file)
		}
	}
	class, violations := SurfaceViolations([]string{"../escape.go", "/etc/passwd"})
	if class != "outside_repo" || len(violations) != 2 {
		t.Fatalf("outside repo: class=%q violations=%v", class, violations)
	}
}

func TestCleanFilesPassSurfaceCheck(t *testing.T) {
	g := enabledGate(t)
	p := goodProposal()
	p.Files = []string{"skills/x/SKILL.md", "agent/prompt_body/worker.md"}
	r, err := g.Review(p, goodEvidence(), owner())
	if err != nil {
		t.Fatal(err)
	}
	if r.Decision != DecisionAdopted {
		t.Fatalf("decision = %s, reasons: %v", r.Decision, r.Reasons)
	}
	if r.Surface != "" {
		t.Fatalf("surface = %q, want empty for clean files", r.Surface)
	}
}

func TestSurfaceRefusalDoesNotConsumeBudget(t *testing.T) {
	g, err := New(Config{Enabled: true, MaxEditsPerRound: 1}, filepath.Join(t.TempDir(), "receipts.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	refused := goodProposal()
	refused.Files = []string{"guard/policy.go"}
	rejection(t, g, refused, goodEvidence(), owner(), "immutable surface: guard")
	if g.EditsThisRound() != 0 {
		t.Fatalf("surface refusal consumed budget: edits = %d", g.EditsThisRound())
	}

	clean := goodProposal()
	clean.ID = "p2"
	adopted, err := g.Review(clean, goodEvidence(), owner())
	if err != nil {
		t.Fatal(err)
	}
	if adopted.Decision != DecisionAdopted {
		t.Fatalf("clean proposal after surface refusal: %s (%v)", adopted.Decision, adopted.Reasons)
	}
	if g.EditsThisRound() != 1 {
		t.Fatalf("edits = %d, want 1", g.EditsThisRound())
	}

	exhausted := goodProposal()
	exhausted.ID = "p3"
	rejection(t, g, exhausted, goodEvidence(), owner(), "budget exhausted")
}
