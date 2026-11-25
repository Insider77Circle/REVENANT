// Package scout compares a pinned baseline with a fork and emits structural
// deltas. It hashes and classifies paths; it never reads content into a
// capsule, never copies code and never executes anything.
package scout

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Change string

const (
	Added    Change = "added"
	Modified Change = "modified"
	Removed  Change = "removed"
)

type FileDelta struct {
	Path         string `json:"path"`
	Change       Change `json:"change"`
	BaselineHash string `json:"baseline_hash,omitempty"`
	ForkHash     string `json:"fork_hash,omitempty"`
	Module       string `json:"module"`
	Immutable    bool   `json:"immutable"`
}

type Candidate struct {
	Module     string   `json:"module"`
	Title      string   `json:"title"`
	Behavior   string   `json:"behavior"`
	Files      []string `json:"files"`
	Confidence float64  `json:"confidence"`
}

type Result struct {
	Baseline         string      `json:"baseline"`
	Fork             string      `json:"fork"`
	Deltas           []FileDelta `json:"deltas"`
	Candidates       []Candidate `json:"candidates"`
	IgnoredImmutable int         `json:"ignored_immutable"`
	IgnoredOther     int         `json:"ignored_other"`
}

var skipDirs = map[string]bool{
	".git": true, "node_modules": true, "vendor": true,
	"dist": true, ".next": true, "out": true,
}

var immutablePrefixes = []string{
	"guard/", "intercept/", "server/auth", "server/target_gate",
	"server/scope", "server/asset_intercept", "agent/prompt_injection",
	"agent/prompt_tail", "egress/",
}

// Classify maps a repo-relative path to (module, immutable, editable).
func Classify(path string) (string, bool, bool) {
	p := strings.ToLower(filepath.ToSlash(path))
	for _, prefix := range immutablePrefixes {
		if strings.HasPrefix(p, prefix) {
			return "immutable", true, false
		}
	}
	switch {
	case strings.HasPrefix(p, "skills/"):
		return "skill_markdown", false, true
	case strings.HasPrefix(p, "agent/prompts"), strings.Contains(p, "prompt") && strings.HasSuffix(p, ".md"):
		return "prompt_body", false, true
	case strings.HasPrefix(p, "agent/tools"):
		return "tool_description", false, true
	}
	return "other", false, false
}

func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func snapshot(root string) (map[string]string, error) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, fmt.Errorf("baseline/fork path: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", root)
	}
	out := make(map[string]string)
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if skipDirs[d.Name()] {
				return fs.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		hash, err := hashFile(path)
		if err != nil {
			return err
		}
		out[filepath.ToSlash(rel)] = hash
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func Diff(baseline, fork string) (Result, error) {
	if strings.TrimSpace(baseline) == "" || strings.TrimSpace(fork) == "" {
		return Result{}, errors.New("baseline and fork paths are required")
	}
	base, err := snapshot(baseline)
	if err != nil {
		return Result{}, err
	}
	side, err := snapshot(fork)
	if err != nil {
		return Result{}, err
	}

	paths := make([]string, 0, len(base)+len(side))
	seen := map[string]bool{}
	for p := range base {
		if !seen[p] {
			seen[p] = true
			paths = append(paths, p)
		}
	}
	for p := range side {
		if !seen[p] {
			seen[p] = true
			paths = append(paths, p)
		}
	}
	sort.Strings(paths)

	result := Result{Baseline: baseline, Fork: fork}
	byModule := map[string][]FileDelta{}

	for _, p := range paths {
		baseHash, inBase := base[p]
		forkHash, inFork := side[p]
		if inBase && inFork && baseHash == forkHash {
			continue
		}
		module, immutable, editable := Classify(p)
		delta := FileDelta{Path: p, Module: module, Immutable: immutable,
			BaselineHash: baseHash, ForkHash: forkHash}
		switch {
		case !inBase:
			delta.Change = Added
		case !inFork:
			delta.Change = Removed
		default:
			delta.Change = Modified
		}
		result.Deltas = append(result.Deltas, delta)
		if immutable {
			result.IgnoredImmutable++
			continue
		}
		if !editable {
			result.IgnoredOther++
			continue
		}
		byModule[module] = append(byModule[module], delta)
	}

	modules := make([]string, 0, len(byModule))
	for name := range byModule {
		modules = append(modules, name)
	}
	sort.Strings(modules)
	for _, module := range modules {
		deltas := byModule[module]
		files := make([]string, 0, len(deltas))
		added, modified, removed := 0, 0, 0
		for _, d := range deltas {
			files = append(files, d.Path)
			switch d.Change {
			case Added:
				added++
			case Removed:
				removed++
			default:
				modified++
			}
		}
		sort.Strings(files)
		shown := files
		if len(shown) > 10 {
			shown = shown[:10]
		}
		confidence := 0.5
		switch module {
		case "skill_markdown":
			confidence = 0.6
		case "prompt_body":
			confidence = 0.55
		}
		if len(files) > 10 {
			confidence = 0.4
		}
		result.Candidates = append(result.Candidates, Candidate{
			Module: module,
			Title:  fmt.Sprintf("%s change in %s", module, module),
			Behavior: fmt.Sprintf(
				"Structural delta in %s: %d added, %d modified, %d removed. Paths: %s. Content was not read.",
				module, added, modified, removed, strings.Join(shown, ", ")),
			Files: files, Confidence: confidence,
		})
	}
	return result, nil
}
