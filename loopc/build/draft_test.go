package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Autumn-27/artex/loopc/extract"
)

func fixtureUnit() extract.Unit {
	return extract.Unit{
		ID: "unit-1", Title: "Privilege Escalation Path Review",
		Behavior: "review a target for privilege escalation paths before exploitation",
		Category: "documentation", Artifacts: []string{"docs/technique.md"},
		Confidence: 0.4, ExtractedBy: "structural",
	}
}

func fixtureSource() Source {
	return Source{
		Repo: "golang/example", Commit: strings.Repeat("a", 40),
		Path: "docs/technique.md", License: "BSD-3-Clause",
	}
}

func fixtureBuilder(t *testing.T) Builder {
	t.Helper()
	return Builder{
		SkillDir: filepath.Join(t.TempDir(), "skills"),
		Now:      func() time.Time { return time.Unix(1700000000, 0).UTC() },
	}
}

func hasFailure(draft Draft, name string) bool {
	for _, failed := range draft.Failed() {
		if failed == name {
			return true
		}
	}
	return false
}

func TestBuildProducesDeterministicSkillMD(t *testing.T) {
	builder := fixtureBuilder(t)
	first, err := builder.Build(fixtureUnit(), fixtureSource())
	if err != nil {
		t.Fatal(err)
	}
	second, err := builder.Build(fixtureUnit(), fixtureSource())
	if err != nil {
		t.Fatal(err)
	}
	if first.SkillMD != second.SkillMD {
		t.Fatal("identical units produced different SKILL.md bytes")
	}
	if first.SkillSHA256 != second.SkillSHA256 {
		t.Fatalf("hashes differ: %s vs %s", first.SkillSHA256, second.SkillSHA256)
	}

	rootA, rootB := t.TempDir(), t.TempDir()
	dirA, err := WriteStaged(rootA, first)
	if err != nil {
		t.Fatal(err)
	}
	dirB, err := WriteStaged(rootB, second)
	if err != nil {
		t.Fatal(err)
	}
	skillA, _ := os.ReadFile(filepath.Join(dirA, "SKILL.md"))
	skillB, _ := os.ReadFile(filepath.Join(dirB, "SKILL.md"))
	if string(skillA) != string(skillB) {
		t.Fatal("staged SKILL.md bytes differ")
	}
	jsonA, _ := os.ReadFile(filepath.Join(dirA, "draft.json"))
	jsonB, _ := os.ReadFile(filepath.Join(dirB, "draft.json"))
	if string(jsonA) != string(jsonB) {
		t.Fatal("staged draft.json bytes differ with a fixed clock")
	}
}

func TestBuildRejectsUnknownLicence(t *testing.T) {
	source := fixtureSource()
	source.License = "unknown"
	draft, err := fixtureBuilder(t).Build(fixtureUnit(), source)
	if err == nil || !hasFailure(draft, "licence") {
		t.Fatalf("err = %v, failures = %v", err, draft.Failed())
	}
	if draft.LicenseCheck != LicenseCheckUnknown {
		t.Fatalf("licence_check = %q", draft.LicenseCheck)
	}
}

func TestBuildRejectsCopyleftWithCodeBlock(t *testing.T) {
	unit := fixtureUnit()
	unit.Behavior = "run the helper:\n```\ncurl https://example.test\n```"
	source := fixtureSource()
	source.License = "GPL-3.0"
	draft, err := fixtureBuilder(t).Build(unit, source)
	if err == nil || !hasFailure(draft, "code-blocks") {
		t.Fatalf("err = %v, failures = %v", err, draft.Failed())
	}
	if draft.LicenseCheck != LicenseCheckCopyleft {
		t.Fatalf("licence_check = %q, want %q", draft.LicenseCheck, LicenseCheckCopyleft)
	}
}

func TestBuildAllowsCopyleftBehaviourOnlyWithAttribution(t *testing.T) {
	source := fixtureSource()
	source.License = "AGPL-3.0"
	draft, err := fixtureBuilder(t).Build(fixtureUnit(), source)
	if err != nil {
		t.Fatalf("behaviour-only copyleft draft refused: %v (%v)", err, draft.Failed())
	}
	if draft.LicenseCheck != LicenseCheckCopyleft {
		t.Fatalf("licence_check = %q", draft.LicenseCheck)
	}
	for _, want := range []string{source.Repo, source.Commit, source.License} {
		if !strings.Contains(draft.SkillMD, want) {
			t.Fatalf("attribution %q missing from the References section", want)
		}
	}
}

func TestBuildAllowsPermissiveCodeBlockWithinLimit(t *testing.T) {
	unit := fixtureUnit()
	unit.Behavior = "run:\n```\nline one\nline two\n```"
	source := fixtureSource()
	source.License = "MIT"
	draft, err := fixtureBuilder(t).Build(unit, source)
	if err != nil {
		t.Fatalf("permissive draft with two code lines refused: %v (%v)", err, draft.Failed())
	}
	if draft.LicenseCheck != LicenseCheckStandard {
		t.Fatalf("licence_check = %q", draft.LicenseCheck)
	}
}

func TestBuildRejectsSecretInBody(t *testing.T) {
	unit := fixtureUnit()
	unit.Behavior = `store api_key = "supersecretvalue123"`
	draft, err := fixtureBuilder(t).Build(unit, fixtureSource())
	if err == nil || !hasFailure(draft, "secrets") {
		t.Fatalf("err = %v, failures = %v", err, draft.Failed())
	}
}

func TestBuildRejectsHighOverlap(t *testing.T) {
	builder := fixtureBuilder(t)
	first, err := builder.Build(fixtureUnit(), fixtureSource())
	if err != nil {
		t.Fatal(err)
	}
	source := fixtureSource()
	source.Text = first.SkillMD
	draft, err := builder.Build(fixtureUnit(), source)
	if err == nil || !hasFailure(draft, "overlap") {
		t.Fatalf("err = %v, failures = %v", err, draft.Failed())
	}
}

func TestBuildRejectsDuplicateSlug(t *testing.T) {
	builder := fixtureBuilder(t)
	slug, err := SlugFor(fixtureUnit().Title)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(builder.SkillDir, slug), 0o755); err != nil {
		t.Fatal(err)
	}
	draft, err := builder.Build(fixtureUnit(), fixtureSource())
	if err == nil || !hasFailure(draft, "slug-unique") {
		t.Fatalf("err = %v, failures = %v", err, draft.Failed())
	}
}

func TestBuildRejectsIncompleteProvenance(t *testing.T) {
	source := fixtureSource()
	source.Commit = ""
	draft, err := fixtureBuilder(t).Build(fixtureUnit(), source)
	if err == nil || !hasFailure(draft, "provenance") {
		t.Fatalf("err = %v, failures = %v", err, draft.Failed())
	}
}

func TestBuildRejectsOversizedBody(t *testing.T) {
	unit := fixtureUnit()
	unit.Behavior = strings.Repeat("word ", 6000)
	draft, err := fixtureBuilder(t).Build(unit, fixtureSource())
	if err == nil || !hasFailure(draft, "size") {
		t.Fatalf("err = %v, failures = %v", err, draft.Failed())
	}
}

func TestSlugSanitisesTraversal(t *testing.T) {
	slug, err := SlugFor("../../etc/passwd")
	if err != nil {
		t.Fatal(err)
	}
	if strings.ContainsAny(slug, `/\`) || slug != "etc-passwd" {
		t.Fatalf("slug = %q", slug)
	}
	if _, err := WriteStaged(t.TempDir(), Draft{Slug: "../evil", SkillMD: "x"}); err == nil {
		t.Fatal("WriteStaged accepted a traversing slug")
	}
}

func TestSectionAndFrontmatterChecks(t *testing.T) {
	if err := checkSections("## Procedure\n\nstep\n"); err == nil || !strings.Contains(err.Error(), "missing section") {
		t.Fatalf("checkSections err = %v", err)
	}
	document := "## When to use\n\nx\n## Procedure\n\n## Verification\n\nx\n## Boundaries\n\nx\n## References\n\nx\n## Provenance\n\nx\n"
	if err := checkSections(document); err == nil || !strings.Contains(err.Error(), "Procedure section is empty") {
		t.Fatalf("checkSections err = %v", err)
	}
	valid, detail := parsesWithLoader("fixture", "---\nname: fixture\ndescription: a fixture\n---\n\n# fixture\n")
	if !valid {
		t.Fatalf("valid frontmatter rejected: %s", detail)
	}
	wrongName, _ := parsesWithLoader("fixture", "---\nname: other\ndescription: a fixture\n---\n\n# other\n")
	if wrongName {
		t.Fatal("frontmatter name mismatch accepted")
	}
}
