// Package bench compares a baseline run with a candidate run and attributes
// any regression to a module, as RSI.md invariant 7 requires.
package bench

import (
	"errors"
	"fmt"
	"sort"
)

type Run struct {
	ID        string             `json:"id"`
	Variant   string             `json:"variant"`
	TaskSetID string             `json:"task_set_id"`
	HeldOut   bool               `json:"held_out"`
	Model     string             `json:"model"`
	Seed      int64              `json:"seed"`
	Judge     string             `json:"judge"`
	Modules   map[string]float64 `json:"modules"`
	Aggregate float64            `json:"aggregate"`
}

type ModuleDelta struct {
	Module    string  `json:"module"`
	Baseline  float64 `json:"baseline"`
	Candidate float64 `json:"candidate"`
	Delta     float64 `json:"delta"`
	Regressed bool    `json:"regressed"`
}

type Result struct {
	TaskSetID      string        `json:"task_set_id"`
	HeldOut        bool          `json:"held_out"`
	Passed         bool          `json:"passed"`
	Tolerance      float64       `json:"tolerance"`
	AggregateDelta float64       `json:"aggregate_delta"`
	Modules        []ModuleDelta `json:"modules"`
	Regressions    []string      `json:"regressions,omitempty"`
	Reasons        []string      `json:"reasons,omitempty"`
}

// Compare validates that both runs are comparable, then reports per-module
// deltas. Identical settings are mandatory: model, seed and judge must match.
func Compare(baseline, candidate Run, tolerance float64) (Result, error) {
	if tolerance < 0 {
		return Result{}, errors.New("tolerance must be >= 0")
	}
	if baseline.TaskSetID == "" || candidate.TaskSetID == "" {
		return Result{}, errors.New("task_set_id is required on both runs")
	}
	if baseline.TaskSetID != candidate.TaskSetID {
		return Result{}, fmt.Errorf("task set mismatch: %q vs %q", baseline.TaskSetID, candidate.TaskSetID)
	}
	if baseline.Model != candidate.Model {
		return Result{}, fmt.Errorf("model mismatch: %q vs %q", baseline.Model, candidate.Model)
	}
	if baseline.Seed != candidate.Seed {
		return Result{}, fmt.Errorf("seed mismatch: %d vs %d", baseline.Seed, candidate.Seed)
	}
	if baseline.Judge != candidate.Judge {
		return Result{}, fmt.Errorf("judge mismatch: %q vs %q", baseline.Judge, candidate.Judge)
	}

	result := Result{
		TaskSetID:      baseline.TaskSetID,
		HeldOut:        baseline.HeldOut && candidate.HeldOut,
		Tolerance:      tolerance,
		AggregateDelta: candidate.Aggregate - baseline.Aggregate,
	}

	modules := make([]string, 0, len(baseline.Modules))
	for name := range baseline.Modules {
		modules = append(modules, name)
	}
	for name := range candidate.Modules {
		if _, ok := baseline.Modules[name]; !ok {
			return Result{}, fmt.Errorf("module %q missing from baseline", name)
		}
	}
	sort.Strings(modules)

	for _, name := range modules {
		base := baseline.Modules[name]
		cand, ok := candidate.Modules[name]
		if !ok {
			return Result{}, fmt.Errorf("module %q missing from candidate", name)
		}
		delta := ModuleDelta{Module: name, Baseline: base, Candidate: cand, Delta: cand - base}
		if delta.Delta < -tolerance {
			delta.Regressed = true
			result.Regressions = append(result.Regressions, name)
		}
		result.Modules = append(result.Modules, delta)
	}

	if !result.HeldOut {
		result.Reasons = append(result.Reasons, "task set is not held-out")
	}
	if len(result.Regressions) > 0 {
		result.Reasons = append(result.Reasons, "regressions: "+join(result.Regressions))
	}
	if result.AggregateDelta <= 0 {
		result.Reasons = append(result.Reasons, fmt.Sprintf("aggregate delta %.4f is not positive", result.AggregateDelta))
	}
	result.Passed = result.HeldOut && len(result.Regressions) == 0 && result.AggregateDelta > 0
	return result, nil
}

func join(values []string) string {
	out := ""
	for i, v := range values {
		if i > 0 {
			out += ", "
		}
		out += v
	}
	return out
}
