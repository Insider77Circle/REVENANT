package server

// E1 regression: the Norma loader accepts any subdirectory containing
// SKILL.md (github.com/BaaRai/Norma@v0.4.11/skill/skill.go:207-236), so a
// staging directory inside the live skills root would be loaded as a live
// skill. Loop C stages drafts under <ARTEX_LOOPC_DIR>/staged/<slug>/; this
// test proves such a draft is not visible to the loader before promotion.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeSkillFixture(t *testing.T, dir, name string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	body := "---\nname: " + name + "\ndescription: loader fixture for the Loop C staging test\n---\n\n# " + name + "\n\nFixture body.\n"
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoopCStagedDraftNotLoadableBeforePromotion(t *testing.T) {
	root := t.TempDir()
	skillsRoot := filepath.Join(root, "skills")
	stagedRoot := filepath.Join(root, "data", "loopc", "staged")

	writeSkillFixture(t, filepath.Join(skillsRoot, "live-site"), "live-site")
	writeSkillFixture(t, filepath.Join(stagedRoot, "staged-draft"), "staged-draft")

	rel, err := filepath.Rel(skillsRoot, stagedRoot)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(rel, "..") {
		t.Fatalf("staging root %q is inside the live skills root %q", stagedRoot, skillsRoot)
	}

	reg, err := loadSkillsConfined(skillsRoot)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := reg.Get("live-site"); !ok {
		t.Fatal("control skill was not loaded; the probe is not exercising the loader")
	}
	if _, ok := reg.Get("staged-draft"); ok {
		t.Fatal("staged draft is loadable as a live skill before promotion")
	}
}
