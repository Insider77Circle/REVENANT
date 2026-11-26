// Runner orchestrates a paired benchmark: the same held-out tasks run once
// against the baseline arm and once against the candidate arm, with identical
// model, profile, seed, judge and budget. The metrics are handed to Compare,
// which attributes any regression to a module.
//
// Live execution is deliberately not implemented here. The production executor
// will drive a real ARTEX server (PostgreSQL-backed) and read task outcomes; on
// a host without that environment the runner reports ErrNoExecutor and produces
// no evidence rather than inventing numbers.
package bench

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// ErrNoExecutor is returned when no live executor is configured. Callers must
// treat it as "no evidence", never as a pass.
var ErrNoExecutor = errors.New("no live executor configured")

const (
	VariantBaseline  = "baseline"
	VariantCandidate = "candidate"
)

type Task struct {
	ID     string `json:"id"`
	Module string `json:"module"`
}

type TaskSet struct {
	ID      string `json:"id"`
	HeldOut bool   `json:"held_out"`
	Tasks   []Task `json:"tasks"`
}

// Settings are the parameters both arms must share. Profile and Budget are
// carried for the live executor (task profile and cost cap); Compare enforces
// the model, seed and judge.
type Settings struct {
	Model   string `json:"model"`
	Profile string `json:"profile"`
	Seed    int64  `json:"seed"`
	Judge   string `json:"judge"`
	Budget  int    `json:"budget"`
}

type Request struct {
	Variant   string `json:"variant"`
	TaskSetID string `json:"task_set_id"`
	HeldOut   bool   `json:"held_out"`
	Model     string `json:"model"`
	Profile   string `json:"profile"`
	Seed      int64  `json:"seed"`
	Judge     string `json:"judge"`
	Budget    int    `json:"budget"`
	Tasks     []Task `json:"tasks"`
}

// Executor runs one arm of a paired benchmark. A future production executor
// will start each task on a live ARTEX server and read GET /api/tasks/{id}/outcome;
// this package only defines the seam.
type Executor interface {
	Execute(ctx context.Context, req Request) (Run, error)
}

type Runner struct {
	Executor  Executor
	Tolerance float64
}

// Run executes both arms and compares them. It never invents evidence: with no
// executor it returns ErrNoExecutor and a zero Result.
func (r Runner) Run(ctx context.Context, set TaskSet, settings Settings) (Result, error) {
	if r.Executor == nil {
		return Result{}, ErrNoExecutor
	}
	if r.Tolerance < 0 {
		return Result{}, errors.New("tolerance must be >= 0")
	}
	if strings.TrimSpace(set.ID) == "" {
		return Result{}, errors.New("task set id is required")
	}
	if len(set.Tasks) == 0 {
		return Result{}, errors.New("task set is empty")
	}
	modules := map[string]bool{}
	for _, task := range set.Tasks {
		if strings.TrimSpace(task.ID) == "" {
			return Result{}, errors.New("task id is required")
		}
		if strings.TrimSpace(task.Module) == "" {
			return Result{}, fmt.Errorf("task %q has no module for attribution", task.ID)
		}
		modules[task.Module] = true
	}
	if len(modules) == 0 {
		return Result{}, errors.New("task set has no modules")
	}

	baseReq := Request{
		Variant: VariantBaseline, TaskSetID: set.ID, HeldOut: set.HeldOut,
		Model: settings.Model, Profile: settings.Profile, Seed: settings.Seed,
		Judge: settings.Judge, Budget: settings.Budget, Tasks: set.Tasks,
	}
	candReq := baseReq
	candReq.Variant = VariantCandidate

	baseline, err := r.Executor.Execute(ctx, baseReq)
	if err != nil {
		return Result{}, fmt.Errorf("baseline arm: %w", err)
	}
	candidate, err := r.Executor.Execute(ctx, candReq)
	if err != nil {
		return Result{}, fmt.Errorf("candidate arm: %w", err)
	}
	// A mislabelled or swapped result would let a regression masquerade as the
	// baseline, so the arm label is part of the contract.
	if baseline.Variant != VariantBaseline {
		return Result{}, fmt.Errorf("baseline arm returned variant %q", baseline.Variant)
	}
	if candidate.Variant != VariantCandidate {
		return Result{}, fmt.Errorf("candidate arm returned variant %q", candidate.Variant)
	}
	return Compare(baseline, candidate, r.Tolerance)
}
