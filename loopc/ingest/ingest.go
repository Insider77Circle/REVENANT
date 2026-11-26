// Package ingest turns an external source into a manifest of artifacts.
// Sources: a local directory (DirSource) or a pinned GitHub commit (GitHubSource).
// Artifacts carry a hash, size, language and a short excerpt; file bodies are
// transient and never persisted. Nothing is executed.
package ingest

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type Artifact struct {
	Path     string `json:"path"`
	SHA256   string `json:"sha256"`
	Size     int64  `json:"size"`
	Language string `json:"language"`
	Kind     string `json:"kind"`
	Excerpt  string `json:"excerpt,omitempty"`
	// Text is transient: used by extractors in-process, never persisted.
	Text string `json:"-"`
}

type Result struct {
	Source    string     `json:"source"`
	Kind      string     `json:"kind"`
	Root      string     `json:"root,omitempty"`
	Repo      string     `json:"repo,omitempty"`
	Commit    string     `json:"commit,omitempty"`
	License   string     `json:"license,omitempty"`
	Artifacts []Artifact `json:"artifacts"`
	Skipped   []string   `json:"skipped,omitempty"`
	Bytes     int64      `json:"bytes"`
}

type Limits struct {
	MaxFiles     int
	MaxBytes     int64
	MaxFileBytes int64
}

func DefaultLimits() Limits {
	return Limits{MaxFiles: 2000, MaxBytes: 32 << 20, MaxFileBytes: 1 << 20}
}

type Source interface {
	ID() string
	Fetch(ctx context.Context, limits Limits) (Result, error)
}

// ---------------------------------------------------------------- directory

type DirSource struct {
	Name string
	Root string
}

func (d DirSource) ID() string { return d.Name }

func (d DirSource) Fetch(ctx context.Context, limits Limits) (Result, error) {
	if strings.TrimSpace(d.Root) == "" {
		return Result{}, errors.New("source root is required")
	}
	info, err := os.Stat(d.Root)
	if err != nil {
		return Result{}, err
	}
	if !info.IsDir() {
		return Result{}, errors.New("source root is not a directory")
	}
	result := Result{Source: d.Name, Kind: "dir", Root: d.Root}
	err = filepath.WalkDir(d.Root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if entry.IsDir() {
			if skipDirs[entry.Name()] || strings.HasPrefix(entry.Name(), ".") {
				return fs.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(d.Root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if entry.Type()&fs.ModeSymlink != 0 {
			result.Skipped = append(result.Skipped, rel+" (symlink)")
			return nil
		}
		if len(result.Artifacts) >= limits.MaxFiles {
			return fs.SkipAll
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if info.Size() > limits.MaxFileBytes {
			result.Skipped = append(result.Skipped, rel+" (size)")
			return nil
		}
		if result.Bytes+info.Size() > limits.MaxBytes {
			return fs.SkipAll
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		artifact, skip := BuildArtifact(rel, data)
		if skip != "" {
			result.Skipped = append(result.Skipped, rel+" ("+skip+")")
			return nil
		}
		result.Artifacts = append(result.Artifacts, artifact)
		result.Bytes += int64(len(data))
		return nil
	})
	if err != nil && !errors.Is(err, fs.SkipAll) {
		return Result{}, err
	}
	Finalize(&result)
	return result, nil
}

// ---------------------------------------------------------------- shared

var skipDirs = map[string]bool{
	"node_modules": true, "vendor": true, "dist": true, "out": true,
}

var languageByExt = map[string]string{
	".go": "go", ".py": "python", ".js": "javascript", ".ts": "typescript",
	".tsx": "typescript", ".jsx": "javascript", ".rb": "ruby", ".java": "java",
	".rs": "rust", ".sh": "shell", ".ps1": "powershell", ".yml": "yaml",
	".yaml": "yaml", ".json": "json", ".md": "markdown", ".txt": "text",
	".toml": "toml", ".sql": "sql",
}

var secretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`AKIA[0-9A-Z]{16}`),
	regexp.MustCompile(`ghp_[A-Za-z0-9]{20,}`),
	regexp.MustCompile(`sk-[A-Za-z0-9]{16,}`),
	regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`),
	regexp.MustCompile(`(?i)(api[_-]?key|secret|password|token)\s*[:=]\s*[\"']?[A-Za-z0-9_\-]{12,}`),
}

// BuildArtifact describes one file from bytes already in memory.
// It returns a non-empty skip reason when the data is unusable.
func BuildArtifact(rel string, data []byte) (Artifact, string) {
	head := data
	if len(head) > 4096 {
		head = head[:4096]
	}
	if bytes.IndexByte(head, 0) >= 0 {
		return Artifact{}, "binary"
	}
	sum := sha256.Sum256(data)

	ext := strings.ToLower(filepath.Ext(rel))
	language := languageByExt[ext]
	if language == "" {
		language = "unknown"
	}
	kind := "other"
	switch {
	case language == "markdown":
		kind = "markdown"
	case language == "yaml" || language == "json" || language == "toml":
		kind = "config"
	case isLicenseName(rel):
		kind = "text"
	case language != "unknown" && language != "text":
		kind = "code"
	}

	excerpt := ""
	text := ""
	if kind != "other" {
		if redact(string(head)) {
			excerpt = "[redacted]"
		} else {
			excerpt = truncate(firstLine(head), 200)
			text = string(data)
		}
	}

	return Artifact{
		Path: rel, SHA256: hex.EncodeToString(sum[:]), Size: int64(len(data)),
		Language: language, Kind: kind, Excerpt: excerpt, Text: text,
	}, ""
}

// Finalize sorts a result so two runs over the same input are identical.
func Finalize(result *Result) {
	sort.Slice(result.Artifacts, func(i, j int) bool { return result.Artifacts[i].Path < result.Artifacts[j].Path })
	sort.Strings(result.Skipped)
}

// LicenseFromArtifacts picks an SPDX identifier out of a licence file, if present.
func LicenseFromArtifacts(artifacts []Artifact) string {
	for _, artifact := range artifacts {
		name := strings.ToUpper(filepath.Base(artifact.Path))
		if !strings.HasPrefix(name, "LICENSE") && !strings.HasPrefix(name, "COPYING") {
			continue
		}
		if id := spdxOf(artifact.Text); id != "" {
			return id
		}
	}
	return "unknown"
}

func spdxOf(text string) string {
	upper := strings.ToUpper(text)
	switch {
	case strings.Contains(upper, "REDISTRIBUTIONS OF SOURCE CODE MUST RETAIN") && strings.Contains(upper, "NEITHER THE NAME"):
		return "BSD-3-Clause"
	case strings.Contains(upper, "REDISTRIBUTIONS OF SOURCE CODE MUST RETAIN"):
		return "BSD-2-Clause"
	case strings.Contains(upper, "PERMISSION TO USE, COPY, MODIFY, AND/OR DISTRIBUTE THIS SOFTWARE"):
		return "ISC"
	case strings.Contains(upper, "CC0 1.0"):
		return "CC0-1.0"
	case strings.Contains(upper, "APACHE LICENSE") && strings.Contains(upper, "VERSION 2.0"):
		return "Apache-2.0"
	case strings.Contains(upper, "GNU AFFERO GENERAL PUBLIC LICENSE"):
		return "AGPL-3.0"
	case strings.Contains(upper, "GNU GENERAL PUBLIC LICENSE") && strings.Contains(upper, "VERSION 3"):
		return "GPL-3.0"
	case strings.Contains(upper, "GNU GENERAL PUBLIC LICENSE") && strings.Contains(upper, "VERSION 2"):
		return "GPL-2.0"
	case strings.Contains(upper, "MIT LICENSE"):
		return "MIT"
	case strings.Contains(upper, "BSD 3-CLAUSE"):
		return "BSD-3-Clause"
	case strings.Contains(upper, "MOZILLA PUBLIC LICENSE"):
		return "MPL-2.0"
	case strings.Contains(upper, "THE UNLICENSE"):
		return "Unlicense"
	}
	return ""
}

func isLicenseName(rel string) bool {
	name := strings.ToUpper(filepath.Base(rel))
	return strings.HasPrefix(name, "LICENSE") || strings.HasPrefix(name, "COPYING")
}

func firstLine(data []byte) string {
	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" && !strings.HasPrefix(line, "---") {
			return line
		}
	}
	return ""
}

func redact(value string) bool {
	for _, pattern := range secretPatterns {
		if pattern.MatchString(value) {
			return true
		}
	}
	return false
}

// ContainsSecret reports whether text matches one of the secret patterns used
// to redact artifact excerpts. Drafting uses the same patterns so a draft that
// would leak a credential is refused before it reaches staging.
func ContainsSecret(text string) bool { return redact(text) }

func truncate(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	return value[:limit]
}
