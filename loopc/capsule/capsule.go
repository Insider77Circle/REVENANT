// Package capsule is the durable memory of the Loop C runtime: append-only,
// hash-chained records of techniques learned from forks.
package capsule

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Status string

const (
	StatusCandidate   Status = "candidate"
	StatusStaged      Status = "staged"
	StatusBenchmarked Status = "benchmarked"
	StatusAdopted     Status = "adopted"
	StatusRejected    Status = "rejected"
)

var (
	ErrDuplicate = errors.New("capsule already registered")
	ErrAdopted   = errors.New("adoption is recorded by the governor, not the registry")
)

type Source struct {
	Repo       string `json:"repo"`
	URL        string `json:"url,omitempty"`
	Commit     string `json:"commit"`
	Path       string `json:"path,omitempty"`
	ObservedAt string `json:"observed_at,omitempty"`
}

type Capsule struct {
	ID         string   `json:"id"`
	Kind       string   `json:"kind"`
	Title      string   `json:"title"`
	Behavior   string   `json:"behavior"`
	Source     Source   `json:"source"`
	Confidence float64  `json:"confidence"`
	Status     Status   `json:"status"`
	Evidence   []string `json:"evidence,omitempty"`
	CreatedAt  string   `json:"created_at"`
	PrevHash   string   `json:"prev_hash"`
	Hash       string   `json:"hash"`
}

func computeID(kind, title, repo, commit string) string {
	sum := sha256.Sum256([]byte(strings.Join([]string{
		kind, strings.ToLower(strings.TrimSpace(title)), repo, commit,
	}, "|")))
	return hex.EncodeToString(sum[:])[:16]
}

func (c Capsule) signingBytes() ([]byte, error) {
	clone := c
	clone.Hash = ""
	return json.Marshal(clone)
}

// Seal recomputes Hash over every field except Hash itself.
func (c *Capsule) Seal() error {
	payload, err := c.signingBytes()
	if err != nil {
		return err
	}
	sum := sha256.Sum256(payload)
	c.Hash = hex.EncodeToString(sum[:])
	return nil
}

// HashOK reports whether the stored Hash matches a fresh computation.
func (c Capsule) HashOK() bool {
	clone := c
	if err := clone.Seal(); err != nil {
		return false
	}
	return clone.Hash == c.Hash
}

func New(kind, title, behavior string, src Source, confidence float64, evidence []string) (Capsule, error) {
	kind = strings.TrimSpace(strings.ToLower(kind))
	title = strings.TrimSpace(title)
	behavior = strings.TrimSpace(behavior)
	if kind != "technique" && kind != "lesson" {
		return Capsule{}, fmt.Errorf("kind must be technique or lesson, got %q", kind)
	}
	if title == "" || behavior == "" {
		return Capsule{}, errors.New("title and behavior are required")
	}
	if confidence < 0 || confidence > 1 {
		return Capsule{}, errors.New("confidence must be between 0 and 1")
	}
	c := Capsule{
		Kind: kind, Title: title, Behavior: behavior, Source: src,
		Confidence: confidence, Status: StatusCandidate, Evidence: evidence,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	c.ID = computeID(kind, title, src.Repo, src.Commit)
	if err := c.Seal(); err != nil {
		return Capsule{}, err
	}
	return c, nil
}

type Registry struct {
	mu   sync.Mutex
	path string
}

func Open(path string) (*Registry, error) {
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("registry path required")
	}
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}
	return &Registry{path: path}, f.Close()
}

func (r *Registry) Path() string { return r.path }

func (r *Registry) Records() ([]Capsule, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.recordsLocked()
}

// recordsLocked assumes the caller holds r.mu.
func (r *Registry) recordsLocked() ([]Capsule, error) {
	data, err := os.ReadFile(r.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []Capsule
	for i, line := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var c Capsule
		if err := json.Unmarshal([]byte(line), &c); err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		out = append(out, c)
	}
	return out, nil
}

func (r *Registry) Append(c Capsule) (Capsule, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	records, err := r.recordsLocked()
	if err != nil {
		return Capsule{}, err
	}
	if c.Status == "" {
		c.Status = StatusCandidate
	}
	if c.Status == StatusAdopted {
		return Capsule{}, ErrAdopted
	}
	for _, existing := range records {
		if existing.ID == c.ID {
			return Capsule{}, ErrDuplicate
		}
	}
	if len(records) > 0 {
		c.PrevHash = records[len(records)-1].Hash
	} else {
		c.PrevHash = ""
	}
	if c.CreatedAt == "" {
		c.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	if err := c.Seal(); err != nil {
		return Capsule{}, err
	}
	line, err := json.Marshal(c)
	if err != nil {
		return Capsule{}, err
	}
	f, err := os.OpenFile(r.path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return Capsule{}, err
	}
	defer f.Close()
	if _, err := f.Write(append(line, '\n')); err != nil {
		return Capsule{}, err
	}
	return c, nil
}

func (r *Registry) Find(id string) (Capsule, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	records, err := r.recordsLocked()
	if err != nil {
		return Capsule{}, false, err
	}
	for _, c := range records {
		if c.ID == id {
			return c, true, nil
		}
	}
	return Capsule{}, false, nil
}

// Verify walks the chain and rejects tampered or reordered records.
func (r *Registry) Verify() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	records, err := r.recordsLocked()
	if err != nil {
		return err
	}
	prev := ""
	for i, c := range records {
		if c.PrevHash != prev {
			return fmt.Errorf("record %d: prev_hash mismatch", i+1)
		}
		if !c.HashOK() {
			return fmt.Errorf("record %d: hash mismatch (tampered)", i+1)
		}
		prev = c.Hash
	}
	return nil
}
