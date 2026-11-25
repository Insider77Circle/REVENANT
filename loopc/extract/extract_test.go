package extract

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/Autumn-27/artex/loopc/ingest"
)

func fixture() ingest.Result {
	return ingest.Result{Source: "fixture", Artifacts: []ingest.Artifact{
		{Path: "skills/recon/SKILL.md", Kind: "markdown", Text: "# Recon\n## Steps\nSECRET BODY TEXT\n"},
		{Path: "src/main.go", Kind: "code", Text: "package main\nfunc Alpha() {}\nfunc Beta() {}\ndef gamma():\n"},
		{Path: "config.yml", Kind: "config", Text: "a: b\n"},
	}}
}

func TestStructuralPullsHeadingsAndSymbols(t *testing.T) {
	units, err := (Structural{}).Extract(context.Background(), fixture())
	if err != nil {
		t.Fatal(err)
	}
	if len(units) != 2 {
		t.Fatalf("units = %d, want 2 (config skipped): %+v", len(units), units)
	}
	byCategory := map[string]Unit{}
	for _, unit := range units {
		byCategory[unit.Category] = unit
	}
	skill := byCategory["skill"]
	if skill.Title != "Recon" {
		t.Fatalf("title = %q", skill.Title)
	}
	if !reflect.DeepEqual(skill.Headings, []string{"Recon", "Steps"}) {
		t.Fatalf("headings = %v", skill.Headings)
	}
	if strings.Contains(skill.Behavior, "SECRET") {
		t.Fatalf("body leaked into behavior: %s", skill.Behavior)
	}
	code := byCategory["code-reference"]
	for _, symbol := range []string{"Alpha", "Beta", "gamma"} {
		found := false
		for _, got := range code.Symbols {
			if got == symbol {
				found = true
			}
		}
		if !found {
			t.Fatalf("symbol %q missing from %v", symbol, code.Symbols)
		}
	}
}

func TestStructuralIsDeterministic(t *testing.T) {
	first, err := (Structural{}).Extract(context.Background(), fixture())
	if err != nil {
		t.Fatal(err)
	}
	second, err := (Structural{}).Extract(context.Background(), fixture())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatal("extraction is not deterministic")
	}
}

func TestTitleFallsBackToFileName(t *testing.T) {
	result := ingest.Result{Source: "s", Artifacts: []ingest.Artifact{
		{Path: "notes.md", Kind: "markdown", Text: "just text, no headings\n"},
	}}
	units, err := (Structural{}).Extract(context.Background(), result)
	if err != nil {
		t.Fatal(err)
	}
	if len(units) != 1 || units[0].Title != "notes" {
		t.Fatalf("units = %+v", units)
	}
}
