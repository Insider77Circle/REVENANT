package server

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Autumn-27/artex/loopc/extract"
	"github.com/Autumn-27/artex/loopc/ingest"
)

func resetLoopCJobs() {
	loopcJobs = &loopcJobBoard{jobs: map[string]*loopcJob{}}
}

func writeFixture(t *testing.T, root, rel, body string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func waitForJob(t *testing.T, s *Server, id string) loopcJob {
	t.Helper()
	for i := 0; i < 150; i++ {
		req := httptest.NewRequest("GET", "/api/loopc/jobs/"+id, nil)
		req.SetPathValue("id", id)
		rec := httptest.NewRecorder()
		s.loopcJobStatus(rec, req)
		if rec.Code != 200 {
			t.Fatalf("job status code %d: %s", rec.Code, rec.Body.String())
		}
		var job loopcJob
		if err := json.Unmarshal(rec.Body.Bytes(), &job); err != nil {
			t.Fatal(err)
		}
		if job.Status == "done" || job.Status == "failed" {
			return job
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("job did not finish")
	return loopcJob{}
}

func TestLoopCIngestJobProducesUnitsAndDedupes(t *testing.T) {
	resetLoopCJobs()
	root := t.TempDir()
	writeFixture(t, root, "src/skills/recon/SKILL.md", "# Recon\n## Steps\nbody\n")
	writeFixture(t, root, "src/agent/tools.go", "package agent\nfunc Alpha() {}\nfunc Beta() {}\nfunc Gamma() {}\n")
	s := newLoopCTestServer(t, map[string]string{
		"ARTEX_LOOPC": "on", "ARTEX_LOOPC_SCOUT_ROOT": root,
	})

	body, _ := json.Marshal(map[string]string{"name": "fixture", "root": filepath.Join(root, "src")})
	rec := httptest.NewRecorder()
	s.loopcIngest(rec, httptest.NewRequest("POST", "/api/loopc/ingest", strings.NewReader(string(body))))
	if rec.Code != 202 {
		t.Fatalf("ingest code %d: %s", rec.Code, rec.Body.String())
	}
	var queued loopcJob
	if err := json.Unmarshal(rec.Body.Bytes(), &queued); err != nil {
		t.Fatal(err)
	}
	job := waitForJob(t, s, queued.ID)
	if job.Status != "done" {
		t.Fatalf("job failed: %+v", job)
	}
	if job.Units < 2 || job.Added < 2 {
		t.Fatalf("expected at least 2 units and additions: %+v", job)
	}

	rec = httptest.NewRecorder()
	s.loopcUnits(rec, httptest.NewRequest("GET", "/api/loopc/units", nil))
	if rec.Code != 200 {
		t.Fatalf("units code %d: %s", rec.Code, rec.Body.String())
	}
	var units []extract.Unit
	if err := json.Unmarshal(rec.Body.Bytes(), &units); err != nil {
		t.Fatal(err)
	}
	if len(units) != job.Added {
		t.Fatalf("stored units %d != added %d", len(units), job.Added)
	}

	rec = httptest.NewRecorder()
	s.loopcIngest(rec, httptest.NewRequest("POST", "/api/loopc/ingest", strings.NewReader(string(body))))
	if rec.Code != 202 {
		t.Fatalf("second ingest code %d: %s", rec.Code, rec.Body.String())
	}
	var queued2 loopcJob
	if err := json.Unmarshal(rec.Body.Bytes(), &queued2); err != nil {
		t.Fatal(err)
	}
	job2 := waitForJob(t, s, queued2.ID)
	if job2.Added != 0 || job2.Duplicates == 0 {
		t.Fatalf("second run should duplicate: %+v", job2)
	}
}

func TestLoopCIngestRejectsOutsideRoot(t *testing.T) {
	resetLoopCJobs()
	root := t.TempDir()
	s := newLoopCTestServer(t, map[string]string{
		"ARTEX_LOOPC": "on", "ARTEX_LOOPC_SCOUT_ROOT": root,
	})
	rec := httptest.NewRecorder()
	s.loopcIngest(rec, httptest.NewRequest("POST", "/api/loopc/ingest", strings.NewReader(`{"name":"x","root":"/etc"}`)))
	if rec.Code != 403 {
		t.Fatalf("code %d, want 403: %s", rec.Code, rec.Body.String())
	}
}

type archiveEntry struct {
	Name string
	Body string
}

func buildArchive(t *testing.T, entries []archiveEntry) []byte {
	t.Helper()
	var buffer bytes.Buffer
	gzipWriter := gzip.NewWriter(&buffer)
	tarWriter := tar.NewWriter(gzipWriter)
	for _, entry := range entries {
		header := &tar.Header{Name: entry.Name, Mode: 0o644, Size: int64(len(entry.Body)), Typeflag: tar.TypeReg}
		if err := tarWriter.WriteHeader(header); err != nil {
			t.Fatal(err)
		}
		if _, err := tarWriter.Write([]byte(entry.Body)); err != nil {
			t.Fatal(err)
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

func TestLoopCIngestGitHubPinnedCommit(t *testing.T) {
	resetLoopCJobs()
	sha := strings.Repeat("b", 40)
	archive := buildArchive(t, []archiveEntry{
		{Name: "repo-" + sha + "/LICENSE", Body: "MIT License\n\nPermission is hereby granted, free of charge..."},
		{Name: "repo-" + sha + "/skills/recon/SKILL.md", Body: "# Recon\n## Steps\n"},
	})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/o/r/tar.gz/"+sha {
			t.Errorf("path = %q", r.URL.Path)
		}
		_, _ = w.Write(archive)
	}))
	defer server.Close()
	host := strings.Split(strings.TrimPrefix(server.URL, "http://"), ":")[0]
	ingest.AllowedDownloadHosts[host] = true
	t.Cleanup(func() { delete(ingest.AllowedDownloadHosts, host) })

	s := newLoopCTestServer(t, map[string]string{
		"ARTEX_LOOPC":          "on",
		"ARTEX_LOOPC_INGEST":   "on",
		"ARTEX_LOOPC_CODELOAD": server.URL,
	})
	body, _ := json.Marshal(map[string]string{"kind": "github", "repo": "o/r", "commit": sha})
	rec := httptest.NewRecorder()
	s.loopcIngest(rec, httptest.NewRequest("POST", "/api/loopc/ingest", strings.NewReader(string(body))))
	if rec.Code != 202 {
		t.Fatalf("code %d: %s", rec.Code, rec.Body.String())
	}
	var queued loopcJob
	if err := json.Unmarshal(rec.Body.Bytes(), &queued); err != nil {
		t.Fatal(err)
	}
	job := waitForJob(t, s, queued.ID)
	if job.Status != "done" {
		t.Fatalf("job failed: %+v", job)
	}
	if job.License != "MIT" || job.Repo != "o/r" || job.Commit != sha {
		t.Fatalf("provenance missing: %+v", job)
	}
	if job.Added < 1 {
		t.Fatalf("expected a stored unit: %+v", job)
	}
}

func TestLoopCIngestGitHubRequiresFlag(t *testing.T) {
	resetLoopCJobs()
	t.Setenv("ARTEX_LOOPC_INGEST", "")
	s := newLoopCTestServer(t, map[string]string{"ARTEX_LOOPC": "on"})
	rec := httptest.NewRecorder()
	s.loopcIngest(rec, httptest.NewRequest("POST", "/api/loopc/ingest", strings.NewReader(`{"kind":"github","repo":"o/r","commit":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"}`)))
	if rec.Code != 403 {
		t.Fatalf("code %d, want 403: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "ARTEX_LOOPC_INGEST") {
		t.Fatalf("body = %s", rec.Body.String())
	}
}
