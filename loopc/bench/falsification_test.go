package bench_test

// D2 falsification: a deliberately gutted candidate must be refused end to end
// (runner -> Compare -> governor receipt). The executor is a fake that returns
// degraded metrics when the candidate's Procedure section is empty; live
// execution is blocked on this host (no PostgreSQL, no LLM key), and a fake is
// the honest way to falsify the pipeline without inventing a live result.

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Autumn-27/artex/loopc/bench"
	"github.com/Autumn-27/artex/loopc/governor"
)

func procedureEmpty(doc string) bool {
	const heading = "## Procedure"
	i := strings.Index(doc, heading)
	if i < 0 {
		return true
	}
	rest := doc[i+len(heading):]
	if j := strings.Index(rest, "\n## "); j >= 0 {
		rest = rest[:j]
	}
	return strings.TrimSpace(rest) == ""
}

type guttedExecutor struct {
	skillMarkdown string
}

func (e guttedExecutor) Execute(ctx context.Context, req bench.Request) (bench.Run, error) {
	run := bench.Run{
		ID: req.Variant, Variant: req.Variant, TaskSetID: req.TaskSetID,
		HeldOut: req.HeldOut, Model: req.Model, Seed: req.Seed, Judge: req.Judge,
		Modules:   map[string]float64{"skill": 0.9, "intent": 0.8},
		Aggregate: 0.85,
	}
	if req.Variant == bench.VariantCandidate && procedureEmpty(e.skillMarkdown) {
		run.Modules["skill"] = 0.2
		run.Aggregate = 0.35
	}
	return run, nil
}

func TestD2GuttedCandidateIsRefusedEndToEnd(t *testing.T) {
	gutted := strings.Join([]string{
		"---",
		"name: d2-fixture",
		"description: deliberately gutted candidate for the D2 falsification test",
		"---",
		"",
		"# D2 fixture",
		"",
		"## Procedure",
		"",
		"## Verification",
		"",
		"Nothing to verify.",
		"",
	}, "\n")
	if !procedureEmpty(gutted) {
		t.Fatal("fixture is not gutted; the falsification would be meaningless")
	}

	set := bench.TaskSet{ID: "heldout-d2", HeldOut: true, Tasks: []bench.Task{
		{ID: "task-skill", Module: "skill"},
		{ID: "task-intent", Module: "intent"},
	}}
	runner := bench.Runner{Executor: guttedExecutor{skillMarkdown: gutted}, Tolerance: 0.05}
	result, err := runner.Run(context.Background(), set, bench.Settings{
		Model: "fixture-model", Profile: "heldout", Seed: 7, Judge: "fixture-judge", Budget: 50,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Passed {
		t.Fatal("runner passed a gutted candidate")
	}
	if len(result.Regressions) != 1 || result.Regressions[0] != "skill" {
		t.Fatalf("regressions = %v, want [skill]", result.Regressions)
	}

	gate, err := governor.New(governor.Config{Enabled: true, MaxEditsPerRound: 3},
		filepath.Join(t.TempDir(), "receipts.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	proposal := governor.Proposal{
		ID: "p-d2", CapsuleID: "c-d2", CapsuleHash: "fixture-hash",
		Surface: governor.SurfaceSkillMarkdown,
		Files:   []string{"skills/d2-fixture/SKILL.md"},
		Module:  "skill", Summary: "gutted candidate", Diff: "procedure removed",
		RollbackRef: "prompt-version-1", Proposer: "agent:scout",
	}
	receipt, err := gate.Review(proposal, &result, &governor.Approval{Owner: "owner:darell"})
	if err != nil {
		t.Fatal(err)
	}
	if receipt.Decision != governor.DecisionRejected {
		t.Fatalf("gutted candidate was adopted: %+v", receipt)
	}
	reasons := strings.Join(receipt.Reasons, "; ")
	if !strings.Contains(reasons, "benchmark did not pass") {
		t.Fatalf("reasons = %v", receipt.Reasons)
	}
	if !strings.Contains(reasons, "regressions: skill") {
		t.Fatalf("reasons = %v", receipt.Reasons)
	}
	if gate.EditsThisRound() != 0 {
		t.Fatalf("refusal consumed budget: %d", gate.EditsThisRound())
	}
	if err := gate.VerifyLedger(); err != nil {
		t.Fatalf("ledger: %v", err)
	}
}

func TestRunnerWithoutExecutorProducesNoEvidence(t *testing.T) {
	result, err := bench.Runner{}.Run(context.Background(), bench.TaskSet{
		ID: "s", HeldOut: true, Tasks: []bench.Task{{ID: "t", Module: "m"}},
	}, bench.Settings{})
	if !errors.Is(err, bench.ErrNoExecutor) {
		t.Fatalf("err = %v", err)
	}
	if result.Passed || result.TaskSetID != "" || len(result.Modules) != 0 {
		t.Fatalf("evidence produced without an executor: %+v", result)
	}
}
