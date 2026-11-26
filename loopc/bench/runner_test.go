package bench

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
)

type recordingExecutor struct {
	requests  []Request
	baseline  float64
	candidate float64
	label     string
}

func (e *recordingExecutor) Execute(ctx context.Context, req Request) (Run, error) {
	e.requests = append(e.requests, req)
	score := e.baseline
	if req.Variant == VariantCandidate {
		score = e.candidate
	}
	variant := req.Variant
	if e.label != "" {
		variant = e.label
	}
	return Run{
		ID: variant, Variant: variant, TaskSetID: req.TaskSetID, HeldOut: req.HeldOut,
		Model: req.Model, Seed: req.Seed, Judge: req.Judge,
		Modules: map[string]float64{"skill": score}, Aggregate: score,
	}, nil
}

func heldOutSet() TaskSet {
	return TaskSet{
		ID: "heldout-d", HeldOut: true,
		Tasks: []Task{{ID: "task-1", Module: "skill"}, {ID: "task-2", Module: "skill"}},
	}
}

func TestRunnerWithoutExecutorReportsNoEvidence(t *testing.T) {
	result, err := Runner{}.Run(context.Background(), heldOutSet(), Settings{Model: "m"})
	if !errors.Is(err, ErrNoExecutor) {
		t.Fatalf("err = %v, want ErrNoExecutor", err)
	}
	if err.Error() != "no live executor configured" {
		t.Fatalf("err text = %q", err.Error())
	}
	if result.Passed || result.TaskSetID != "" || len(result.Modules) != 0 || result.AggregateDelta != 0 {
		t.Fatalf("runner produced evidence without an executor: %+v", result)
	}
}

func TestRunnerRunsPairedArmsWithIdenticalSettings(t *testing.T) {
	exec := &recordingExecutor{baseline: 0.5, candidate: 0.7}
	runner := Runner{Executor: exec, Tolerance: 0.05}
	settings := Settings{Model: "m1", Profile: "profile-a", Seed: 42, Judge: "judge-v1", Budget: 100}

	result, err := runner.Run(context.Background(), heldOutSet(), settings)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Passed || len(result.Regressions) != 0 {
		t.Fatalf("result = %+v", result)
	}
	if len(exec.requests) != 2 {
		t.Fatalf("executor called %d times, want 2", len(exec.requests))
	}
	base, cand := exec.requests[0], exec.requests[1]
	if base.Variant != VariantBaseline || cand.Variant != VariantCandidate {
		t.Fatalf("variants = %q, %q", base.Variant, cand.Variant)
	}
	base.Variant, cand.Variant = "", ""
	if !reflect.DeepEqual(base, cand) {
		t.Fatalf("arms ran with different settings:\n baseline: %+v\n candidate: %+v", base, cand)
	}
	if base.Model != "m1" || base.Profile != "profile-a" || base.Seed != 42 || base.Judge != "judge-v1" || base.Budget != 100 {
		t.Fatalf("settings not carried: %+v", base)
	}
}

func TestRunnerRejectsMislabelledArm(t *testing.T) {
	exec := &recordingExecutor{baseline: 0.5, candidate: 0.7, label: VariantBaseline}
	_, err := (Runner{Executor: exec, Tolerance: 0.05}).Run(context.Background(), heldOutSet(), Settings{Model: "m1"})
	if err == nil || !strings.Contains(err.Error(), "candidate arm returned variant") {
		t.Fatalf("err = %v", err)
	}
}

func TestRunnerRejectsTaskWithoutModule(t *testing.T) {
	exec := &recordingExecutor{baseline: 0.5, candidate: 0.7}
	set := TaskSet{ID: "s", HeldOut: true, Tasks: []Task{{ID: "task-1"}}}
	_, err := (Runner{Executor: exec, Tolerance: 0.05}).Run(context.Background(), set, Settings{Model: "m1"})
	if err == nil || !strings.Contains(err.Error(), "no module") {
		t.Fatalf("err = %v", err)
	}
	if len(exec.requests) != 0 {
		t.Fatalf("executor ran %d arms for an invalid task set", len(exec.requests))
	}
}
