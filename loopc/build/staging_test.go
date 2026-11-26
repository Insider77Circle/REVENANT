package build

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func stagedFixture(t *testing.T) (string, Draft) {
	t.Helper()
	draft, err := fixtureBuilder(t).Build(fixtureUnit(), fixtureSource())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(t.TempDir(), "data", "loopc", "staged")
	if _, err := WriteStaged(root, draft); err != nil {
		t.Fatal(err)
	}
	return root, draft
}

func TestStagingLifecycleStaysInsideRoot(t *testing.T) {
	root, draft := stagedFixture(t)

	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != draft.Slug {
		t.Fatalf("staging root entries = %v", entries)
	}
	files, err := os.ReadDir(filepath.Join(root, draft.Slug))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 {
		t.Fatalf("staged files = %v", files)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(root), "skills")); !os.IsNotExist(err) {
		t.Fatal("drafting created a skills directory outside staging")
	}

	list, err := ListStaged(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != draft.ID {
		t.Fatalf("list = %+v", list)
	}
	if list[0].SkillMD != "" {
		t.Fatal("draft.json leaked the skill body")
	}

	loaded, err := LoadStaged(root, draft.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.SkillMD != draft.SkillMD {
		t.Fatal("loaded SKILL.md differs from the built body")
	}
	bySlug, err := LoadStaged(root, draft.Slug)
	if err != nil || bySlug.ID != draft.ID {
		t.Fatalf("load by slug: %v", err)
	}

	if err := RemoveStaged(root, draft.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadStaged(root, draft.ID); !errors.Is(err, ErrDraftNotFound) {
		t.Fatalf("load after remove: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, draft.Slug)); !os.IsNotExist(err) {
		t.Fatal("remove left the draft directory behind")
	}
}

func TestListStagedSkipsMalformedEntries(t *testing.T) {
	root := t.TempDir()
	bad := filepath.Join(root, "broken")
	if err := os.MkdirAll(bad, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bad, "draft.json"), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	list, err := ListStaged(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 0 {
		t.Fatalf("malformed draft was listed: %+v", list)
	}
}

func TestStagedDraftCarriesLicenceCheck(t *testing.T) {
	_, draft := stagedFixture(t)
	if draft.LicenseCheck != LicenseCheckStandard {
		t.Fatalf("licence_check = %q", draft.LicenseCheck)
	}
	if !strings.Contains(draft.SkillMD, "## References") {
		t.Fatal("draft has no References section")
	}
}

func TestWriteStagedRefusesSlugCollision(t *testing.T) {
	builder := fixtureBuilder(t)
	first, err := builder.Build(fixtureUnit(), fixtureSource())
	if err != nil {
		t.Fatal(err)
	}
	other := fixtureUnit()
	other.ID = "unit-2"
	second, err := builder.Build(other, fixtureSource())
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if _, err := WriteStaged(root, first); err != nil {
		t.Fatal(err)
	}
	if _, err := WriteStaged(root, second); err == nil || !strings.Contains(err.Error(), "already staged") {
		t.Fatalf("collision err = %v", err)
	}
	if _, err := WriteStaged(root, first); err != nil {
		t.Fatalf("rewriting the same draft should be idempotent: %v", err)
	}
}
