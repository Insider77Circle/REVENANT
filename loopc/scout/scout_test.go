package scout

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func write(t *testing.T, root, rel, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func fixture(t *testing.T) (string, string) {
	t.Helper()
	base := t.TempDir()
	fork := t.TempDir()
	write(t, base, "skills/a.md", "old")
	write(t, base, "agent/prompts/base.md", "prompt")
	write(t, base, "guard/gate.go", "gate")
	write(t, base, "README.md", "same")

	write(t, fork, "skills/a.md", "new")
	write(t, fork, "skills/b.md", "brand new")
	write(t, fork, "guard/gate.go", "gate changed")
	write(t, fork, "README.md", "same")
	return base, fork
}

func TestDiffClassifiesAndCounts(t *testing.T) {
	base, fork := fixture(t)
	result, err := Diff(base, fork)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Deltas) != 4 {
		t.Fatalf("deltas = %d, want 4: %+v", len(result.Deltas), result.Deltas)
	}
	if result.IgnoredImmutable != 1 {
		t.Fatalf("ignored immutable = %d, want 1", result.IgnoredImmutable)
	}
	if result.IgnoredOther != 0 {
		t.Fatalf("ignored other = %d, want 0", result.IgnoredOther)
	}
	if len(result.Candidates) != 2 {
		t.Fatalf("candidates = %d, want 2: %+v", len(result.Candidates), result.Candidates)
	}
	byModule := map[string]Candidate{}
	for _, c := range result.Candidates {
		byModule[c.Module] = c
	}
	skill, ok := byModule["skill_markdown"]
	if !ok || len(skill.Files) != 2 {
		t.Fatalf("skill candidate = %+v", skill)
	}
	prompt, ok := byModule["prompt_body"]
	if !ok || len(prompt.Files) != 1 {
		t.Fatalf("prompt candidate = %+v", prompt)
	}
}

func TestContentNeverLeaksIntoCandidates(t *testing.T) {
	base := t.TempDir()
	fork := t.TempDir()
	write(t, base, "skills/x.md", "harmless")
	write(t, fork, "skills/x.md", "SECRET_TOKEN_XYZ payload")
	result, err := Diff(base, fork)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range result.Candidates {
		if strings.Contains(c.Behavior, "SECRET_TOKEN_XYZ") || strings.Contains(c.Title, "SECRET_TOKEN_XYZ") {
			t.Fatalf("content leaked into candidate: %+v", c)
		}
		for _, f := range c.Files {
			if strings.Contains(f, "SECRET") {
				t.Fatalf("content leaked into file list: %s", f)
			}
		}
	}
}

func TestDiffIsDeterministic(t *testing.T) {
	base, fork := fixture(t)
	first, err := Diff(base, fork)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Diff(base, fork)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatal("diff is not deterministic")
	}
}

func TestMissingPathIsAnError(t *testing.T) {
	if _, err := Diff(filepath.Join(t.TempDir(), "nope"), t.TempDir()); err == nil {
		t.Fatal("expected error for missing baseline")
	}
}

func TestClassify(t *testing.T) {
	cases := []struct {
		path      string
		module    string
		immutable bool
		editable  bool
	}{
		{"guard/gate.go", "immutable", true, false},
		{"intercept/approve.go", "immutable", true, false},
		{"server/auth.go", "immutable", true, false},
		{"skills/recon/SKILL.md", "skill_markdown", false, true},
		{"agent/prompts/base.md", "prompt_body", false, true},
		{"agent/tools.go", "tool_description", false, true},
		{"web/src/app/page.tsx", "other", false, false},
	}
	for _, tc := range cases {
		module, immutable, editable := Classify(tc.path)
		if module != tc.module || immutable != tc.immutable || editable != tc.editable {
			t.Fatalf("%s -> (%s,%v,%v), want (%s,%v,%v)", tc.path, module, immutable, editable, tc.module, tc.immutable, tc.editable)
		}
	}
}
