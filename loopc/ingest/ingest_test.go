package ingest

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, root, rel string, data []byte) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDirSourceBuildsAManifest(t *testing.T) {
	root := t.TempDir()
	write(t, root, "skills/a.md", []byte("# Recon\nbody\n"))
	write(t, root, "src/main.go", []byte("package main\nfunc main() {}\n"))
	write(t, root, "blob.bin", []byte{0x89, 0x00, 0x01, 0x02})
	write(t, root, "notes.md", []byte("API_KEY=abcdefghijklmnopqrstuvwxyz012345\n"))

	result, err := DirSource{Name: "fixture", Root: root}.Fetch(context.Background(), DefaultLimits())
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Artifacts) != 3 {
		t.Fatalf("artifacts = %d, want 3 (binary skipped): %+v", len(result.Artifacts), result.Artifacts)
	}
	if len(result.Skipped) != 1 {
		t.Fatalf("skipped = %v", result.Skipped)
	}
	byPath := map[string]Artifact{}
	for _, artifact := range result.Artifacts {
		byPath[artifact.Path] = artifact
	}
	md, ok := byPath["skills/a.md"]
	if !ok || md.Language != "markdown" || md.Kind != "markdown" {
		t.Fatalf("markdown artifact = %+v", md)
	}
	code, ok := byPath["src/main.go"]
	if !ok || code.Language != "go" || code.Kind != "code" {
		t.Fatalf("code artifact = %+v", code)
	}
	notes := byPath["notes.md"]
	if notes.Excerpt != "[redacted]" {
		t.Fatalf("secret excerpt = %q, want [redacted]", notes.Excerpt)
	}
	if notes.Text != "" {
		t.Fatal("text should be withheld when a secret is present")
	}
	if result.Artifacts[0].Path != "notes.md" || result.Artifacts[1].Path != "skills/a.md" {
		t.Fatalf("artifacts not sorted: %+v", result.Artifacts)
	}
}

func TestLimitsStopWithoutFailing(t *testing.T) {
	root := t.TempDir()
	write(t, root, "a.md", []byte("# A\n"))
	write(t, root, "b.md", []byte("# B\n"))
	write(t, root, "c.md", []byte("# C\n"))
	limits := DefaultLimits()
	limits.MaxFiles = 1
	result, err := DirSource{Name: "fixture", Root: root}.Fetch(context.Background(), limits)
	if err != nil {
		t.Fatalf("limit should not be fatal: %v", err)
	}
	if len(result.Artifacts) != 1 {
		t.Fatalf("artifacts = %d, want 1", len(result.Artifacts))
	}
}

func TestMissingRootIsAnError(t *testing.T) {
	if _, err := (DirSource{Name: "x", Root: filepath.Join(t.TempDir(), "nope")}).Fetch(context.Background(), DefaultLimits()); err == nil {
		t.Fatal("expected error for missing root")
	}
}
func TestSymlinksAreSkipped(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	outsideFile := filepath.Join(outside, "outside.md")
	if err := os.WriteFile(outsideFile, []byte("# outside\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	write(t, root, "skills/a.md", []byte("# A\n"))
	if err := os.Symlink(outsideFile, filepath.Join(root, "link.md")); err != nil {
		t.Skipf("symlink unsupported: %v", err)
	}

	result, err := DirSource{Name: "fixture", Root: root}.Fetch(context.Background(), DefaultLimits())
	if err != nil {
		t.Fatal(err)
	}
	for _, artifact := range result.Artifacts {
		if artifact.Path == "link.md" {
			t.Fatal("symlink was followed")
		}
	}
	found := false
	for _, skip := range result.Skipped {
		if strings.Contains(skip, "link.md (symlink)") {
			found = true
		}
	}
	if !found {
		t.Fatalf("skipped = %v", result.Skipped)
	}
}

func TestLicenseDetectionFromBsdText(t *testing.T) {
	bsd3 := "Redistributions of source code must retain the above copyright notice, this list of conditions." + "\n" + "Neither the name of Google Inc. nor the names of its contributors may be used to endorse." + "\n"
	if got := LicenseFromArtifacts([]Artifact{{Path: "LICENSE", Kind: "text", Text: bsd3}}); got != "BSD-3-Clause" {
		t.Fatalf("bsd3 = %q", got)
	}
	bsd2 := "Redistributions of source code must retain the above copyright notice, this list of conditions." + "\n"
	if got := LicenseFromArtifacts([]Artifact{{Path: "LICENSE", Kind: "text", Text: bsd2}}); got != "BSD-2-Clause" {
		t.Fatalf("bsd2 = %q", got)
	}
	if got := LicenseFromArtifacts([]Artifact{{Path: "LICENSE", Kind: "text", Text: "CC0 1.0 Universal"}}); got != "CC0-1.0" {
		t.Fatalf("cc0 = %q", got)
	}
}
