package bench

import (
	"strings"
	"testing"
)

func base() Run {
	return Run{
		ID: "b", Variant: "baseline", TaskSetID: "heldout-1", HeldOut: true,
		Model: "model-x", Seed: 42, Judge: "judge-y",
		Modules: map[string]float64{"prompt": 5, "skill": 4}, Aggregate: 9,
	}
}

func candidate() Run {
	r := base()
	r.ID = "c"
	r.Variant = "candidate"
	return r
}

func TestImprovementPasses(t *testing.T) {
	c := candidate()
	c.Modules = map[string]float64{"prompt": 6, "skill": 5}
	c.Aggregate = 11
	result, err := Compare(base(), c, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Passed {
		t.Fatalf("expected pass, reasons: %v", result.Reasons)
	}
	if result.AggregateDelta != 2 {
		t.Fatalf("aggregate delta = %v", result.AggregateDelta)
	}
}

func TestRegressionIsAttributedToModule(t *testing.T) {
	c := candidate()
	c.Modules = map[string]float64{"prompt": 6, "skill": 3}
	c.Aggregate = 10
	result, err := Compare(base(), c, 0)
	if err != nil {
		t.Fatal(err)
	}
	if result.Passed {
		t.Fatal("regression should not pass")
	}
	if len(result.Regressions) != 1 || result.Regressions[0] != "skill" {
		t.Fatalf("regressions = %v, want [skill]", result.Regressions)
	}
}

func TestToleranceAllowsSmallDip(t *testing.T) {
	c := candidate()
	c.Modules = map[string]float64{"prompt": 6, "skill": 3.95}
	c.Aggregate = 11
	result, err := Compare(base(), c, 0.1)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Passed {
		t.Fatalf("small dip within tolerance should pass, reasons: %v", result.Reasons)
	}
}

func TestHeldOutIsRequired(t *testing.T) {
	b := base()
	b.HeldOut = false
	c := candidate()
	c.HeldOut = false
	c.Modules = map[string]float64{"prompt": 9, "skill": 9}
	c.Aggregate = 18
	result, err := Compare(b, c, 0)
	if err != nil {
		t.Fatal(err)
	}
	if result.Passed {
		t.Fatal("non-held-out evidence must not pass")
	}
	if !strings.Contains(strings.Join(result.Reasons, "; "), "not held-out") {
		t.Fatalf("reasons = %v", result.Reasons)
	}
}

func TestMismatchedSeedIsRejected(t *testing.T) {
	c := candidate()
	c.Seed = 43
	if _, err := Compare(base(), c, 0); err == nil {
		t.Fatal("expected seed mismatch error")
	}
}

func TestMissingModuleIsRejected(t *testing.T) {
	c := candidate()
	c.Modules = map[string]float64{"prompt": 6}
	if _, err := Compare(base(), c, 0); err == nil {
		t.Fatal("expected module set mismatch error")
	}
}
