package server

// Loop C ingestion: local directories by default, GitHub archives only when
// ARTEX_LOOPC_INGEST=on. A job walks a source, extracts structural units and
// stores the novel ones. One job at a time; nothing is executed.

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Autumn-27/artex/loopc/build"
	"github.com/Autumn-27/artex/loopc/extract"
	"github.com/Autumn-27/artex/loopc/ingest"
	"github.com/Autumn-27/artex/loopc/knowledge"
)

type loopcJob struct {
	ID            string   `json:"id"`
	Source        string   `json:"source"`
	Kind          string   `json:"kind"`
	Root          string   `json:"root,omitempty"`
	Repo          string   `json:"repo,omitempty"`
	Commit        string   `json:"commit,omitempty"`
	License       string   `json:"license,omitempty"`
	Status        string   `json:"status"`
	StartedAt     string   `json:"started_at,omitempty"`
	FinishedAt    string   `json:"finished_at,omitempty"`
	Files         int      `json:"files"`
	Units         int      `json:"units"`
	Added         int      `json:"added"`
	Duplicates    int      `json:"duplicates"`
	Skipped       int      `json:"skipped"`
	Drafted       int      `json:"drafted"`
	DraftFailures []string `json:"draft_failures,omitempty"`
	Error         string   `json:"error,omitempty"`
}

type loopcJobBoard struct {
	mu     sync.Mutex
	jobs   map[string]*loopcJob
	active bool
}

var loopcJobs = &loopcJobBoard{jobs: map[string]*loopcJob{}}

func (b *loopcJobBoard) snapshot(id string) (loopcJob, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	job, ok := b.jobs[id]
	if !ok {
		return loopcJob{}, false
	}
	return *job, true
}

func (b *loopcJobBoard) update(id string, fn func(*loopcJob)) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if job, ok := b.jobs[id]; ok {
		fn(job)
	}
}

func (s *Server) loopcIngest(w http.ResponseWriter, r *http.Request) {
	rt, err := getLoopC()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	var req struct {
		Kind   string `json:"kind"`
		Name   string `json:"name"`
		Root   string `json:"root"`
		Repo   string `json:"repo"`
		Commit string `json:"commit"`
		Draft  bool   `json:"draft"`
	}
	if err := decode(w, r, &req); err != nil {
		writeErr(w, 400, err.Error())
		return
	}

	kind := strings.ToLower(strings.TrimSpace(req.Kind))
	if kind == "" {
		kind = "dir"
	}

	var source ingest.Source
	switch kind {
	case "dir":
		root, err := resolveUnder(rt.scoutRoot, req.Root)
		if err != nil {
			writeErr(w, 403, err.Error())
			return
		}
		name := strings.TrimSpace(req.Name)
		if name == "" {
			name = filepath.Base(root)
		}
		source = ingest.DirSource{Name: name, Root: root}
	case "github":
		if !loopcEnvBool("ARTEX_LOOPC_INGEST") {
			writeErr(w, 403, "github ingest requires ARTEX_LOOPC_INGEST=on")
			return
		}
		repo := strings.TrimSpace(req.Repo)
		name := strings.TrimSpace(req.Name)
		if name == "" {
			name = repo
		}
		source = ingest.GitHubSource{
			Name: name, Repo: repo, Commit: strings.TrimSpace(req.Commit),
			BaseURL: strings.TrimSpace(os.Getenv("ARTEX_LOOPC_CODELOAD")),
		}
	default:
		writeErr(w, 400, "kind must be dir or github")
		return
	}

	loopcJobs.mu.Lock()
	if loopcJobs.active {
		loopcJobs.mu.Unlock()
		writeErr(w, 409, "an ingest job is already running")
		return
	}
	id := fmt.Sprintf("ing-%d", time.Now().UnixNano())
	job := &loopcJob{ID: id, Source: source.ID(), Kind: kind, Status: "queued"}
	loopcJobs.jobs[id] = job
	loopcJobs.active = true
	loopcJobs.mu.Unlock()

	go runIngestJob(id, source, rt.dataDir, s.skillDir, req.Draft)

	snapshot, _ := loopcJobs.snapshot(id)
	writeJSON(w, 202, snapshot)
}

func runIngestJob(id string, source ingest.Source, dataDir, skillDir string, draft bool) {
	defer func() {
		loopcJobs.mu.Lock()
		loopcJobs.active = false
		loopcJobs.mu.Unlock()
	}()
	loopcJobs.update(id, func(job *loopcJob) {
		job.Status = "running"
		job.StartedAt = time.Now().UTC().Format(time.RFC3339)
	})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	log.Printf("loopc: ingest job %s started source=%s", id, source.ID())
	result, err := source.Fetch(ctx, ingest.DefaultLimits())
	if err != nil {
		failJob(id, err)
		return
	}
	units, err := (extract.Structural{}).Extract(ctx, result)
	if err != nil {
		failJob(id, err)
		return
	}
	store, err := knowledge.Open(filepath.Join(dataDir, "units.jsonl"))
	if err != nil {
		failJob(id, err)
		return
	}
	added, duplicates, err := store.Append(units)
	if err != nil {
		failJob(id, err)
		return
	}

	drafted := 0
	var draftFailures []string
	if draft {
		drafted, draftFailures = draftUnits(units, result, dataDir, skillDir)
	}

	log.Printf("loopc: ingest job %s done files=%d units=%d added=%d duplicates=%d drafted=%d draft_failed=%d",
		id, len(result.Artifacts), len(units), added, duplicates, drafted, len(draftFailures))
	loopcJobs.update(id, func(job *loopcJob) {
		job.Status = "done"
		job.FinishedAt = time.Now().UTC().Format(time.RFC3339)
		job.Files = len(result.Artifacts)
		job.Skipped = len(result.Skipped)
		job.Units = len(units)
		job.Added = added
		job.Duplicates = duplicates
		job.Root = result.Root
		job.Repo = result.Repo
		job.Commit = result.Commit
		job.License = result.License
		job.Drafted = drafted
		job.DraftFailures = draftFailures
	})
}

// draftUnits builds and stages every unit while the source text is still in
// memory. Failures are per unit; one bad unit does not stop the job.
func draftUnits(units []extract.Unit, result ingest.Result, dataDir, skillDir string) (int, []string) {
	builder := build.Builder{SkillDir: skillDir}
	texts := make(map[string]string, len(result.Artifacts))
	for _, artifact := range result.Artifacts {
		texts[artifact.Path] = artifact.Text
	}
	stagingRoot := filepath.Join(dataDir, "staged")
	drafted := 0
	failures := make([]string, 0, 4)
	for _, unit := range units {
		path := ""
		if len(unit.Artifacts) > 0 {
			path = unit.Artifacts[0]
		}
		draft, err := builder.Build(unit, build.Source{
			Repo: result.Repo, Commit: result.Commit, Path: path,
			License: result.License, Text: texts[path],
		})
		if err != nil {
			failures = append(failures, unit.ID+": "+err.Error())
			continue
		}
		if _, err := build.WriteStaged(stagingRoot, draft); err != nil {
			failures = append(failures, unit.ID+": "+err.Error())
			continue
		}
		drafted++
	}
	if len(failures) > 20 {
		failures = append(failures[:20], fmt.Sprintf("... %d more", len(failures)-20))
	}
	return drafted, failures
}

func failJob(id string, err error) {
	log.Printf("loopc: ingest job %s failed: %v", id, err)
	loopcJobs.update(id, func(job *loopcJob) {
		job.Status = "failed"
		job.Error = err.Error()
		job.FinishedAt = time.Now().UTC().Format(time.RFC3339)
	})
}

func (s *Server) loopcJobStatus(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	job, ok := loopcJobs.snapshot(id)
	if !ok {
		writeErr(w, 404, "job not found")
		return
	}
	writeJSON(w, 200, job)
}

func (s *Server) loopcUnits(w http.ResponseWriter, r *http.Request) {
	rt, err := getLoopC()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	store, err := knowledge.Open(filepath.Join(rt.dataDir, "units.jsonl"))
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	units, err := store.Units()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if units == nil {
		units = []extract.Unit{}
	}
	writeJSON(w, 200, units)
}
