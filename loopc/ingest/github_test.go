package ingest

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

type tarEntry struct {
	Name     string
	Body     string
	Typeflag byte
}

func makeArchive(t *testing.T, entries []tarEntry) []byte {
	t.Helper()
	var buffer bytes.Buffer
	gzipWriter := gzip.NewWriter(&buffer)
	tarWriter := tar.NewWriter(gzipWriter)
	for _, entry := range entries {
		flag := entry.Typeflag
		if flag == 0 {
			flag = tar.TypeReg
		}
		header := &tar.Header{Name: entry.Name, Mode: 0o644, Size: int64(len(entry.Body)), Typeflag: flag}
		if flag == tar.TypeSymlink {
			header.Linkname = "/etc/passwd"
			header.Size = 0
		}
		if err := tarWriter.WriteHeader(header); err != nil {
			t.Fatal(err)
		}
		if flag == tar.TypeReg {
			if _, err := tarWriter.Write([]byte(entry.Body)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := tarWriter.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gzipWriter.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func allowHost(t *testing.T, rawURL string) {
	t.Helper()
	parsed, err := url.Parse(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	host := parsed.Hostname()
	AllowedDownloadHosts[host] = true
	t.Cleanup(func() { delete(AllowedDownloadHosts, host) })
}

func TestGitHubSourceFetchesPinnedCommit(t *testing.T) {
	sha := strings.Repeat("a", 40)
	archive := makeArchive(t, []tarEntry{
		{Name: "repo-" + sha + "/LICENSE", Body: "MIT License\n\nPermission is hereby granted, free of charge..."},
		{Name: "repo-" + sha + "/skills/recon/SKILL.md", Body: "# Recon\n## Steps\n"},
		{Name: "repo-" + sha + "/src/main.go", Body: "package main\nfunc Main() {}\n"},
		{Name: "repo-" + sha + "/.github/workflows/ci.yml", Body: "on: push\n"},
	})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		want := "/o/r/tar.gz/" + sha
		if r.URL.Path != want {
			t.Errorf("path = %q, want %q", r.URL.Path, want)
		}
		w.Header().Set("Content-Type", "application/gzip")
		_, _ = w.Write(archive)
	}))
	defer server.Close()
	allowHost(t, server.URL)

	result, err := GitHubSource{Name: "fixture", Repo: "o/r", Commit: sha, BaseURL: server.URL}.Fetch(context.Background(), DefaultLimits())
	if err != nil {
		t.Fatal(err)
	}
	if result.Kind != "github" || result.Commit != sha || result.License != "MIT" {
		t.Fatalf("result = %+v", result)
	}
	if len(result.Artifacts) != 3 {
		t.Fatalf("artifacts = %d, want 3: %+v", len(result.Artifacts), result.Artifacts)
	}
	for _, artifact := range result.Artifacts {
		if strings.HasPrefix(artifact.Path, "repo-") {
			t.Fatalf("archive prefix not stripped: %s", artifact.Path)
		}
	}
}

func TestGitHubRequiresFullSHA(t *testing.T) {
	_, err := GitHubSource{Repo: "o/r", Commit: "main"}.Fetch(context.Background(), DefaultLimits())
	if err == nil || !strings.Contains(err.Error(), "40-character") {
		t.Fatalf("err = %v", err)
	}
}

func TestGitHubRejectsNonAllowlistedHost(t *testing.T) {
	_, err := GitHubSource{Repo: "o/r", Commit: strings.Repeat("a", 40), BaseURL: "https://example.com"}.Fetch(context.Background(), DefaultLimits())
	if err == nil || !strings.Contains(err.Error(), "allowlisted") {
		t.Fatalf("err = %v", err)
	}
}

func TestGitHubRejectsZipSlip(t *testing.T) {
	sha := strings.Repeat("a", 40)
	archive := makeArchive(t, []tarEntry{{Name: "repo-" + sha + "/../evil.md", Body: "# evil\n"}})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(archive) }))
	defer server.Close()
	allowHost(t, server.URL)
	_, err := GitHubSource{Repo: "o/r", Commit: sha, BaseURL: server.URL}.Fetch(context.Background(), DefaultLimits())
	if err == nil || !strings.Contains(err.Error(), "unsafe archive path") {
		t.Fatalf("err = %v", err)
	}
}

func TestGitHubSkipsSymlinkEntries(t *testing.T) {
	sha := strings.Repeat("a", 40)
	archive := makeArchive(t, []tarEntry{
		{Name: "repo-" + sha + "/skills/a.md", Body: "# A\n"},
		{Name: "repo-" + sha + "/link", Typeflag: tar.TypeSymlink},
	})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(archive) }))
	defer server.Close()
	allowHost(t, server.URL)
	result, err := GitHubSource{Repo: "o/r", Commit: sha, BaseURL: server.URL}.Fetch(context.Background(), DefaultLimits())
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Artifacts) != 1 || result.Artifacts[0].Path != "skills/a.md" {
		t.Fatalf("artifacts = %+v", result.Artifacts)
	}
}

func TestGitHubRefusesOversizeArchive(t *testing.T) {
	sha := strings.Repeat("a", 40)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", fmt.Sprintf("%d", MaxDownloadBytes+1))
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	allowHost(t, server.URL)
	_, err := GitHubSource{Repo: "o/r", Commit: sha, BaseURL: server.URL}.Fetch(context.Background(), DefaultLimits())
	if err == nil || !strings.Contains(err.Error(), "download cap") {
		t.Fatalf("err = %v", err)
	}
}

func TestGitHubSkipsDirectoryEntries(t *testing.T) {
	sha := strings.Repeat("a", 40)
	archive := makeArchive(t, []tarEntry{
		{Name: "repo-" + sha + "/app/", Typeflag: tar.TypeDir},
		{Name: "repo-" + sha + "/app/main.go", Body: "package main\nfunc Main() {}\n"},
	})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(archive) }))
	defer server.Close()
	allowHost(t, server.URL)
	result, err := GitHubSource{Repo: "o/r", Commit: sha, BaseURL: server.URL}.Fetch(context.Background(), DefaultLimits())
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Artifacts) != 1 || result.Artifacts[0].Path != "app/main.go" {
		t.Fatalf("artifacts = %+v", result.Artifacts)
	}
}
